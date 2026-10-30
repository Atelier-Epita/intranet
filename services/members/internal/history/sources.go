package history

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

const perSource = 1000

func find[T any](ctx context.Context, c *mongo.Collection, filter bson.D) ([]T, error) {
	cur, err := c.Find(ctx, filter, options.Find().SetLimit(perSource))
	if err != nil {
		return nil, err
	}
	var out []T
	err = cur.All(ctx, &out)
	return out, err
}

func byMember(id string) bson.D { return bson.D{{Key: "member_id", Value: id}} }

// Sources returns the built-in sources: lifecycle events, terms, mandates, trainings and roles.
func Sources(st *store.Store) []Source {
	return []Source{
		SourceFunc(func(ctx context.Context, id string) ([]Entry, error) { return memberEvents(ctx, st, id) }),
		SourceFunc(func(ctx context.Context, id string) ([]Entry, error) {
			ts, err := find[membership.Term](ctx, st.Terms, byMember(id))
			out := make([]Entry, 0, len(ts))
			for _, t := range ts {
				out = append(out, Entry{ID: t.ID, Kind: "membership_term", At: t.CreatedAt, Data: map[string]any{
					"year": t.Year, "starts_at": t.StartsAt, "ends_at": t.EndsAt, "status": t.Status, "source": t.Source}})
			}
			return out, err
		}),
		SourceFunc(func(ctx context.Context, id string) ([]Entry, error) {
			ms, err := find[membership.Mandate](ctx, st.Mandates, byMember(id))
			out := make([]Entry, 0, len(ms))
			for _, m := range ms {
				at, _ := time.Parse(time.DateOnly, m.StartsOn)
				out = append(out, Entry{ID: m.ID, Kind: "mandate", At: at, Data: map[string]any{
					"position": m.Position, "starts_on": m.StartsOn, "ends_on": m.EndsOn}})
			}
			return out, err
		}),
		SourceFunc(func(ctx context.Context, id string) ([]Entry, error) {
			vs, err := find[training.Validation](ctx, st.Validations, byMember(id))
			var out []Entry
			for _, v := range vs {
				d := map[string]any{"training_id": v.TrainingID, "expires_at": v.ExpiresAt}
				out = append(out, Entry{ID: v.ID, Kind: "training_validated", At: v.ValidatedAt, Data: d})
				if v.RevokedAt != nil {
					out = append(out, Entry{ID: v.ID + "-r", Kind: "training_revoked", At: *v.RevokedAt, Data: d})
				}
			}
			return out, err
		}),
		SourceFunc(func(ctx context.Context, id string) ([]Entry, error) {
			rs, err := find[RoleChange](ctx, st.RoleHistory, byMember(id))
			out := make([]Entry, 0, len(rs))
			for _, r := range rs {
				d := map[string]any{"role_id": r.RoleID, "role_name": r.RoleName}
				if r.ProjectID != "" {
					d["project_id"] = r.ProjectID
				}
				out = append(out, Entry{ID: r.ID, Kind: "role_" + r.Action, At: r.At, Data: d})
			}
			return out, err
		}),
	}
}

var eventKinds = map[string]string{
	member.EventCreated: "member_created", member.EventStatusChanged: "status_changed",
	member.EventUpdated: "profile_updated", member.EventDeleted: "member_deleted",
	member.EventRestored: "member_restored", member.EventErased: "member_erased",
	member.EventBlameChanged: "blame_changed",
}

// lifecycle holds the non-PII fields of member events.
type lifecycle struct {
	Status  string     `bson:"status"`
	From    string     `bson:"from"`
	To      string     `bson:"to"`
	Source  string     `bson:"source"`
	Fields  []string   `bson:"fields"`
	Poles   []string   `bson:"poles"`
	SiteIDs []string   `bson:"site_ids"`
	PurgeAt *time.Time `bson:"purge_at"`
}

func memberEvents(ctx context.Context, st *store.Store, id string) ([]Entry, error) {
	evs, err := find[eventstore.Event](ctx, st.DB.Collection(eventstore.Collection),
		bson.D{{Key: "aggregate_id", Value: id}, {Key: "aggregate_type", Value: "member"}})
	out := make([]Entry, 0, len(evs))
	for _, e := range evs {
		var l lifecycle
		_ = e.Decode(&l)
		d := map[string]any{}
		switch e.Type {
		case member.EventCreated:
			d["status"], d["poles"], d["source"] = l.Status, l.Poles, l.Source
		case member.EventStatusChanged:
			d["from"], d["to"] = l.From, l.To
		case member.EventUpdated:
			d["fields"] = l.Fields
			if l.Poles != nil {
				d["poles"] = l.Poles
			}
			if l.SiteIDs != nil {
				d["site_ids"] = l.SiteIDs
			}
		case member.EventDeleted:
			d["purge_at"] = l.PurgeAt
		case member.EventBlameChanged:
			var change member.BlameChangedData
			_ = e.Decode(&change)
			d["from"], d["to"], d["delta"] = change.From, change.To, change.Delta
		}
		out = append(out, Entry{ID: e.ID, Kind: eventKinds[e.Type], At: e.OccurredAt, Data: d})
	}
	return out, err
}
