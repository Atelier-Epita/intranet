package project

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
	"github.com/Atelier-Epita/intranet/services/projects/internal/text"
)

// Filter narrows a project list. Scope restricts results to what the caller may read; projects
// owned by or including UserID are always visible.
type Filter struct {
	Scope    authzclient.Scope
	UserID   string
	Mine     bool
	Site     string
	Status   string
	Tag      string
	Customer string
	Query    string
	// Only, when not nil, restricts the list to these project IDs.
	Only []string
}

func (f Filter) bson() bson.D {
	d := mongox.NotDeleted(bson.D{})
	add := func(key, v string) {
		if v != "" {
			d = append(d, bson.E{Key: key, Value: v})
		}
	}
	add("site_id", f.Site)
	add("status", f.Status)
	add("tags", f.Tag)
	add("customer_id", f.Customer)
	if m := text.Match(f.Query); m != nil {
		d = append(d, bson.E{Key: "search_terms", Value: m})
	}
	if f.Only != nil {
		// Wrapped in $and: the cursor also filters on _id.
		d = append(d, bson.E{Key: "$and", Value: bson.A{bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: f.Only}}}}}})
	}
	if f.Mine {
		return append(d, bson.E{Key: "member_ids", Value: f.UserID})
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
	in("_id", append(append([]string{}, f.Scope.Projects...), f.Scope.IDs...))
	if f.UserID != "" {
		or = append(or, bson.D{{Key: "member_ids", Value: f.UserID}})
	}
	if len(or) == 0 {
		or = append(or, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: bson.A{}}}}})
	}
	return append(d, bson.E{Key: "$or", Value: or})
}

// List returns up to limit projects after the given ID (ascending).
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Project, error) {
	out, err := store.Page[Project](ctx, s.Store.Projects, f.bson(), after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
