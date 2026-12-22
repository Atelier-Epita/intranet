package discordapi

import (
	"context"
	"maps"
	"slices"
	"strconv"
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
	return maps.Clone(f.events[guildID])
}

// do counts a call and runs fn under the lock, unless Fail is set.
func (f *Fake) do(name string, fn func() error) error {
	if f.Before != nil {
		f.Before(name)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls[name]++
	if f.Fail {
		return problem.Unavailable("Discord unavailable")
	}
	return fn()
}

// inGuild is do for the calls failing with ErrNotFound in an unknown guild.
func (f *Fake) inGuild(name, guildID string, fn func()) error {
	return f.do(name, func() error {
		if _, ok := f.guilds[guildID]; !ok {
			return ErrNotFound
		}
		fn()
		return nil
	})
}

// BotUserID implements API.
func (f *Fake) BotUserID(context.Context) (string, error) {
	return f.BotID, f.do("BotUserID", func() error { return nil })
}

// Guilds implements API.
func (f *Fake) Guilds(context.Context) (out []Guild, err error) {
	err = f.do("Guilds", func() error {
		out = slices.SortedFunc(maps.Values(f.guilds), func(a, b Guild) int { return CompareIDs(a.ID, b.ID) })
		return nil
	})
	return out, err
}

// Guild implements API.
func (f *Fake) Guild(_ context.Context, id string) (out Guild, err error) {
	err = f.inGuild("Guild", id, func() { out = f.guilds[id] })
	return out, err
}

// Channels implements API.
func (f *Fake) Channels(_ context.Context, id string) (out []Channel, err error) {
	err = f.inGuild("Channels", id, func() { out = slices.Clone(f.channels[id]) })
	return out, err
}

// Roles implements API.
func (f *Fake) Roles(_ context.Context, id string) (out []Role, err error) {
	err = f.inGuild("Roles", id, func() { out = slices.Clone(f.roles[id]) })
	return out, err
}

// Member implements API.
func (f *Fake) Member(_ context.Context, guildID, userID string) (out Member, err error) {
	err = f.do("Member", func() error {
		m := f.members[guildID][userID]
		if m == nil {
			return ErrNotFound
		}
		out = *m
		out.RoleIDs = slices.Clone(m.RoleIDs)
		return nil
	})
	return out, err
}

// list returns up to limit members of a guild matching keep, by user ID.
func (f *Fake) list(name, guildID string, limit int, keep func(Member) bool) (out []Member, err error) {
	err = f.inGuild(name, guildID, func() {
		for _, m := range f.members[guildID] {
			if keep(*m) {
				out = append(out, *m)
			}
		}
		slices.SortFunc(out, func(a, b Member) int { return CompareIDs(a.User.ID, b.User.ID) })
		out = out[:min(limit, len(out))]
	})
	return out, err
}

// Members implements API.
func (f *Fake) Members(_ context.Context, guildID, after string, limit int) ([]Member, error) {
	return f.list("Members", guildID, limit, func(m Member) bool { return CompareIDs(after, m.User.ID) < 0 })
}

// SearchMembers implements API.
func (f *Fake) SearchMembers(_ context.Context, guildID, query string, limit int) ([]Member, error) {
	q := strings.ToLower(query)
	return f.list("SearchMembers", guildID, limit, func(m Member) bool {
		return strings.HasPrefix(strings.ToLower(m.User.Username), q) || strings.HasPrefix(strings.ToLower(m.Nick), q)
	})
}

// AddRole implements API.
func (f *Fake) AddRole(_ context.Context, guildID, userID, roleID, reason string) error {
	return f.do("AddRole", func() error {
		m := f.members[guildID][userID]
		if m == nil {
			return ErrNotFound
		}
		if !slices.Contains(m.RoleIDs, roleID) {
			m.RoleIDs = append(m.RoleIDs, roleID)
		}
		f.Reasons = append(f.Reasons, reason)
		return nil
	})
}

// RemoveRole implements API.
func (f *Fake) RemoveRole(_ context.Context, guildID, userID, roleID, reason string) error {
	return f.do("RemoveRole", func() error {
		f.removeRole(guildID, userID, roleID)
		f.Reasons = append(f.Reasons, reason)
		return nil
	})
}

func (f *Fake) removeRole(guildID, userID, roleID string) {
	if m := f.members[guildID][userID]; m != nil {
		m.RoleIDs = slices.DeleteFunc(m.RoleIDs, func(s string) bool { return s == roleID })
	}
}

// RemoveRoleByHand removes a role as a Discord admin would.
func (f *Fake) RemoveRoleByHand(guildID, userID, roleID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removeRole(guildID, userID, roleID)
}

// LeaveGuild implements API.
func (f *Fake) LeaveGuild(_ context.Context, id string) error {
	return f.do("LeaveGuild", func() error {
		delete(f.guilds, id)
		return nil
	})
}

// CreateEvent implements API.
func (f *Fake) CreateEvent(_ context.Context, guildID string, e ScheduledEvent, _ string) (id string, err error) {
	err = f.inGuild("CreateEvent", guildID, func() {
		f.seq++
		id = strconv.Itoa(9000 + f.seq)
		f.events[guildID][id] = e
	})
	return id, err
}

// UpdateEvent implements API.
func (f *Fake) UpdateEvent(_ context.Context, guildID, eventID string, e ScheduledEvent, withTimes bool, _ string) error {
	return f.do("UpdateEvent", func() error {
		old, ok := f.events[guildID][eventID]
		if !ok {
			return ErrNotFound
		}
		if !withTimes {
			e.Start, e.End = old.Start, old.End
		}
		f.events[guildID][eventID] = e
		return nil
	})
}

// DeleteEvent implements API.
func (f *Fake) DeleteEvent(_ context.Context, guildID, eventID, _ string) error {
	return f.do("DeleteEvent", func() error {
		delete(f.events[guildID], eventID)
		return nil
	})
}

// DeleteEventByHand removes a scheduled event as a Discord admin would.
func (f *Fake) DeleteEventByHand(guildID, eventID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.events[guildID], eventID)
}

// User implements API.
func (f *Fake) User(_ context.Context, id string) (u User, err error) {
	err = f.do("User", func() error {
		var ok bool
		if u, ok = f.users[id]; !ok {
			return ErrNotFound
		}
		return nil
	})
	return u, err
}

// ExchangeCode implements API (codes are single use).
func (f *Fake) ExchangeCode(_ context.Context, code, verifier, _ string) (userID string, err error) {
	err = f.do("ExchangeCode", func() error {
		c, ok := f.codes[code]
		delete(f.codes, code)
		if !ok || c[0] != verifier {
			return ErrInvalidGrant
		}
		userID = c[1]
		return nil
	})
	return userID, err
}
