// Package discordapi hides the Discord client library behind a small interface: the REST calls
// the service needs, the OAuth2 code exchange and the gateway events it listens to.
package discordapi

import (
	"context"
	"errors"
	"time"
)

// Errors returned by API implementations.
var (
	// ErrNotFound reports an unknown guild, member, role or scheduled event.
	ErrNotFound = errors.New("discordapi: not found")
	// ErrInvalidGrant reports an invalid, expired or already used OAuth2 code.
	ErrInvalidGrant = errors.New("discordapi: invalid grant")
)

// Guild is a guild the bot belongs to.
type Guild struct {
	ID      string
	Name    string
	IconURL string
}

// Channel types.
const (
	ChannelText         = "text"
	ChannelVoice        = "voice"
	ChannelCategory     = "category"
	ChannelAnnouncement = "announcement"
	ChannelStage        = "stage"
	ChannelForum        = "forum"
	ChannelOther        = "other"
)

// Channel is a guild channel.
type Channel struct {
	ID       string
	Name     string
	Type     string
	ParentID string
	Position int
}

// Role is a guild role.
type Role struct {
	ID       string
	Name     string
	Color    int
	Position int
	Managed  bool
	// Permissions is the guild-level permission bit set of the role.
	Permissions int64
}

// User is a Discord user (looked up live, never stored).
type User struct {
	ID          string
	Username    string
	DisplayName string
	AvatarURL   string
	Bot         bool
}

// Member is a guild member.
type Member struct {
	User    User
	Nick    string
	RoleIDs []string
}

// ScheduledEvent is an EXTERNAL, GUILD_ONLY scheduled event.
type ScheduledEvent struct {
	Name        string
	Description string
	Location    string
	Start       time.Time
	End         time.Time
}

// API is the Discord REST API used by the service (bot token, except the code exchange).
type API interface {
	// BotUserID returns the bot user ID.
	BotUserID(ctx context.Context) (string, error)
	// Guilds lists the guilds the bot belongs to.
	Guilds(ctx context.Context) ([]Guild, error)
	// Guild returns a guild the bot belongs to.
	Guild(ctx context.Context, guildID string) (Guild, error)
	Channels(ctx context.Context, guildID string) ([]Channel, error)
	Roles(ctx context.Context, guildID string) ([]Role, error)
	// Member returns a guild member (ErrNotFound when not a member).
	Member(ctx context.Context, guildID, userID string) (Member, error)
	// Members lists up to limit members by user ID after the given one.
	Members(ctx context.Context, guildID, after string, limit int) ([]Member, error)
	// SearchMembers lists up to limit members whose username or nickname starts with query.
	SearchMembers(ctx context.Context, guildID, query string, limit int) ([]Member, error)
	AddRole(ctx context.Context, guildID, userID, roleID, reason string) error
	// RemoveRole removes a role; a missing member or role is not an error.
	RemoveRole(ctx context.Context, guildID, userID, roleID, reason string) error
	// LeaveGuild leaves a guild; not being in it is not an error.
	LeaveGuild(ctx context.Context, guildID string) error
	// CreateEvent creates a scheduled event and returns its ID.
	CreateEvent(ctx context.Context, guildID string, e ScheduledEvent, reason string) (string, error)
	// UpdateEvent updates a scheduled event; times are sent only when withTimes is set.
	UpdateEvent(ctx context.Context, guildID, eventID string, e ScheduledEvent, withTimes bool, reason string) error
	// DeleteEvent deletes a scheduled event; a missing event is not an error.
	DeleteEvent(ctx context.Context, guildID, eventID, reason string) error
	// User returns a user by ID.
	User(ctx context.Context, userID string) (User, error)
	// ExchangeCode exchanges an OAuth2 authorization code (PKCE) and returns the ID of the
	// authorizing user. The access token is discarded.
	ExchangeCode(ctx context.Context, code, verifier, redirectURL string) (string, error)
}

// Handler receives the gateway events.
type Handler interface {
	// GuildAvailable is called when the bot joins a guild or reconnects to it.
	GuildAvailable(ctx context.Context, guildID string)
	// GuildRemoved is called when the bot leaves or is removed from a guild.
	GuildRemoved(ctx context.Context, guildID string)
	// MemberJoined is called when a user joins a guild.
	MemberJoined(ctx context.Context, guildID, userID string)
}

// Gateway is a live connection to Discord.
type Gateway interface {
	// Run connects and dispatches events to h until ctx is done.
	Run(ctx context.Context, h Handler) error
}
