package discordapi

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// ErrDisabled is returned when no bot token is configured.
var ErrDisabled = problem.Unavailable("the Discord integration is disabled").WithCode("discord_disabled")

// Disabled is the API used without bot token: reads fail with ErrDisabled, removals are no-ops
// so that unlinking and erasure still drop the local records.
type Disabled struct{}

var _ API = Disabled{}

// BotUserID implements API.
func (Disabled) BotUserID(context.Context) (string, error) { return "", ErrDisabled }

// Guilds implements API.
func (Disabled) Guilds(context.Context) ([]Guild, error) { return nil, ErrDisabled }

// Guild implements API.
func (Disabled) Guild(context.Context, string) (Guild, error) { return Guild{}, ErrDisabled }

// Channels implements API.
func (Disabled) Channels(context.Context, string) ([]Channel, error) { return nil, ErrDisabled }

// Roles implements API.
func (Disabled) Roles(context.Context, string) ([]Role, error) { return nil, ErrDisabled }

// Member implements API.
func (Disabled) Member(context.Context, string, string) (Member, error) { return Member{}, ErrDisabled }

// Members implements API.
func (Disabled) Members(context.Context, string, string, int) ([]Member, error) {
	return nil, ErrDisabled
}

// SearchMembers implements API.
func (Disabled) SearchMembers(context.Context, string, string, int) ([]Member, error) {
	return nil, ErrDisabled
}

// AddRole implements API.
func (Disabled) AddRole(context.Context, string, string, string, string) error { return ErrDisabled }

// RemoveRole implements API (no-op).
func (Disabled) RemoveRole(context.Context, string, string, string, string) error { return nil }

// LeaveGuild implements API (no-op).
func (Disabled) LeaveGuild(context.Context, string) error { return nil }

// CreateEvent implements API.
func (Disabled) CreateEvent(context.Context, string, ScheduledEvent, string) (string, error) {
	return "", ErrDisabled
}

// UpdateEvent implements API.
func (Disabled) UpdateEvent(context.Context, string, string, ScheduledEvent, bool, string) error {
	return ErrDisabled
}

// DeleteEvent implements API (no-op).
func (Disabled) DeleteEvent(context.Context, string, string, string) error { return nil }

// User implements API.
func (Disabled) User(context.Context, string) (User, error) { return User{}, ErrDisabled }

// ExchangeCode implements API.
func (Disabled) ExchangeCode(context.Context, string, string, string) (string, error) {
	return "", ErrDisabled
}
