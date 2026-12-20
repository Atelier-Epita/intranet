package discordapi

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/disgoorg/disgo/discord"
)

// TestFakeGuilds checks the guild listing order, role edits made by hand and guild removal.
func TestFakeGuilds(t *testing.T) {
	f, ctx := NewFake(), context.Background()
	for _, id := range []string{"1000", "200", "30"} {
		f.AddGuild(Guild{ID: id}, Role{ID: id + "1"})
	}
	gs, err := f.Guilds(ctx)
	if err != nil || len(gs) != 3 || gs[0].ID != "30" || gs[1].ID != "200" || gs[2].ID != "1000" {
		t.Fatalf("guilds must be in snowflake order: %v %v", gs, err)
	}
	if rs, err := f.Roles(ctx, "30"); err != nil || len(rs) != 2 || rs[0].Name != "@everyone" || rs[0].ID != "30" {
		t.Fatalf("roles %v %v", rs, err)
	}
	f.SetRolePermissions("30", "301", 8)
	if rs, _ := f.Roles(ctx, "30"); rs[1].Permissions != 8 || rs[0].Permissions != 0 {
		t.Fatalf("permissions %v", rs)
	}
	f.RemoveGuild("200")
	if _, err := f.Roles(ctx, "200"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err := f.LeaveGuild(ctx, "1000"); err != nil {
		t.Fatal(err)
	}
	if gs, _ := f.Guilds(ctx); len(gs) != 1 || f.Calls["LeaveGuild"] != 1 {
		t.Fatalf("after leave %v", gs)
	}
}

// TestFakeMembers checks member reads are copies and role edits record their reason.
func TestFakeMembers(t *testing.T) {
	f, ctx := NewFake(), context.Background()
	f.AddGuild(Guild{ID: "100"}, Role{ID: "110"})
	f.AddMember("100", User{ID: "500", Username: "alice"}, "120", "121")
	m, err := f.Member(ctx, "100", "500")
	if err != nil || m.User.Username != "alice" || len(m.RoleIDs) != 2 {
		t.Fatalf("member %+v %v", m, err)
	}
	m.RoleIDs[0] = "x"
	if !slices.Equal(f.MemberRoles("100", "500"), []string{"120", "121"}) {
		t.Fatal("Member must return a copy")
	}
	if _, err := f.Member(ctx, "100", "999"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if bot := f.MemberRoles("100", f.BotID); !slices.Equal(bot, []string{"110"}) {
		t.Fatalf("bot roles %v", bot)
	}
	if err := f.RemoveRole(ctx, "100", "500", "120", "sync"); err != nil || !slices.Equal(f.MemberRoles("100", "500"), []string{"121"}) {
		t.Fatal("remove", err)
	}
	f.RemoveRoleByHand("100", "500", "121")
	if len(f.MemberRoles("100", "500")) != 0 || !slices.Equal(f.Reasons, []string{"sync", ""}) {
		t.Fatalf("by hand %v", f.Reasons)
	}
	if u, err := f.User(ctx, "500"); err != nil || u.Username != "alice" {
		t.Fatal(u, err)
	}
}

// TestFakeEvents checks the scheduled event lifecycle.
func TestFakeEvents(t *testing.T) {
	f, ctx := NewFake(), context.Background()
	f.AddGuild(Guild{ID: "100"}, Role{ID: "110"})
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	id, err := f.CreateEvent(ctx, "100", ScheduledEvent{Name: "A", Start: at, End: at.Add(time.Hour)}, "")
	if err != nil || f.Events("100")[id].Name != "A" {
		t.Fatal(id, err)
	}
	id2, _ := f.CreateEvent(ctx, "100", ScheduledEvent{Name: "B"}, "")
	if id2 == id {
		t.Fatal("event IDs must be unique")
	}
	later := at.Add(24 * time.Hour)
	if err := f.UpdateEvent(ctx, "100", id, ScheduledEvent{Name: "A2", Start: later, End: later}, false, ""); err != nil {
		t.Fatal(err)
	}
	if e := f.Events("100")[id]; e.Name != "A2" || !e.Start.Equal(at) {
		t.Fatalf("times must be kept without withTimes: %+v", e)
	}
	if err := f.UpdateEvent(ctx, "100", id, ScheduledEvent{Name: "A3", Start: later, End: later}, true, ""); err != nil {
		t.Fatal(err)
	}
	if e := f.Events("100")[id]; !e.Start.Equal(later) {
		t.Fatalf("times must change with withTimes: %+v", e)
	}
	evs := f.Events("100")
	delete(evs, id)
	if len(f.Events("100")) != 2 {
		t.Fatal("Events must return a copy")
	}
	if err := f.DeleteEvent(ctx, "100", id, ""); err != nil {
		t.Fatal(err)
	}
	f.DeleteEventByHand("100", id2)
	if len(f.Events("100")) != 0 {
		t.Fatal("events must be deleted")
	}
}

// TestFakeExchangeCode checks codes are bound to their verifier and single use.
func TestFakeExchangeCode(t *testing.T) {
	f, ctx := NewFake(), context.Background()
	f.AddCode("c1", "v1", User{ID: "500", Username: "alice"})
	f.AddCode("c2", "v2", User{ID: "600"})
	if id, err := f.ExchangeCode(ctx, "c1", "v1", ""); err != nil || id != "500" {
		t.Fatal(id, err)
	}
	if _, err := f.ExchangeCode(ctx, "c1", "v1", ""); !errors.Is(err, ErrInvalidGrant) {
		t.Fatal("codes are single use", err)
	}
	if _, err := f.ExchangeCode(ctx, "c2", "bad", ""); !errors.Is(err, ErrInvalidGrant) {
		t.Fatal("verifier mismatch", err)
	}
	if _, err := f.ExchangeCode(ctx, "c2", "v2", ""); !errors.Is(err, ErrInvalidGrant) {
		t.Fatal("a failed exchange burns the code", err)
	}
	if u, err := f.User(ctx, "500"); err != nil || u.Username != "alice" {
		t.Fatal(u, err)
	}
}

// TestFakeBefore checks the hook runs before every call with the method name.
func TestFakeBefore(t *testing.T) {
	f, ctx := NewFake(), context.Background()
	var names []string
	f.Before = func(name string) { names = append(names, name) }
	_, _ = f.BotUserID(ctx)
	_, _ = f.Guilds(ctx)
	if !slices.Equal(names, []string{"BotUserID", "Guilds"}) || f.Calls["Guilds"] != 1 {
		t.Fatalf("hook %v calls %v", names, f.Calls)
	}
}

func TestChannelType(t *testing.T) {
	cases := map[discord.ChannelType]string{
		discord.ChannelTypeGuildText:       ChannelText,
		discord.ChannelTypeGuildVoice:      ChannelVoice,
		discord.ChannelTypeGuildCategory:   ChannelCategory,
		discord.ChannelTypeGuildNews:       ChannelAnnouncement,
		discord.ChannelTypeGuildStageVoice: ChannelStage,
		discord.ChannelTypeGuildForum:      ChannelForum,
		discord.ChannelTypeDM:              ChannelOther,
		discord.ChannelTypeGuildMedia:      ChannelOther,
	}
	for in, want := range cases {
		if got := channelType(in); got != want {
			t.Errorf("%d: %s, want %s", in, got, want)
		}
	}
}
