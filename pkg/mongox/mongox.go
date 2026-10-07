// Package mongox wraps the MongoDB driver with the project conventions.
package mongox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

// Config holds connection settings.
type Config struct {
	URI      string
	Database string
}

// Connect opens a client with majority writes and secondary-preferred reads.
func Connect(ctx context.Context, cfg Config) (*mongo.Client, *mongo.Database, error) {
	opts := options.Client().ApplyURI(cfg.URI).
		SetWriteConcern(writeconcern.Majority()).
		SetReadPreference(readpref.SecondaryPreferred()).
		SetServerSelectionTimeout(10 * time.Second)
	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, nil, fmt.Errorf("mongox: connect: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, nil, fmt.Errorf("mongox: ping: %w", err)
	}
	return client, client.Database(cfg.Database), nil
}

// Ping returns a readiness check for the client.
func Ping(client *mongo.Client) func(context.Context) error {
	return func(ctx context.Context) error { return client.Ping(ctx, readpref.Primary()) }
}

// Primary returns a collection handle that reads from the primary (read-after-write paths).
func Primary(c *mongo.Collection) *mongo.Collection {
	return c.Database().Collection(c.Name(), options.Collection().SetReadPreference(readpref.Primary()))
}

// WithTransaction runs fn in a transaction, retrying transient errors.
func WithTransaction(ctx context.Context, client *mongo.Client, fn func(ctx context.Context) error) error {
	sess, err := client.StartSession()
	if err != nil {
		return fmt.Errorf("mongox: start session: %w", err)
	}
	defer sess.EndSession(context.WithoutCancel(ctx))
	txOpts := options.Transaction().SetReadPreference(readpref.Primary())
	_, err = sess.WithTransaction(ctx, func(ctx context.Context) (any, error) {
		return nil, fn(ctx)
	}, txOpts)
	return err
}

// EnsureIndexes creates the given indexes on a collection.
func EnsureIndexes(ctx context.Context, c *mongo.Collection, models ...mongo.IndexModel) error {
	if len(models) == 0 {
		return nil
	}
	if _, err := c.Indexes().CreateMany(ctx, models); err != nil {
		return fmt.Errorf("mongox: indexes on %s: %w", c.Name(), err)
	}
	return nil
}

// IsDuplicate reports whether err is a duplicate key error.
func IsDuplicate(err error) bool { return mongo.IsDuplicateKeyError(err) }

// IsNotFound reports whether err means no document matched.
func IsNotFound(err error) bool { return errors.Is(err, mongo.ErrNoDocuments) }

// AfterID returns a filter for cursor pagination on _id (ascending).
func AfterID(filter bson.D, after string) bson.D {
	if after == "" {
		return filter
	}
	return append(filter, bson.E{Key: "_id", Value: bson.D{{Key: "$gt", Value: after}}})
}

// NotDeleted adds the soft-delete exclusion to a filter.
func NotDeleted(filter bson.D) bson.D {
	return append(filter, bson.E{Key: "deleted_at", Value: nil})
}
