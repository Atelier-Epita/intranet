package history

import (
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

// perSource bounds the documents read from one source.
const perSource = 1000

// source maps the documents of a member in c to entries.
func source[T any](c *mongo.Collection, entries func(T) []Entry) Source {
	return func(ctx context.Context, id string) ([]Entry, error) {
		docs, err := mongox.Find[T](ctx, c, bson.D{{Key: "member_id", Value: id}}, options.Find().SetLimit(perSource))
		var out []Entry
		for _, d := range docs {
			out = append(out, entries(d)...)
		}
		return out, err
	}
}

// Sources returns the built-in sources: lifecycle events, terms, mandates, trainings and roles.
func Sources(st *store.Store) []Source {
	return []Source{
		func(ctx context.Context, id string) ([]Entry, error) { return memberEvents(ctx, st, id) },
		source(st.Terms, func(t membership.Term) []Entry {
			return []Entry{{ID: t.ID, Kind: "membership_term", At: t.CreatedAt, Data: map[string]any{
				"year": t.Year, "starts_at": t.StartsAt, "ends_at": t.EndsAt, "status": t.Status, "source": t.Source}}}
		}),
		source(st.Mandates, func(m membership.Mandate) []Entry {
			at, _ := time.Parse(time.DateOnly, m.StartsOn)
			return []Entry{{ID: m.ID, Kind: "mandate", At: at, Data: map[string]any{
				"position": m.Position, "starts_on": m.StartsOn, "ends_on": m.EndsOn}}}
		}),
		source(st.Validations, func(v training.Validation) []Entry {
			d := map[string]any{"training_id": v.TrainingID, "expires_at": v.ExpiresAt}
			out := []Entry{{ID: v.ID, Kind: "training_validated", At: v.ValidatedAt, Data: d}}
			if v.RevokedAt != nil {
				out = append(out, Entry{ID: v.ID + "-r", Kind: "training_revoked", At: *v.RevokedAt, Data: d})
			}
			return out
		}),
		source(st.RoleHistory, func(r RoleChange) []Entry {
			d := map[string]any{"role_id": r.RoleID, "role_name": r.RoleName}
			if r.ProjectID != "" {
				d["project_id"] = r.ProjectID
			}
			return []Entry{{ID: r.ID, Kind: "role_" + r.Action, At: r.At, Data: d}}
		}),
	}
}

var eventKinds = map[string]string{
	member.EventCreated: "member_created", member.EventStatusChanged: "status_changed",
	member.EventUpdated: "profile_updated", member.EventDeleted: "member_deleted",
	member.EventRestored: "member_restored", member.EventErased: "member_erased",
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

// onlyPreferences reports whether an update only changed how the member displays the web app: it is
// audited, but says nothing about their life in the association.
func onlyPreferences(fields []string) bool {
	return len(fields) > 0 && !slices.ContainsFunc(fields, func(f string) bool { return f != "theme" && f != "locale" })
}

func memberEvents(ctx context.Context, st *store.Store, id string) ([]Entry, error) {
	evs, err := mongox.Find[eventstore.Event](ctx, st.DB.Collection(eventstore.Collection),
		bson.D{{Key: "aggregate_id", Value: id}, {Key: "aggregate_type", Value: "member"}}, options.Find().SetLimit(perSource))
	out := make([]Entry, 0, len(evs))
	for _, e := range evs {
		var l lifecycle
		_ = e.Decode(&l)
		if e.Type == member.EventUpdated && onlyPreferences(l.Fields) {
			continue
		}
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
		}
		out = append(out, Entry{ID: e.ID, Kind: eventKinds[e.Type], At: e.OccurredAt, Data: d})
	}
	return out, err
}
