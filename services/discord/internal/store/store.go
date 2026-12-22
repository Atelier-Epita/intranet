// Package store holds the discord MongoDB collections and indexes.
package store

import (
	"context"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Service is the service name used in audit records and as the service principal ID. authz
// only answers UserRoles for this principal ID (services/authz rpc.UserRolesReader).
const Service = "discord"

// LinkStateTTL is the lifetime of an account linking state.
const LinkStateTTL = 10 * time.Minute

// Store gives access to the discord database.
type Store struct {
	*docstore.Store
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
		Store:  docstore.New(client, db, Service),
		Guilds: db.Collection("guilds"), RoleMappings: db.Collection("role_mappings"),
		ManagedRoles: db.Collection("managed_roles"), Links: db.Collection("links"),
		LinkStates: db.Collection("link_states"), SyncedEvents: db.Collection("synced_events"),
	}
}

// EnsureIndexes creates every index (one per query path).
func (s *Store) EnsureIndexes(ctx context.Context) error {
	return mongox.Indexes{
		s.Guilds:       {mongox.Index("status", "_id")},
		s.RoleMappings: {mongox.Unique("guild_id", "intranet_role_id")},
		s.ManagedRoles: {mongox.Index("guild_id", "discord_user_id"), mongox.Index("discord_user_id")},
		s.Links:        {mongox.Unique("discord_user_id")},
		s.LinkStates: {{Keys: bson.D{{Key: "created_at", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(int32(LinkStateTTL / time.Second))}},
		s.SyncedEvents: {mongox.Unique("guild_id", "intranet_event_id"), mongox.Index("intranet_event_id")},
	}.Ensure(ctx)
}

// GuildARN returns the ARN of a guild ("*" for every guild).
func GuildARN(guildID string) arn.ARN { return arn.New(Service, arn.Wildcard, "guild", guildID) }

// MappingARN returns the ARN of a role mapping.
func MappingARN(guildID, roleID string) arn.ARN {
	return arn.New(Service, arn.Wildcard, "guild", guildID, "role-mapping", roleID)
}

// LinkARN returns the ARN of the Discord link of a user.
func LinkARN(userID string) arn.ARN { return arn.New(Service, arn.Wildcard, "link", userID) }

// Eq returns a one-field equality filter.
func Eq(key string, v any) bson.D { return bson.D{{Key: key, Value: v}} }

// Distinct returns the distinct values of a string field.
func Distinct(ctx context.Context, c *mongo.Collection, field string) ([]string, error) {
	var out []string
	err := c.Distinct(ctx, field, bson.D{}).Decode(&out)
	return out, err
}

// Locks serialises the work on a key within this process.
type Locks struct{ m sync.Map }

// Lock takes the lock of key and returns the function releasing it.
func (l *Locks) Lock(key string) (unlock func()) {
	v, _ := l.m.LoadOrStore(key, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}
