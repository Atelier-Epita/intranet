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
	// ErrDuplicate is returned when a unique key (name, SKU) is already used.
	ErrDuplicate = errors.New("store: duplicate key")
)

// Write runs fn in a transaction (retried on transient errors) that also enqueues the effects it
// returns. Concurrent changes and duplicate unique keys of the document of type typ are conflicts,
// problems pass through, anything else is unavailability.
func (s *Store) Write(ctx context.Context, typ string, fn func(ctx context.Context) (docstore.Effects, error)) error {
	err := s.TxEffects(ctx, fn)
	var p *problem.Problem
	switch {
	case errors.Is(err, ErrConflict):
		return problem.Conflict("concurrent_modification", typ+" was modified concurrently, retry")
	case errors.Is(err, ErrDuplicate):
		return problem.Conflict(typ+"_exists", "a "+typ+" with the same unique key already exists")
	case errors.As(err, &p):
		return p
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
	return writeErr("insert", c, err)
}

// Put writes doc with the given version: inserted when version is 1, otherwise replaced only
// when the stored version is version-1 (ErrConflict otherwise). Unique key violations give
// ErrDuplicate (IDs are fresh ULIDs, so an insert never collides on _id).
func Put(ctx context.Context, c *mongo.Collection, id string, version int64, doc any) error {
	if version <= 1 {
		_, err := c.InsertOne(ctx, doc)
		return writeErr("insert", c, err)
	}
	res, err := c.ReplaceOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "version", Value: version - 1}}, doc)
	if err == nil && res.MatchedCount == 0 {
		return ErrConflict
	}
	return writeErr("replace", c, err)
}

func writeErr(op string, c *mongo.Collection, err error) error {
	switch {
	case err == nil:
		return nil
	case mongox.IsDuplicate(err):
		return ErrDuplicate
	}
	return fmt.Errorf("store: %s %s: %w", op, c.Name(), err)
}

// Next increments and returns the counter key (created at 1).
func (s *Store) Next(ctx context.Context, key string) (int64, error) {
	var doc struct {
		Seq int64 `bson:"seq"`
	}
	err := s.Counters.FindOneAndUpdate(ctx, mongox.ByID(key), By("$inc", By("seq", 1)),
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&doc)
	return doc.Seq, Unavailable(err)
}

// LockTree makes the transactions changing the category tree conflict with each other.
func (s *Store) LockTree(ctx context.Context) error {
	_, err := s.Counters.UpdateOne(ctx, mongox.ByID(treeLock), By("$inc", By("seq", 1)))
	return err
}
