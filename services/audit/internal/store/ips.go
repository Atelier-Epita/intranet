package store

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// recordIP is the address of the actor of a record. immudb never forgets: addresses expire here instead.
type recordIP struct {
	ID        string    `bson:"_id"`
	IP        string    `bson:"ip"`
	ExpiresAt time.Time `bson:"expires_at"`
}

// ips keeps the addresses of the records for a limited time.
type ips struct {
	coll *mongo.Collection
	keep time.Duration
}

func (s ips) ensureIndexes(ctx context.Context) error {
	return mongox.EnsureIndexes(ctx, s.coll, mongo.IndexModel{
		Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0),
	})
}

// put stores the address of r; storing it twice is a no-op.
func (s ips) put(ctx context.Context, r audit.Record) error {
	expires := r.Time.Add(s.keep)
	if r.IP == "" || !expires.After(time.Now()) {
		return nil
	}
	_, err := s.coll.InsertOne(ctx, recordIP{ID: r.ID, IP: r.IP, ExpiresAt: expires})
	if err != nil && !mongox.IsDuplicate(err) {
		return fmt.Errorf("store: address: %w", err)
	}
	return nil
}

// fill sets the addresses still kept of recs. Records older than this store hold theirs in immudb.
func (s ips) fill(ctx context.Context, recs []audit.Record) error {
	byID := map[string]*audit.Record{}
	ids := bson.A{}
	for i := range recs {
		if recs[i].IP == "" {
			byID[recs[i].ID] = &recs[i]
			ids = append(ids, recs[i].ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	found, err := mongox.Find[recordIP](ctx, s.coll, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: ids}}}})
	if err != nil {
		return fmt.Errorf("store: addresses: %w", err)
	}
	for _, f := range found {
		byID[f.ID].IP = f.IP
	}
	return nil
}
