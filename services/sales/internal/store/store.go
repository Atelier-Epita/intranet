// Package store holds the sales MongoDB collections, indexes, transactions and helpers.
//
// Catalogue documents are plain versioned documents: every write runs in a MongoDB transaction
// that also enqueues the domain events and audit records in the outbox.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

// Service is the service name used in events and audit records.
const Service = "sales"

// Store gives access to the sales database.
type Store struct {
	Client *mongo.Client
	DB     *mongo.Database
	outbox *outbox.Outbox

	Categories *mongo.Collection
	Products   *mongo.Collection
	Assets     *mongo.Collection
	Promotions *mongo.Collection
	Orders     *mongo.Collection
	// Revisions keeps the snapshot of an order before each amendment.
	Revisions *mongo.Collection
	// Items, Tasks and ItemEvents hold the production items, their tasks and their history.
	Items      *mongo.Collection
	Tasks      *mongo.Collection
	ItemEvents *mongo.Collection
	// Designs holds the assets attached in bulk to the items of an order; Links the purchases
	// linked to orders, lines and items.
	Designs *mongo.Collection
	Links   *mongo.Collection
	// Reservations holds the stock reserved in inventory for the resold lines of orders.
	Reservations *mongo.Collection
	// Counters holds the order number sequences per site and year.
	Counters *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Client: client, DB: db, outbox: outbox.New(db),
		Categories: db.Collection("categories"), Products: db.Collection("products"), Assets: db.Collection("assets"),
		Promotions: db.Collection("promotions"), Orders: db.Collection("orders"), Revisions: db.Collection("order_revisions"),
		Counters: db.Collection("counters"), Items: db.Collection("production_items"),
		Tasks: db.Collection("production_tasks"), ItemEvents: db.Collection("production_events"),
		Designs: db.Collection("production_designs"), Links: db.Collection("purchase_links"), Reservations: db.Collection("stock_reservations"),
	}
}

func idx(keys ...string) mongo.IndexModel {
	d := bson.D{}
	for _, k := range keys {
		d = append(d, bson.E{Key: k, Value: 1})
	}
	return mongo.IndexModel{Keys: d}
}

// unique is a unique compound index.
func unique(keys ...string) mongo.IndexModel {
	m := idx(keys...)
	m.Options = options.Index().SetUnique(true)
	return m
}

// uniqueWhenSet is a unique index on key applied to the documents holding it.
func uniqueWhenSet(key string) mongo.IndexModel {
	return mongo.IndexModel{Keys: bson.D{{Key: key, Value: 1}}, Options: options.Index().SetUnique(true).
		SetPartialFilterExpression(bson.D{{Key: key, Value: bson.D{{Key: "$exists", Value: true}}}})}
}

func partial(key string) mongo.IndexModel {
	return mongo.IndexModel{Keys: bson.D{{Key: key, Value: 1}}, Options: options.Index().
		SetPartialFilterExpression(bson.D{{Key: key, Value: bson.D{{Key: "$exists", Value: true}}}})}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	sets := []struct {
		c *mongo.Collection
		m []mongo.IndexModel
	}{
		{s.Categories, []mongo.IndexModel{uniqueWhenSet("name_key"), idx("deleted_at", "_id"), partial("purge_at")}},
		{s.Products, []mongo.IndexModel{
			uniqueWhenSet("sku_keys"), idx("deleted_at", "_id"), idx("deleted_at", "category_id", "_id"),
			idx("deleted_at", "kind", "_id"), idx("deleted_at", "active", "_id"), idx("search_terms", "_id"),
			idx("components.product_id"), partial("purge_at"),
		}},
		{s.Assets, []mongo.IndexModel{idx("owner_type", "owner_id", "deleted_at", "_id"), idx("file_id")}},
		{s.Promotions, []mongo.IndexModel{uniqueWhenSet("code_key"), idx("deleted_at", "_id"), idx("deleted_at", "active", "_id"),
			idx("search_terms", "_id")}},
		{s.Orders, []mongo.IndexModel{
			uniqueWhenSet("number"), idx("deleted_at", "_id"), idx("deleted_at", "site_id", "_id"),
			idx("deleted_at", "status", "_id"), idx("deleted_at", "customer_id", "_id"), idx("search_terms", "_id"),
			idx("documents.id"),
		}},
		{s.Revisions, []mongo.IndexModel{idx("order_id", "revision")}},
		{s.Items, []mongo.IndexModel{
			uniqueWhenSet("code"), idx("order_id", "_id"), idx("order_id", "line_id", "_id"), idx("project_id", "_id"),
			partial("parent_id"), idx("status", "_id"), idx("site_id", "_id"),
		}},
		{s.Tasks, []mongo.IndexModel{
			idx("order_id", "_id"), idx("item_id", "position"), idx("assignee_id", "status", "_id"), idx("status", "_id"),
		}},
		{s.ItemEvents, []mongo.IndexModel{idx("item_id", "_id"), idx("order_id", "_id")}},
		{s.Designs, []mongo.IndexModel{idx("order_id", "_id"), idx("order_id", "asset_id")}},
		{s.Reservations, []mongo.IndexModel{unique("order_id", "line_id"), idx("order_id", "_id")}},
		{s.Links, []mongo.IndexModel{idx("order_id", "_id"), idx("kind", "ref_id")}},
	}
	for _, set := range sets {
		if err := mongox.EnsureIndexes(ctx, set.c, set.m...); err != nil {
			return err
		}
	}
	return nil
}
