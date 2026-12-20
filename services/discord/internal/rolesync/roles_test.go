package rolesync_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
	. "github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

func TestTopRole(t *testing.T) {
	e := New(t)
	e.AddGuild(t, G)
	ctx := context.Background()
	if top, err := e.Roles.TopRole(ctx, G); err != nil || top != 10 {
		t.Fatalf("top %d %v", top, err)
	}
	if _, err := e.Roles.TopRole(ctx, "999"); err == nil {
		t.Fatal("unknown guild")
	}
	e.Discord.Fail = true
	if _, err := e.Roles.TopRole(ctx, G); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatal(err)
	}
}

// TestGuildRolesTies checks roles sharing a position are ordered by snowflake, numerically.
func TestGuildRolesTies(t *testing.T) {
	e := New(t)
	e.Discord.AddGuild(discordapi.Guild{ID: G}, discordapi.Role{ID: BotRole, Position: 10},
		discordapi.Role{ID: "1000", Position: 5}, discordapi.Role{ID: "999", Position: 5}, discordapi.Role{ID: "998", Position: 5})
	rs, _, err := e.Roles.GuildRoles(context.Background(), G)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rs {
		if r.Position == 5 {
			got = append(got, r.ID)
		}
	}
	if len(got) != 3 || got[0] != "998" || got[1] != "999" || got[2] != "1000" {
		t.Fatalf("order %v", got)
	}
}

// TestRemoveGuildKeepsRecordsOnFailure checks a failed revocation keeps what it could not undo.
func TestRemoveGuildKeepsRecordsOnFailure(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	e.Discord.AddMember(G, discordapi.User{ID: Discord1})
	e.Link(t, User1, Discord1)
	e.Authz.SetRoles(User1, IntranetA)
	if _, err := e.Roles.PutMapping(ctx, G, IntranetA, []string{RoleA}); err != nil {
		t.Fatal(err)
	}
	if err := e.Roles.ReconcileAll(ctx); err != nil || managedCount(t, e) != 1 {
		t.Fatal(err)
	}
	e.Discord.Fail = true
	if err := e.Roles.RemoveGuild(ctx, G); err == nil {
		t.Fatal("discord failure must surface")
	}
	if managedCount(t, e) != 1 || len(roles(e)) != 1 {
		t.Fatal("the managed role must be kept for a retry")
	}
	if n, _ := e.Store.RoleMappings.CountDocuments(context.Background(), store.Eq("guild_id", G)); n != 1 {
		t.Fatal("mappings must be kept for a retry")
	}
	e.Discord.Fail = false
	if err := e.Roles.RemoveGuild(ctx, G); err != nil || managedCount(t, e) != 0 || len(roles(e)) != 0 {
		t.Fatalf("retry: %v", err)
	}
}

func TestMappingsPages(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	for _, r := range []string{IntranetA, IntranetB} {
		if _, err := e.Roles.PutMapping(ctx, G, r, []string{RoleA}); err != nil {
			t.Fatal(err)
		}
	}
	first, err := e.Roles.Mappings(ctx, G, pagination.Params{Limit: 1})
	if err != nil || len(first.Items) != 1 || first.Items[0].IntranetRoleID != IntranetA {
		t.Fatalf("first %+v %v", first, err)
	}
	after, err := pagination.Decode(first.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	second, err := e.Roles.Mappings(ctx, G, pagination.Params{Limit: 1, After: after})
	if err != nil || len(second.Items) != 1 || second.Items[0].IntranetRoleID != IntranetB || second.NextCursor != "" {
		t.Fatalf("second %+v %v", second, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := e.Roles.Mappings(cancelled, G, pagination.Params{Limit: 1}); err == nil {
		t.Fatal("store failure must surface")
	}
}
