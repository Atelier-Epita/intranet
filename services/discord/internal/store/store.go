// Package store holds the discord MongoDB collections, indexes and write helpers.
package store

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// Service is the service name used in audit records and as the service principal ID. authz
// only answers UserRoles for this principal ID (services/authz rpc.UserRolesReader).
const Service = "discord"

// LinkStateTTL is the lifetime of an account linking state.
const LinkStateTTL = 10 * time.Minute

// Store gives access to the discord database.
type Store struct {
	Client *mongo.Client
	DB     *mongo.Database
	outbox *outbox.Outbox

	Guilds       *mongo.Collection
	RoleMappings *mongo.Collection
	ManagedRoles *mongo.Collection
	Links        *mongo.Collection
	LinkStates   *mongo.Collection
	SyncedEvents *mongo.Collection
}

// New returns a store on db.
func New(client *mongo.Client, db *mongo.Database) *Store {
	return &Store{
		Client: client, DB: db, outbox: outbox.New(db),
		Guilds: db.Collection("guilds"), RoleMappings: db.Collection("role_mappings"),
		ManagedRoles: db.Collection("managed_roles"), Links: db.Collection("links"),
		LinkStates: db.Collection("link_states"), SyncedEvents: db.Collection("synced_events"),
	}
}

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

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	ttl := mongo.IndexModel{Keys: bson.D{{Key: "created_at", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(int32(LinkStateTTL / time.Second))}
	sets := []struct {
		c *mongo.Collection
		m []mongo.IndexModel
	}{
		{s.Guilds, []mongo.IndexModel{idx(false, "status", "_id")}},
		{s.RoleMappings, []mongo.IndexModel{idx(true, "guild_id", "intranet_role_id")}},
		{s.ManagedRoles, []mongo.IndexModel{idx(false, "guild_id", "discord_user_id"), idx(false, "discord_user_id")}},
		{s.Links, []mongo.IndexModel{idx(true, "discord_user_id")}},
		{s.LinkStates, []mongo.IndexModel{ttl}},
		{s.SyncedEvents, []mongo.IndexModel{idx(true, "guild_id", "intranet_event_id"), idx(false, "intranet_event_id")}},
	}
	for _, set := range sets {
		if err := mongox.EnsureIndexes(ctx, set.c, set.m...); err != nil {
			return err
		}
	}
	return nil
}

// Tx runs fn in a transaction that also enqueues the audit records.
func (s *Store) Tx(ctx context.Context, recs []audit.Record, fn func(ctx context.Context) error) error {
	return mongox.WithTransaction(ctx, s.Client, func(ctx context.Context) error {
		if err := fn(ctx); err != nil {
			return err
		}
		return s.Audit(ctx, recs...)
	})
}

// Audit enqueues audit records.
func (s *Store) Audit(ctx context.Context, recs ...audit.Record) error {
	msgs := make([]outbox.Message, 0, len(recs))
	for _, r := range recs {
		m, err := outbox.FromAudit(r)
		if err != nil {
			return err
		}
		msgs = append(msgs, m)
	}
	return s.outbox.Add(ctx, msgs...)
}

// Record returns an audit record for the principal in ctx.
func Record(ctx context.Context, action string, resource arn.ARN) audit.Record {
	return audit.New(ctx, Service, action, resource.String(), audit.Success)
}

// GuildARN returns the ARN of a guild ("*" for every guild).
func GuildARN(guildID string) arn.ARN { return arn.New(Service, arn.Wildcard, "guild", guildID) }

// MappingARN returns the ARN of a role mapping.
func MappingARN(guildID, roleID string) arn.ARN {
	return arn.New(Service, arn.Wildcard, "guild", guildID, "role-mapping", roleID)
}

// LinkARN returns the ARN of the Discord link of a user.
func LinkARN(userID string) arn.ARN { return arn.New(Service, arn.Wildcard, "link", userID) }

// ServiceContext returns ctx acting as the discord service (audit records of background jobs).
func ServiceContext(ctx context.Context) context.Context {
	return principal.WithContext(ctx, principal.Principal{ID: Service, Kind: principal.KindService,
		RequestID: principal.FromContext(ctx).RequestID})
}

// Find reads the documents matching filter with the given options.
func Find[T any](ctx context.Context, c *mongo.Collection, filter bson.D, opts ...options.Lister[options.FindOptions]) ([]T, error) {
	cur, err := c.Find(ctx, filter, opts...)
	if err != nil {
		return nil, fmt.Errorf("store: find %s: %w", c.Name(), err)
	}
	out := []T{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, fmt.Errorf("store: decode %s: %w", c.Name(), err)
	}
	return out, nil
}

// Page reads up to limit documents matching filter after the given _id, ascending.
func Page[T any](ctx context.Context, c *mongo.Collection, filter bson.D, after string, limit int) ([]T, error) {
	return Find[T](ctx, c, mongox.AfterID(filter, after),
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(int64(limit)))
}

// Get loads one document matching filter from the primary; found is false when missing.
func Get[T any](ctx context.Context, c *mongo.Collection, filter bson.D) (T, bool, error) {
	var v T
	err := mongox.Primary(c).FindOne(ctx, filter).Decode(&v)
	switch {
	case mongox.IsNotFound(err):
		return v, false, nil
	case err != nil:
		return v, false, fmt.Errorf("store: get %s: %w", c.Name(), err)
	}
	return v, true, nil
}

// ByID returns the filter on _id.
func ByID(id string) bson.D { return bson.D{{Key: "_id", Value: id}} }

// Eq returns a one-field equality filter.
func Eq(key string, v any) bson.D { return bson.D{{Key: key, Value: v}} }
