// Package rolesync maps intranet roles to Discord roles and keeps the members of authorized
// guilds in sync. Only the roles the bot added (recorded in managed_roles) are ever removed.
package rolesync

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// RoleSource returns the global intranet roles of users (authz UserRoles).
type RoleSource interface {
	UserRoles(ctx context.Context, userIDs []string) (map[string][]string, error)
}

// Syncer manages role mappings and member roles.
type Syncer struct {
	Store *store.Store
	API   discordapi.API
	Roles RoleSource
	Log   *slog.Logger
	Now   func() time.Time

	locks sync.Map
}

func (s *Syncer) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// lock serialises the reconciles of one key in this process.
func (s *Syncer) lock(key string) func() {
	v, _ := s.locks.LoadOrStore(key, &sync.Mutex{})
	m := v.(*sync.Mutex)
	m.Lock()
	return m.Unlock
}

// Role is a guild role with its assignability by the bot.
type Role struct {
	discordapi.Role
	// Privileged reports an administration or moderation permission (never assigned).
	Privileged bool
	Assignable bool
}

// GuildRoles returns the roles of a guild sorted by position (highest first) and the position
// of the bot's highest role. A role is assignable when it sits below that position, is not
// managed by an integration, is not @everyone and carries no administration or moderation
// permission (discordapi.PrivilegedPermissions): a guild.update holder must not be able to hand
// out moderator rights through a mapping.
func (s *Syncer) GuildRoles(ctx context.Context, guildID string) ([]Role, int, error) {
	roles, err := s.API.Roles(ctx, guildID)
	if err != nil {
		return nil, 0, err
	}
	botID, err := s.API.BotUserID(ctx)
	if err != nil {
		return nil, 0, err
	}
	bot, err := s.API.Member(ctx, guildID, botID)
	if err != nil {
		return nil, 0, err
	}
	top := 0
	for _, r := range roles {
		if slices.Contains(bot.RoleIDs, r.ID) && r.Position > top {
			top = r.Position
		}
	}
	out := make([]Role, len(roles))
	for i, r := range roles {
		priv := r.Privileged()
		out[i] = Role{Role: r, Privileged: priv, Assignable: r.ID != guildID && !r.Managed && !priv && r.Position < top}
	}
	slices.SortStableFunc(out, func(a, b Role) int {
		if a.Position != b.Position {
			return b.Position - a.Position
		}
		return compareIDs(a.ID, b.ID)
	})
	return out, top, nil
}

// assignable returns the IDs of the assignable roles of a guild.
func (s *Syncer) assignable(ctx context.Context, guildID string) (map[string]bool, error) {
	roles, _, err := s.GuildRoles(ctx, guildID)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, r := range roles {
		if r.Assignable {
			out[r.ID] = true
		}
	}
	return out, nil
}

// compareIDs orders snowflakes numerically.
func compareIDs(a, b string) int {
	switch {
	case len(a) != len(b):
		return len(a) - len(b)
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// TopRole returns the position of the bot's highest role in a guild.
func (s *Syncer) TopRole(ctx context.Context, guildID string) (int, error) {
	_, top, err := s.GuildRoles(ctx, guildID)
	return top, err
}
