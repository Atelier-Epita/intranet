package store

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// ErrConflict is returned when a document changed since it was loaded.
var ErrConflict = errors.New("store: concurrent modification")

// Problem converts a store error on a document (named what) to the problem returned to clients.
func Problem(err error, what string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrConflict) {
		return problem.Conflict("concurrent_modification", what+" was modified concurrently, retry")
	}
	if p := problem.From(err); p.Status != 500 {
		return p
	}
	return problem.Unavailable("finance store unavailable").Wrap(err)
}

// Change returns the effects of an action on target: its event and its audit record.
func (s *Store) Change(ctx context.Context, ev docstore.Event, action string, target arn.ARN) docstore.Effects {
	return docstore.Effects{Events: []docstore.Event{ev}, Audit: []audit.Record{s.Record(ctx, action, target.String())}}
}

// Save stores a version of doc (see Put) and its effects in a transaction; extra writes run in it.
func (s *Store) Save(ctx context.Context, c *mongo.Collection, id string, version int64, doc any, eff docstore.Effects,
	extra ...func(context.Context) error) error {
	return s.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		if err := Put(ctx, c, id, version, doc); err != nil {
			return eff, err
		}
		for _, fn := range extra {
			if err := fn(ctx); err != nil {
				return eff, err
			}
		}
		return eff, nil
	})
}

// Put writes doc with the given version: inserted when version is 1, otherwise replaced only
// when the stored version is version-1 (ErrConflict otherwise).
func Put(ctx context.Context, c *mongo.Collection, id string, version int64, doc any) error {
	if version <= 1 {
		if _, err := c.InsertOne(ctx, doc); err != nil {
			if mongox.IsDuplicate(err) {
				return ErrConflict
			}
			return fmt.Errorf("store: insert %s: %w", c.Name(), err)
		}
		return nil
	}
	res, err := c.ReplaceOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "version", Value: version - 1}}, doc)
	if err != nil {
		return fmt.Errorf("store: replace %s: %w", c.Name(), err)
	}
	if res.MatchedCount == 0 {
		return ErrConflict
	}
	return nil
}

// EnsureCounter creates a counter at zero when missing (outside transactions, so that
// concurrent first uses do not race on the upsert).
func (s *Store) EnsureCounter(ctx context.Context, key string) error {
	_, err := s.Counters.UpdateOne(ctx, mongox.ByID(key),
		bson.D{{Key: "$setOnInsert", Value: bson.D{{Key: "seq", Value: int64(0)}}}}, options.UpdateOne().SetUpsert(true))
	if err != nil && !mongox.IsDuplicate(err) {
		return fmt.Errorf("store: counter %s: %w", key, err)
	}
	return nil
}

// NextSeq increments a counter and returns its new value. Called within a transaction, the
// increment is rolled back with it, so sequences have no gaps; concurrent transactions
// conflict on the counter document and are retried by the driver.
func (s *Store) NextSeq(ctx context.Context, key string) (int64, error) {
	var out struct {
		Seq int64 `bson:"seq"`
	}
	err := s.Counters.FindOneAndUpdate(ctx, mongox.ByID(key), bson.D{{Key: "$inc", Value: bson.D{{Key: "seq", Value: int64(1)}}}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&out)
	if err != nil {
		return 0, fmt.Errorf("store: counter %s: %w", key, err)
	}
	return out.Seq, nil
}

// AnyClosedYear reports whether a fiscal year was closed on any site (see package ledger).
func (s *Store) AnyClosedYear(ctx context.Context) (bool, error) {
	n, err := s.Counters.CountDocuments(ctx, bson.D{{Key: "closed_at", Value: bson.D{{Key: "$ne", Value: nil}}}}, options.Count().SetLimit(1))
	return n > 0, err
}

// Live loads a document that is not deleted, or returns notFound. Store errors are returned as
// they are: use it within transactions, which retry on them.
func Live[T any](ctx context.Context, c *mongo.Collection, id string, notFound error) (T, error) {
	var zero T
	if !ids.Valid(id) {
		return zero, notFound
	}
	v, found, err := mongox.Get[T](ctx, c, mongox.NotDeleted(mongox.ByID(id)))
	if err == nil && !found {
		err = notFound
	}
	return v, err
}

// Load is Live for clients, with store errors as problems.
func Load[T any](ctx context.Context, c *mongo.Collection, id string, notFound error) (T, error) {
	v, err := Live[T](ctx, c, id, notFound)
	return v, Problem(err, "")
}

// Page is mongox.Page for clients, with store errors as problems.
func Page[T any](ctx context.Context, c *mongo.Collection, filter bson.D, after string, limit int) ([]T, error) {
	out, err := mongox.Page[T](ctx, c, filter, after, limit)
	return out, Problem(err, "")
}

// PageBy is mongox.PageBy for clients, with store errors as problems.
func PageBy[T any](ctx context.Context, c *mongo.Collection, filter bson.D, o *pagination.Order, after string, limit int) ([]T, error) {
	out, err := mongox.PageBy[T](ctx, c, filter, o, after, limit)
	return out, Problem(err, "")
}

// Where returns the filter on the fields with a non-empty value.
func Where(fields ...[2]string) bson.D {
	d := bson.D{}
	for _, f := range fields {
		if f[1] != "" {
			d = append(d, bson.E{Key: f[0], Value: f[1]})
		}
	}
	return d
}

// In returns the condition that key has one of values, or nil without values.
func In(key string, values []string) bson.D {
	if len(values) == 0 {
		return nil
	}
	return bson.D{{Key: key, Value: bson.D{{Key: "$in", Value: values}}}}
}

// And adds to d the conditions that are not empty.
func And(d bson.D, conds ...bson.D) bson.D {
	and := bson.A{}
	for _, c := range conds {
		if len(c) > 0 {
			and = append(and, c)
		}
	}
	if len(and) == 0 {
		return d
	}
	return append(d, bson.E{Key: "$and", Value: and})
}
