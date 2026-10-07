package membership

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

// Term is one school year of membership. Terms hold no PII and survive erasure.
type Term struct {
	ID        string    `bson:"_id" json:"id"`
	MemberID  string    `bson:"member_id" json:"member_id"`
	Year      int       `bson:"year" json:"year"`
	StartsAt  time.Time `bson:"starts_at" json:"starts_at"`
	EndsAt    time.Time `bson:"ends_at" json:"ends_at"`
	Status    string    `bson:"status" json:"status"`
	Source    string    `bson:"source" json:"source"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

// SchoolYear returns the school year containing t: its first calendar year and its bounds.
func SchoolYear(t time.Time, startMonth time.Month) (int, time.Time, time.Time) {
	y := t.Year()
	if t.Month() < startMonth {
		y--
	}
	start := time.Date(y, startMonth, 1, 0, 0, 0, 0, time.UTC)
	return y, start, start.AddDate(1, 0, 0)
}

// EnsureCurrentTerm opens the current term of a member (idempotent).
func (s *Service) EnsureCurrentTerm(ctx context.Context, memberID, status string) error {
	_, err := s.ensureTerm(ctx, memberID, status, "join")
	return err
}

func (s *Service) ensureTerm(ctx context.Context, memberID, status, source string) (bool, error) {
	y, start, end := SchoolYear(s.now(), s.StartMonth)
	t := Term{ID: ids.New(), MemberID: memberID, Year: y, StartsAt: start, EndsAt: end, Status: status,
		Source: source, CreatedAt: s.now()}
	rec := store.Record(ctx, "members.term.create", memberARN(memberID, "term", t.ID).String())
	created, err := s.tx(ctx, rec, func(ctx context.Context) error {
		res, err := s.Store.Terms.UpdateOne(ctx,
			bson.D{{Key: "member_id", Value: memberID}, {Key: "year", Value: y}},
			bson.D{{Key: "$setOnInsert", Value: t}}, options.UpdateOne().SetUpsert(true))
		if err != nil {
			return err
		}
		if res.UpsertedCount == 0 {
			return errNoop
		}
		return nil
	})
	if mongox.IsDuplicate(err) {
		return false, nil
	}
	return created, err
}

// Renew opens the current term of every active member whose status renews automatically.
// It is idempotent; it returns the number of terms created.
func (s *Service) Renew(ctx context.Context) (int, error) {
	ctx = principal.WithContext(ctx, principal.Principal{ID: "members", Kind: principal.KindService})
	cur, err := s.Store.Statuses.Find(ctx, bson.D{{Key: "auto_renew", Value: true}})
	if err != nil {
		return 0, err
	}
	var statuses []Status
	if err := cur.All(ctx, &statuses); err != nil {
		return 0, err
	}
	keys := bson.A{}
	for _, st := range statuses {
		keys = append(keys, st.Key)
	}
	filter := mongox.NotDeleted(bson.D{{Key: "status", Value: bson.D{{Key: "$in", Value: keys}}}})
	mc, err := s.Store.Members.Find(ctx, filter, options.Find().SetProjection(bson.D{{Key: "status", Value: 1}}))
	if err != nil {
		return 0, err
	}
	defer func() { _ = mc.Close(ctx) }()
	n := 0
	for mc.Next(ctx) {
		var m struct {
			ID     string `bson:"_id"`
			Status string `bson:"status"`
		}
		if err := mc.Decode(&m); err != nil {
			return n, err
		}
		created, err := s.ensureTerm(ctx, m.ID, m.Status, "renewal")
		if err != nil {
			return n, err
		}
		if created {
			n++
		}
	}
	return n, mc.Err()
}

// ListTerms returns the terms of a member by ID.
func (s *Service) ListTerms(ctx context.Context, memberID, after string, limit int) ([]Term, error) {
	out, err := store.Page[Term](ctx, s.Store.Terms, bson.D{{Key: "member_id", Value: memberID}}, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
