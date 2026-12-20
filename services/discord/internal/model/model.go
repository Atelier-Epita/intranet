// Package model holds the documents stored by the discord service. Nothing here is a name, an
// e-mail or a Discord username: those are looked up live.
package model

import "time"

// Guild statuses.
const (
	StatusPending    = "pending"
	StatusAuthorized = "authorized"
	// StatusRevoking marks a guild being revoked: the bot no longer acts there and the
	// reconcile finishes the revocation if it was interrupted.
	StatusRevoking = "revoking"
)

// Guild is a Discord guild (server) the bot belongs to.
type Guild struct {
	ID           string     `bson:"_id"`
	Status       string     `bson:"status"`
	EventSync    bool       `bson:"event_sync"`
	AuthorizedAt *time.Time `bson:"authorized_at,omitempty"`
	AuthorizedBy string     `bson:"authorized_by,omitempty"`
	// RevokeLeave asks the bot to leave the guild once revoked.
	RevokeLeave bool      `bson:"revoke_leave,omitempty"`
	CreatedAt   time.Time `bson:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at"`
}

// Authorized reports whether the bot may act in the guild.
func (g Guild) Authorized() bool { return g.Status == StatusAuthorized }

// Mapping maps an intranet global role to Discord roles of a guild.
type Mapping struct {
	ID             string    `bson:"_id"`
	GuildID        string    `bson:"guild_id"`
	IntranetRoleID string    `bson:"intranet_role_id"`
	DiscordRoleIDs []string  `bson:"discord_role_ids"`
	UpdatedAt      time.Time `bson:"updated_at"`
}

// MappingID returns the document ID of a mapping.
func MappingID(guildID, roleID string) string { return guildID + ":" + roleID }

// Managed records a role the bot added to a member: only these are ever removed.
type Managed struct {
	ID            string    `bson:"_id"`
	GuildID       string    `bson:"guild_id"`
	DiscordUserID string    `bson:"discord_user_id"`
	DiscordRoleID string    `bson:"discord_role_id"`
	CreatedAt     time.Time `bson:"created_at"`
}

// ManagedID returns the document ID of a managed role.
func ManagedID(guildID, userID, roleID string) string { return guildID + ":" + userID + ":" + roleID }

// Link binds an intranet user (Keycloak ID) to a Discord user ID.
type Link struct {
	UserID        string    `bson:"_id"`
	DiscordUserID string    `bson:"discord_user_id"`
	LinkedAt      time.Time `bson:"linked_at"`
}

// LinkState is a pending account linking (single use, expires after store.LinkStateTTL).
type LinkState struct {
	// ID is the SHA-256 of the state sent to Discord.
	ID        string    `bson:"_id"`
	UserID    string    `bson:"user_id"`
	Verifier  string    `bson:"verifier"`
	CreatedAt time.Time `bson:"created_at"`
}

// Synced maps an intranet event occurrence to the Discord scheduled event pushed to a guild.
type Synced struct {
	ID              string    `bson:"_id"`
	GuildID         string    `bson:"guild_id"`
	IntranetEventID string    `bson:"intranet_event_id"`
	DiscordEventID  string    `bson:"discord_event_id"`
	StartsAt        time.Time `bson:"starts_at"`
	EndsAt          time.Time `bson:"ends_at"`
	// Hash is the hash of the content last pushed.
	Hash     string    `bson:"hash"`
	SyncedAt time.Time `bson:"synced_at"`
}

// SyncedID returns the document ID of a synced event.
func SyncedID(guildID, eventID string) string { return guildID + ":" + eventID }
