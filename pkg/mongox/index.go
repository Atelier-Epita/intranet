package mongox

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Index returns an ascending index on keys.
func Index(keys ...string) mongo.IndexModel {
	d := bson.D{}
	for _, k := range keys {
		d = append(d, bson.E{Key: k, Value: 1})
	}
	return mongo.IndexModel{Keys: d}
}

// Unique returns a unique ascending index on keys.
func Unique(keys ...string) mongo.IndexModel {
	m := Index(keys...)
	m.Options = options.Index().SetUnique(true)
	return m
}

// WhenSet returns an index on key covering only the documents having it.
func WhenSet(key string) mongo.IndexModel {
	m := Index(key)
	m.Options = options.Index().SetPartialFilterExpression(bson.D{{Key: key, Value: bson.D{{Key: "$exists", Value: true}}}})
	return m
}

// Indexes lists the indexes of each collection of a service.
type Indexes map[*mongo.Collection][]mongo.IndexModel

// Ensure creates every index.
func (x Indexes) Ensure(ctx context.Context) error {
	for c, models := range x {
		if err := EnsureIndexes(ctx, c, models...); err != nil {
			return err
		}
	}
	return nil
}
