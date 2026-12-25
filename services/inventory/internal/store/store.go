// Package store holds the inventory MongoDB collections, indexes and query helpers.
package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Service is the service name used in events and audit records.
const Service = "inventory"

// Store gives access to the inventory database.
type Store struct {
	*docstore.Store
	Events *eventstore.Store

	Items         *mongo.Collection
	Locations     *mongo.Collection
	LocationTypes *mongo.Collection
	SiteSettings  *mongo.Collection
	Plans         *mongo.Collection
	Issues        *mongo.Collection
	EventLog      *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Store: docstore.New(client, db, Service), Events: eventstore.New(client, db, Service),
		Items: db.Collection("items"), Locations: db.Collection("locations"),
		LocationTypes: db.Collection("location_types"), SiteSettings: db.Collection("site_settings"),
		Plans: db.Collection("maintenance_plans"), Issues: db.Collection("issues"),
		EventLog: db.Collection(eventstore.Collection),
	}
}

func uniqueWhenSet(key string) mongo.IndexModel {
	return mongo.IndexModel{Keys: bson.D{{Key: key, Value: 1}}, Options: options.Index().SetUnique(true).
		SetPartialFilterExpression(bson.D{{Key: key, Value: bson.D{{Key: "$exists", Value: true}}}})}
}

// recent returns the index of the recent usage sort within keys.
func recent(keys ...string) mongo.IndexModel {
	d := mongox.Index(append([]string{"deleted_at"}, keys...)...).Keys.(bson.D)
	return mongo.IndexModel{Keys: append(d, bson.E{Key: "last_used_at", Value: -1}, bson.E{Key: "_id", Value: -1})}
}

// EnsureIndexes creates every index (one per query path; list queries sort on _id).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	idx := mongox.Index
	err := mongox.Indexes{
		s.Items: {
			uniqueWhenSet("short_code"), mongox.WhenSet("purge_at"),
			idx("site_id", "_id"), idx("location_path", "_id"), idx("location_id", "_id"), idx("kind", "_id"),
			idx("status", "_id"), idx("category", "_id"), idx("tags", "_id"), idx("project_id", "_id"),
			idx("search_terms", "_id"), idx("deleted_at", "_id"),
			recent(), recent("site_id"), recent("status"), recent("site_id", "status"),
			{Keys: bson.D{{Key: "low_stock", Value: 1}, {Key: "_id", Value: 1}},
				Options: options.Index().SetPartialFilterExpression(bson.D{{Key: "low_stock", Value: true}})},
		},
		s.Locations: {
			mongox.Unique("site_id", "parent_id", "name_key"), idx("path"), idx("site_id", "_id"),
			idx("parent_id", "_id"), idx("search_terms", "_id"), uniqueWhenSet("short_code"),
		},
		s.LocationTypes: {mongox.Unique("site_id", "key"), idx("site_id", "order")},
		s.Plans: {
			idx("item_id", "_id"), idx("site_id", "_id"), uniqueWhenSet("open_task.id"), idx("next_due_at"), idx("every_uses"),
		},
		s.Issues:   {idx("item_id", "_id"), idx("site_id", "_id"), idx("status", "_id"), idx("project_id", "_id"), idx("reported_by", "_id")},
		s.EventLog: {idx("meta.actor_id", "_id"), idx("data.item_id", "_id"), idx("type", "data.project_id"), idx("aggregate_id", "_id")},
	}.Ensure(ctx)
	if err != nil {
		return err
	}
	return s.Events.EnsureIndexes(ctx)
}

// Emit commits the effects of an action that writes nothing else.
func (s *Store) Emit(ctx context.Context, eff docstore.Effects) error {
	return s.TxEffects(ctx, func(context.Context) (docstore.Effects, error) { return eff, nil })
}

// Load returns the document matching filter, missing when there is none, or a store error
// converted by down.
func Load[T any](ctx context.Context, c *mongo.Collection, filter bson.D, missing error, down func(error) error) (T, error) {
	v, found, err := mongox.Get[T](ctx, c, filter)
	switch {
	case err != nil:
		return v, down(err)
	case !found:
		return v, missing
	}
	return v, nil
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

// InScope restricts filter to an authz lookup scope, given the fields holding the site, the project
// ("" when the resource has none) and the resource ID.
func InScope(filter bson.D, s authzclient.Scope, site, project, id string) bson.D {
	if s.All {
		return filter
	}
	in := func(key string, v []string) bson.D {
		return bson.D{{Key: key, Value: bson.D{{Key: "$in", Value: append([]string{}, v...)}}}}
	}
	or := bson.A{in(id, s.IDs)}
	if len(s.Sites) > 0 {
		or = append(or, in(site, s.Sites))
	}
	if len(s.Projects) > 0 && project != "" {
		or = append(or, in(project, s.Projects))
	}
	return append(filter, bson.E{Key: "$or", Value: or})
}

// Each calls fn for every document matching filter in the given order (exports). Store errors are
// converted by down.
func Each[T any](ctx context.Context, c *mongo.Collection, filter, sort bson.D, down func(error) error, fn func(T) error) error {
	cur, err := c.Find(ctx, filter, options.Find().SetSort(sort))
	if err != nil {
		return down(err)
	}
	defer func() { _ = cur.Close(ctx) }()
	for cur.Next(ctx) {
		var v T
		if err := cur.Decode(&v); err != nil {
			return down(err)
		}
		if err := fn(v); err != nil {
			return err
		}
	}
	return down(cur.Err())
}
