package store

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Write errors.
var (
	// ErrConflict is returned when a document changed since it was loaded.
	ErrConflict = errors.New("store: concurrent modification")
	// ErrDuplicate is returned when a unique key is already used.
	ErrDuplicate = errors.New("store: duplicate key")
)

// Unavailable wraps a storage failure; nil stays nil and problems pass through.
func Unavailable(err error) error {
	var p *problem.Problem
	if err == nil || errors.As(err, &p) {
		return err
	}
	return problem.Unavailable("project store unavailable").Wrap(err)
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

// Load returns the document matching filter from the primary, or the missing error.
func Load[T any](ctx context.Context, c *mongo.Collection, filter bson.D, missing error) (T, error) {
	v, found, err := mongox.Get[T](ctx, c, filter)
	if err == nil && !found {
		return v, missing
	}
	return v, Unavailable(err)
}

// Aggregate runs a pipeline and decodes its results.
func Aggregate[T any](ctx context.Context, c *mongo.Collection, pipeline bson.A) ([]T, error) {
	out := []T{}
	cur, err := c.Aggregate(ctx, pipeline)
	if err == nil {
		err = cur.All(ctx, &out)
	}
	return out, Unavailable(err)
}

// By returns the filter on one field.
func By(key string, value any) bson.D { return bson.D{{Key: key, Value: value}} }

// In matches the values of list.
func In(list []string) bson.D { return By("$in", append([]string{}, list...)) }

// Unset matches the documents without the field key.
func Unset(key string) bson.E { return bson.E{Key: key, Value: By("$exists", false)} }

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

// Write runs fn in a transaction (retried on transient errors) that also enqueues the effects it
// returns. Concurrent changes and duplicate unique keys of the document of type typ are conflicts,
// problems pass through, anything else is unavailability.
func (s *Store) Write(ctx context.Context, typ string, fn func(ctx context.Context) (docstore.Effects, error)) error {
	err := s.TxEffects(ctx, fn)
	switch {
	case errors.Is(err, ErrConflict):
		return problem.Conflict("concurrent_modification", typ+" was modified concurrently, retry")
	case errors.Is(err, ErrDuplicate):
		return problem.Conflict(typ+"_exists", "a "+typ+" with the same unique key already exists")
	}
	return Unavailable(err)
}

// Effect returns the effects of a write with one event and one audit record.
func (s *Store) Effect(ctx context.Context, ev docstore.Event, action, resource string) docstore.Effects {
	return docstore.Effects{Events: []docstore.Event{ev}, Audit: []audit.Record{s.Record(ctx, action, resource)}}
}

// Insert stores new documents (possibly none).
func Insert[T any](ctx context.Context, c *mongo.Collection, docs ...T) error {
	if len(docs) == 0 {
		return nil
	}
	_, err := c.InsertMany(ctx, docs)
	return WriteErr("insert", c, err)
}

// Put writes doc with the given version: inserted when version is 1, otherwise replaced only
// when the stored version is version-1 (ErrConflict otherwise).
func Put(ctx context.Context, c *mongo.Collection, id string, version int64, doc any) error {
	if version <= 1 {
		_, err := c.InsertOne(ctx, doc)
		return WriteErr("insert", c, err)
	}
	res, err := c.ReplaceOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "version", Value: version - 1}}, doc)
	if err == nil && res.MatchedCount == 0 {
		return ErrConflict
	}
	return WriteErr("replace", c, err)
}

// WriteErr describes a failed write; unique key violations give ErrDuplicate.
func WriteErr(op string, c *mongo.Collection, err error) error {
	switch {
	case err == nil:
		return nil
	case mongox.IsDuplicate(err):
		return ErrDuplicate
	}
	return fmt.Errorf("store: %s %s: %w", op, c.Name(), err)
}
