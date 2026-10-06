package sheet

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// Filter narrows a sheet list. Scope restricts results to what the caller may read;
// sheets borrowed or created by UserID are always included.
type Filter struct {
	Scope        authzclient.Scope
	UserID       string
	Status       string
	Site         string
	ProjectID    string
	BorrowerKind string
	MemberID     string
	PersonID     string
	ItemID       string
	Query        string
	Overdue      bool
}

func (s *Service) bson(f Filter) bson.D {
	d := bson.D{}
	add := func(key, v string) {
		if v != "" {
			d = append(d, bson.E{Key: key, Value: v})
		}
	}
	add("status", f.Status)
	add("site_id", f.Site)
	add("project_id", f.ProjectID)
	add("borrower.kind", f.BorrowerKind)
	add("borrower.member_id", f.MemberID)
	add("borrower.person_id", f.PersonID)
	add("item_ids", f.ItemID)
	if terms := s.Index.Query(f.Query); len(terms) > 0 {
		d = append(d, bson.E{Key: "search_terms", Value: bson.D{{Key: "$all", Value: terms}}})
	}
	if f.Overdue {
		d = append(d, bson.E{Key: "due_at", Value: bson.D{{Key: "$lt", Value: s.now()}}})
		if f.Status == "" {
			d = append(d, bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{StatusOngoing, StatusPartial}}}})
		}
	}
	if f.Scope.All {
		return d
	}
	or := bson.A{}
	in := func(key string, vs []string) {
		if len(vs) > 0 {
			or = append(or, bson.D{{Key: key, Value: bson.D{{Key: "$in", Value: vs}}}})
		}
	}
	in("site_id", f.Scope.Sites)
	in("project_id", f.Scope.Projects)
	in("_id", f.Scope.IDs)
	if f.UserID != "" {
		or = append(or, bson.D{{Key: "borrower.member_id", Value: f.UserID}}, bson.D{{Key: "created_by", Value: f.UserID}})
	}
	if len(or) == 0 {
		or = append(or, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: bson.A{}}}}})
	}
	return append(d, bson.E{Key: "$or", Value: or})
}

// List returns up to limit sheets after the given ID (ascending).
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]View, error) {
	shs, err := store.Page[Sheet](ctx, s.Store.Sheets, s.bson(f), after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	out := make([]View, 0, len(shs))
	for _, sh := range shs {
		out = append(out, s.View(ctx, sh))
	}
	return out, nil
}

// Each calls fn for every matching sheet, ascending (exports).
func (s *Service) Each(ctx context.Context, f Filter, fn func(View) error) error {
	cur, err := s.Store.Sheets.Find(ctx, s.bson(f), options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return unavailable(err)
	}
	defer func() { _ = cur.Close(ctx) }()
	for cur.Next(ctx) {
		var sh Sheet
		if err := cur.Decode(&sh); err != nil {
			return problem.Internal(err)
		}
		if err := fn(s.View(ctx, sh)); err != nil {
			return err
		}
	}
	return cur.Err()
}

// AuditExport records a sheet export.
func (s *Service) AuditExport(ctx context.Context, resource string) error {
	if err := s.Store.Audit(ctx, store.Record(ctx, "borrowing.sheet.export", resource)); err != nil {
		return problem.Unavailable("audit unavailable").Wrap(err)
	}
	return nil
}
