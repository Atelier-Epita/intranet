package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Unavailable wraps a storage failure; nil stays nil.
func Unavailable(err error) error {
	if err == nil {
		return nil
	}
	return problem.Unavailable("sales store unavailable").Wrap(err)
}

// Find reads the documents matching filter with the given options; the result is never nil.
func Find[T any](ctx context.Context, c *mongo.Collection, filter bson.D, opts ...options.Lister[options.FindOptions]) ([]T, error) {
	out, err := mongox.Find[T](ctx, c, filter, opts...)
	return out, Unavailable(err)
}

// Page reads up to limit documents matching filter after the given _id, ascending.
func Page[T any](ctx context.Context, c *mongo.Collection, filter bson.D, after string, limit int) ([]T, error) {
	out, err := mongox.Page[T](ctx, c, filter, after, limit)
	return out, Unavailable(err)
}

// PageBy is Page in the given order (nil: by _id).
func PageBy[T any](ctx context.Context, c *mongo.Collection, filter bson.D, o *pagination.Order, after string, limit int) ([]T, error) {
	out, err := mongox.PageBy[T](ctx, c, filter, o, after, limit)
	return out, Unavailable(err)
}

// Load returns the document matching filter from the primary, or the missing error.
func Load[T any](ctx context.Context, c *mongo.Collection, filter bson.D, missing error) (T, error) {
	v, found, err := mongox.Get[T](ctx, c, filter)
	if err == nil && !found {
		return v, missing
	}
	return v, Unavailable(err)
}

// By returns the filter on one field.
func By(key string, value any) bson.D { return bson.D{{Key: key, Value: value}} }

// In matches the values of list.
func In(list []string) bson.D { return By("$in", list) }

// Deleted selects live documents, or only soft-deleted ones.
func Deleted(deleted bool) bson.D {
	if deleted {
		return By("deleted_at", By("$ne", nil))
	}
	return By("deleted_at", nil)
}

// Where returns the filter of key, value pairs, without those having an empty value.
func Where(pairs ...string) bson.D {
	d := bson.D{}
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			d = append(d, bson.E{Key: pairs[i], Value: pairs[i+1]})
		}
	}
	return d
}

// InScope restricts filter to an authz lookup scope on site-owned documents; the projects of the
// scope only count with byProject.
func InScope(filter bson.D, sc authzclient.Scope, byProject bool) bson.D {
	if sc.All {
		return filter
	}
	or := bson.A{By("_id", In(append([]string{}, sc.IDs...)))}
	if len(sc.Sites) > 0 {
		or = append(or, By("site_id", In(sc.Sites)))
	}
	if byProject && len(sc.Projects) > 0 {
		or = append(or, By("project_id", In(sc.Projects)))
	}
	return append(filter, bson.E{Key: "$or", Value: or})
}
