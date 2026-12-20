package discordapi

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Fake is an in-memory Discord used by tests.
type Fake struct {
	mu       sync.Mutex
	BotID    string
	guilds   map[string]Guild
	channels map[string][]Channel
	roles    map[string][]Role
	members  map[string]map[string]*Member
	events   map[string]map[string]ScheduledEvent
	users    map[string]User
	codes    map[string][2]string
	seq      int
	// Fail makes every call fail with a dependency error.
	Fail bool
	// Calls counts calls by method name.
	Calls map[string]int
	// Reasons records the audit log reasons sent.
	Reasons []string
	// Before, when set, runs before every call (outside the lock) with the method name.
	Before func(name string)
}

// NewFake returns an empty fake Discord whose bot user is "1".
func NewFake() *Fake {
	return &Fake{BotID: "1", guilds: map[string]Guild{}, channels: map[string][]Channel{}, roles: map[string][]Role{},
		members: map[string]map[string]*Member{}, events: map[string]map[string]ScheduledEvent{},
		users: map[string]User{}, codes: map[string][2]string{}, Calls: map[string]int{}}
}

// AddGuild adds a guild with its @everyone role (ID = guild ID) and the bot as a member holding botRole.
func (f *Fake) AddGuild(g Guild, botRole Role, roles ...Role) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.guilds[g.ID] = g
	f.roles[g.ID] = append([]Role{{ID: g.ID, Name: "@everyone"}, botRole}, roles...)
	f.members[g.ID] = map[string]*Member{f.BotID: {User: User{ID: f.BotID, Username: "bot", Bot: true}, RoleIDs: []string{botRole.ID}}}
	f.events[g.ID] = map[string]ScheduledEvent{}
}

// SetRolePermissions changes the permissions of a role, as a Discord admin would.
func (f *Fake) SetRolePermissions(guildID, roleID string, perms int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, r := range f.roles[guildID] {
		if r.ID == roleID {
			f.roles[guildID][i].Permissions = perms
		}
	}
}

// RemoveGuild removes a guild.
func (f *Fake) RemoveGuild(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.guilds, id)
}

// AddChannels adds channels to a guild.
func (f *Fake) AddChannels(guildID string, cs ...Channel) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.channels[guildID] = append(f.channels[guildID], cs...)
}

// AddMember adds a user to a guild with the given roles.
func (f *Fake) AddMember(guildID string, u User, roleIDs ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.users[u.ID] = u
	f.members[guildID][u.ID] = &Member{User: u, RoleIDs: roleIDs}
}

// AddCode registers an OAuth2 code for userID, valid with verifier.
func (f *Fake) AddCode(code, verifier string, u User) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.users[u.ID] = u
	f.codes[code] = [2]string{verifier, u.ID}
}

// MemberRoles returns the roles of a member (nil when not a member).
func (f *Fake) MemberRoles(guildID, userID string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if m := f.members[guildID][userID]; m != nil {
		return slices.Sorted(slices.Values(m.RoleIDs))
	}
	return nil
}

// Events returns the scheduled events of a guild by ID.
func (f *Fake) Events(guildID string) map[string]ScheduledEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[string]ScheduledEvent{}
	for k, v := range f.events[guildID] {
		out[k] = v
	}
	return out
}

func (f *Fake) call(name string) error {
	if f.Before != nil {
		f.Before(name)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls[name]++
	if f.Fail {
		return problem.Unavailable("Discord unavailable")
	}
	return nil
}

func (f *Fake) guild(id string) error {
	if _, ok := f.guilds[id]; !ok {
		return ErrNotFound
	}
	return nil
}

// BotUserID implements API.
func (f *Fake) BotUserID(context.Context) (string, error) {
	return f.BotID, f.call("BotUserID")
}

// Guilds implements API.
func (f *Fake) Guilds(context.Context) ([]Guild, error) {
	if err := f.call("Guilds"); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]Guild, 0, len(f.guilds))
	for _, g := range f.guilds {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return less(out[i].ID, out[j].ID) })
	return out, nil
}

// Guild implements API.
func (f *Fake) Guild(_ context.Context, id string) (Guild, error) {
	if err := f.call("Guild"); err != nil {
		return Guild{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.guilds[id], f.guild(id)
}

// Channels implements API.
func (f *Fake) Channels(_ context.Context, id string) ([]Channel, error) {
	if err := f.call("Channels"); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.channels[id]), f.guild(id)
}

// Roles implements API.
func (f *Fake) Roles(_ context.Context, id string) ([]Role, error) {
	if err := f.call("Roles"); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.roles[id]), f.guild(id)
}

