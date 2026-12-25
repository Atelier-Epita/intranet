// Package store holds the sales MongoDB collections, indexes and write helpers.
//
// Documents are versioned: every write runs in a MongoDB transaction that also enqueues the
// domain events and audit records in the outbox.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Names of the legacy production collections.
const (
	LegacyItems   = "items"
	LegacyTasks   = "tasks"
	LegacyEvents  = "events"
	LegacyDesigns = "designs"
)

// treeLock is the counter written by every change of the category tree.
const treeLock = "category_tree"

// Service is the service name used in events and audit records.
const Service = "sales"

// Store gives access to the sales database.
type Store struct {
	*docstore.Store

	Categories *mongo.Collection
	Products   *mongo.Collection
	Assets     *mongo.Collection
	Promotions *mongo.Collection
	Orders     *mongo.Collection
	// Revisions keeps the snapshot of an order before each amendment.
	Revisions *mongo.Collection
	// Legacy holds, by name, the production collections from before projects owned them. They are
	// only read: by the import of projects, and to authorise the files of the old items.
	Legacy map[string]*mongo.Collection
	// Links holds the purchases linked to orders, lines and items.
	Links *mongo.Collection
	// Reservations holds the stock reserved in inventory for the resold lines of orders.
	Reservations *mongo.Collection
	// Counters holds the order number sequences per site and year.
	Counters *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Store:      docstore.New(client, db, Service),
		Categories: db.Collection("categories"), Products: db.Collection("products"), Assets: db.Collection("assets"),
		Promotions: db.Collection("promotions"), Orders: db.Collection("orders"), Revisions: db.Collection("order_revisions"),
		Counters: db.Collection("counters"), Links: db.Collection("purchase_links"), Reservations: db.Collection("stock_reservations"),
		Legacy: map[string]*mongo.Collection{
			LegacyItems: db.Collection("production_items"), LegacyTasks: db.Collection("production_tasks"),
			LegacyEvents: db.Collection("production_events"), LegacyDesigns: db.Collection("production_designs"),
		},
	}
}

// uniqueWhenSet is a unique index on key applied to the documents holding it.
func uniqueWhenSet(key string) mongo.IndexModel {
	return mongo.IndexModel{Keys: bson.D{{Key: key, Value: 1}}, Options: options.Index().SetUnique(true).
		SetPartialFilterExpression(bson.D{{Key: key, Value: bson.D{{Key: "$exists", Value: true}}}})}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	idx := mongox.Index
	// The lock of the category tree must exist: concurrent first upserts would collide.
	if _, err := s.Counters.UpdateOne(ctx, mongox.ByID(treeLock), By("$setOnInsert", By("seq", 0)), options.UpdateOne().SetUpsert(true)); err != nil && !mongox.IsDuplicate(err) {
		return err
	}
	return mongox.Indexes{
		s.Categories: {uniqueWhenSet("name_key"), idx("deleted_at", "_id"), mongox.WhenSet("purge_at")},
		s.Products: {
			uniqueWhenSet("sku_keys"), idx("deleted_at", "_id"), idx("deleted_at", "category_id", "_id"),
			idx("deleted_at", "category_id", "position", "_id"), mongox.WhenSet("option_groups.category_id"),
			idx("deleted_at", "kind", "_id"), idx("deleted_at", "active", "_id"), idx("search_terms", "_id"),
			idx("components.product_id"), mongox.WhenSet("purge_at"),
		},
		s.Assets: {idx("owner_type", "owner_id", "deleted_at", "_id"), idx("file_id")},
		s.Promotions: {uniqueWhenSet("code_key"), idx("deleted_at", "_id"), idx("deleted_at", "active", "_id"),
			idx("search_terms", "_id")},
		s.Orders: {
			uniqueWhenSet("number"), idx("deleted_at", "_id"), idx("deleted_at", "site_id", "_id"),
			idx("deleted_at", "status", "_id"), idx("deleted_at", "customer_id", "_id"), idx("search_terms", "_id"),
			idx("created_by", "_id"), idx("documents.id"),
		},
		s.Revisions:    {idx("order_id", "revision")},
		s.Reservations: {mongox.Unique("order_id", "line_id"), idx("order_id", "_id")},
		s.Links:        {idx("order_id", "_id"), idx("kind", "ref_id")},
	}.Ensure(ctx)
}
