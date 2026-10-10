package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// idx returns an index on keys (ascending).
func idx(unique bool, keys ...string) mongo.IndexModel {
	d := bson.D{}
	for _, k := range keys {
		d = append(d, bson.E{Key: k, Value: 1})
	}
	m := mongo.IndexModel{Keys: d}
	if unique {
		m.Options = options.Index().SetUnique(true)
	}
	return m
}

// partial returns an index on key restricted to documents where key exists.
func partial(key string, unique bool) mongo.IndexModel {
	o := options.Index().SetPartialFilterExpression(bson.D{{Key: key, Value: bson.D{{Key: "$exists", Value: true}}}})
	if unique {
		o.SetUnique(true)
	}
	return mongo.IndexModel{Keys: bson.D{{Key: key, Value: 1}}, Options: o}
}

func recentIndex(keys ...string) mongo.IndexModel {
	d := bson.D{{Key: "deleted_at", Value: 1}}
	for _, key := range keys {
		d = append(d, bson.E{Key: key, Value: 1})
	}
	d = append(d, bson.E{Key: "last_used_at", Value: -1}, bson.E{Key: "_id", Value: -1})
	return mongo.IndexModel{Keys: d}
}

// EnsureIndexes creates every index (one per query path; list queries sort on _id).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	sets := []struct {
		c *mongo.Collection
		m []mongo.IndexModel
	}{
		{s.Items, []mongo.IndexModel{
			partial("short_code", true), partial("purge_at", false),
			idx(false, "site_id", "_id"), idx(false, "location_path", "_id"), idx(false, "location_id", "_id"),
			idx(false, "kind", "_id"), idx(false, "status", "_id"), idx(false, "category", "_id"),
			idx(false, "tags", "_id"), idx(false, "project_id", "_id"), idx(false, "search_terms", "_id"),
			idx(false, "deleted_at", "_id"),
			recentIndex(), recentIndex("site_id"), recentIndex("status"), recentIndex("site_id", "status"),
			{Keys: bson.D{{Key: "low_stock", Value: 1}, {Key: "_id", Value: 1}},
				Options: options.Index().SetPartialFilterExpression(bson.D{{Key: "low_stock", Value: true}})},
		}},
		{s.Locations, []mongo.IndexModel{
			idx(true, "site_id", "parent_id", "name_key"), idx(false, "path"), idx(false, "site_id", "_id"),
			idx(false, "parent_id", "_id"), idx(false, "search_terms", "_id"),
		}},
		{s.LocationTypes, []mongo.IndexModel{idx(true, "site_id", "key"), idx(false, "site_id", "order")}},
		{s.Plans, []mongo.IndexModel{
			idx(false, "item_id", "_id"), idx(false, "site_id", "_id"), partial("open_task.id", true),
			idx(false, "next_due_at"), idx(false, "every_uses"),
		}},
		{s.Issues, []mongo.IndexModel{
			idx(false, "item_id", "_id"), idx(false, "site_id", "_id"), idx(false, "status", "_id"),
			idx(false, "project_id", "_id"),
		}},
		{s.EventLog, []mongo.IndexModel{
			idx(false, "data.item_id", "_id"), idx(false, "type", "data.project_id"),
			idx(false, "aggregate_id", "_id"),
		}},
	}
	for _, set := range sets {
		if err := mongox.EnsureIndexes(ctx, set.c, set.m...); err != nil {
			return err
		}
	}
	return s.Events.EnsureIndexes(ctx)
}