// Member implements API.
func (f *Fake) Member(_ context.Context, guildID, userID string) (Member, error) {
	if err := f.call("Member"); err != nil {
		return Member{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	m := f.members[guildID][userID]
	if m == nil {
		return Member{}, ErrNotFound
	}
	out := *m
	out.RoleIDs = slices.Clone(m.RoleIDs)
	return out, nil
}

func (f *Fake) sorted(guildID string, keep func(Member) bool, limit int) []Member {
	var out []Member
	for _, m := range f.members[guildID] {
		if keep(*m) {
			out = append(out, *m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return less(out[i].User.ID, out[j].User.ID) })
	return out[:min(limit, len(out))]
}

// Members implements API.
func (f *Fake) Members(_ context.Context, guildID, after string, limit int) ([]Member, error) {
	if err := f.call("Members"); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sorted(guildID, func(m Member) bool { return after == "" || less(after, m.User.ID) }, limit), f.guild(guildID)
}

// SearchMembers implements API.
func (f *Fake) SearchMembers(_ context.Context, guildID, query string, limit int) ([]Member, error) {
	if err := f.call("SearchMembers"); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	q := strings.ToLower(query)
	return f.sorted(guildID, func(m Member) bool {
		return strings.HasPrefix(strings.ToLower(m.User.Username), q) || strings.HasPrefix(strings.ToLower(m.Nick), q)
	}, limit), f.guild(guildID)
}

func (f *Fake) editRoles(guildID, userID, reason string, edit func([]string) []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	m := f.members[guildID][userID]
	if m == nil {
		return ErrNotFound
	}
	m.RoleIDs = edit(m.RoleIDs)
	f.Reasons = append(f.Reasons, reason)
	return nil
}

// AddRole implements API.
func (f *Fake) AddRole(_ context.Context, guildID, userID, roleID, reason string) error {
	if err := f.call("AddRole"); err != nil {
		return err
	}
	return f.editRoles(guildID, userID, reason, func(r []string) []string {
		if slices.Contains(r, roleID) {
			return r
		}
		return append(r, roleID)
	})
}

// RemoveRole implements API.
func (f *Fake) RemoveRole(_ context.Context, guildID, userID, roleID, reason string) error {
	if err := f.call("RemoveRole"); err != nil {
		return err
	}
	if err := f.editRoles(guildID, userID, reason, func(r []string) []string {
		return slices.DeleteFunc(r, func(s string) bool { return s == roleID })
	}); !errors.Is(err, ErrNotFound) {
		return err
	}
	return nil
}

// RemoveRoleByHand removes a role as a Discord admin would.
func (f *Fake) RemoveRoleByHand(guildID, userID, roleID string) {
	_ = f.editRoles(guildID, userID, "", func(r []string) []string {
		return slices.DeleteFunc(r, func(s string) bool { return s == roleID })
	})
}

// LeaveGuild implements API.
func (f *Fake) LeaveGuild(_ context.Context, id string) error {
	if err := f.call("LeaveGuild"); err != nil {
		return err
	}
	f.RemoveGuild(id)
	return nil
}

// CreateEvent implements API.
func (f *Fake) CreateEvent(_ context.Context, guildID string, e ScheduledEvent, _ string) (string, error) {
	if err := f.call("CreateEvent"); err != nil {
		return "", err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.guild(guildID); err != nil {
		return "", err
	}
	f.seq++
	id := fmt.Sprint(9000 + f.seq)
	f.events[guildID][id] = e
	return id, nil
}

// UpdateEvent implements API.
func (f *Fake) UpdateEvent(_ context.Context, guildID, eventID string, e ScheduledEvent, withTimes bool, _ string) error {
	if err := f.call("UpdateEvent"); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	old, ok := f.events[guildID][eventID]
	if !ok {
		return ErrNotFound
	}
	if !withTimes {
		e.Start, e.End = old.Start, old.End
	}
	f.events[guildID][eventID] = e
	return nil
}

// DeleteEvent implements API.
func (f *Fake) DeleteEvent(_ context.Context, guildID, eventID, _ string) error {
	if err := f.call("DeleteEvent"); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.events[guildID], eventID)
	return nil
}

// DeleteEventByHand removes a scheduled event as a Discord admin would.
func (f *Fake) DeleteEventByHand(guildID, eventID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.events[guildID], eventID)
}

// User implements API.
func (f *Fake) User(_ context.Context, id string) (User, error) {
	if err := f.call("User"); err != nil {
		return User{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

// ExchangeCode implements API (codes are single use).
func (f *Fake) ExchangeCode(_ context.Context, code, verifier, _ string) (string, error) {
	if err := f.call("ExchangeCode"); err != nil {
		return "", err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.codes[code]
	delete(f.codes, code)
	if !ok || c[0] != verifier {
		return "", ErrInvalidGrant
	}
	return c[1], nil
}
