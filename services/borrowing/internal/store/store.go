// Package store holds the borrowing MongoDB collections and indexes.
package store

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Service is the service name used in events and audit records.
const Service = "borrowing"

// ResolvedStatuses are the sheet statuses that no longer hold any item.
var ResolvedStatuses = []string{"returned", "cancelled"}

// Store gives access to the borrowing database.
type Store struct {
	*docstore.Store
	Events  *eventstore.Store
	Sheets  *mongo.Collection
	Persons *mongo.Collection
	// Erasures holds member erasures deferred while the member still holds items.
	Erasures *mongo.Collection
	events   *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Store: docstore.New(client, db, Service), Events: eventstore.New(client, db, Service),
		Sheets: db.Collection("sheets"), Persons: db.Collection("persons"), Erasures: db.Collection("member_erasures"),
		events: db.Collection(eventstore.Collection),
	}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	err := mongox.Indexes{
		s.Sheets: {
			mongox.Index("site_id", "_id"), mongox.Index("status", "_id"), mongox.Index("project_id", "_id"),
			mongox.Index("created_by", "_id"), mongox.Index("borrower.member_id", "_id"),
			mongox.Index("borrower.person_id", "status"), mongox.Index("item_ids", "_id"),
			mongox.Index("search_terms", "_id"), mongox.Index("status", "due_at"),
			mongox.WhenSet("borrower.erased"), mongox.WhenSet("returned_at"), mongox.WhenSet("cancelled_at"),
		},
		s.Persons: {
			mongox.Index("search_terms", "_id"), mongox.Index("status", "_id"), mongox.Index("site_ids", "_id"),
			mongox.WhenSet("archive_at"), mongox.WhenSet("shred_at"),
		},
	}.Ensure(ctx)
	if err != nil {
		return err
	}
	return s.Events.EnsureIndexes(ctx)
}

// Audit records a sensitive read, which must be refused when this fails.
func (s *Store) Audit(ctx context.Context, rec audit.Record) error {
	if err := s.Enqueue(ctx, docstore.Effects{Audit: []audit.Record{rec}}); err != nil {
		return problem.Unavailable("audit unavailable").Wrap(err)
	}
	return nil
}

// DropEventContacts removes the contact older versions stored in the events of a person, or of everybody
// when personID is empty: it would stay readable until the key of the person is destroyed. It returns the
// number of events changed.
func (s *Store) DropEventContacts(ctx context.Context, personID string) (int64, error) {
	set := bson.D{{Key: "$exists", Value: true}}
	filter := bson.D{{Key: "aggregate_type", Value: "person"},
		{Key: "$or", Value: bson.A{bson.D{{Key: "data.pii.email", Value: set}}, bson.D{{Key: "data.pii.phone", Value: set}}}}}
	if personID != "" {
		filter = append(filter, bson.E{Key: "aggregate_id", Value: personID})
	}
	res, err := s.events.UpdateMany(ctx, filter,
		bson.D{{Key: "$unset", Value: bson.D{{Key: "data.pii.email", Value: ""}, {Key: "data.pii.phone", Value: ""}}}})
	if err != nil {
		return 0, err
	}
	return res.ModifiedCount, nil
}

// Batch runs fn on every item, even after a failure, and returns how many were done.
func Batch[T any](items []T, fn func(T) (done bool, err error)) (int, error) {
	n := 0
	var errs []error
	for _, v := range items {
		done, err := fn(v)
		if err != nil {
			errs = append(errs, err)
		} else if done {
			n++
		}
	}
	return n, errors.Join(errs...)
}

// EraseBorrower is the update removing the name index of sheets and flagging their borrower as erased.
var EraseBorrower = bson.D{
	{Key: "$set", Value: bson.D{{Key: "search_terms", Value: bson.A{}}, {Key: "borrower.erased", Value: true}}},
	{Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}},
}
