package rolesync_test

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
	. "github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

func roles(e *Env) []string { return e.Discord.MemberRoles(G, Discord1) }

func managedCount(t *testing.T, e *Env) int64 {
	n, err := e.Store.ManagedRoles.CountDocuments(context.Background(), store.Eq("guild_id", G))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestGuildRoles(t *testing.T) {
	e := New(t)
	e.AddGuild(t, G)
	rs, top, err := e.Roles.GuildRoles(context.Background(), G)
	if err != nil || top != 10 || rs[0].ID != RoleHigh {
		t.Fatalf("roles %+v top %d %v", rs, top, err)
	}
	ok, priv := map[string]bool{}, map[string]bool{}
	for _, r := range rs {
		ok[r.ID], priv[r.ID] = r.Assignable, r.Privileged
	}
	if !ok[RoleA] || !ok[RoleB] || ok[RoleHigh] || ok[RoleManaged] || ok[G] || ok[BotRole] || ok[RoleMod] || !priv[RoleMod] || priv[RoleA] {
		t.Fatalf("assignability %v", ok)
	}
}

func TestMappings(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := As(User1)
	m, err := e.Roles.PutMapping(ctx, G, IntranetA, []string{RoleB, RoleA, RoleA})
	if err != nil || !slices.Equal(m.DiscordRoleIDs, []string{RoleA, RoleB}) {
		t.Fatalf("put %+v %v", m, err)
	}
	for _, bad := range [][]string{{RoleHigh}, {RoleManaged}, {G}, {RoleMod}, {RoleA, RoleMod}, {"999"}} {
		if _, err := e.Roles.PutMapping(ctx, G, IntranetA, bad); problem.From(err).Status != http.StatusUnprocessableEntity {
			t.Errorf("%v must be refused: %v", bad, err)
		}
	}
	if _, err := e.Roles.PutMapping(ctx, G, IntranetA, make([]string, 26)); problem.From(err).Status != http.StatusUnprocessableEntity {
		t.Fatal("too many roles")
	}
	if _, err := e.Roles.PutMapping(ctx, G, IntranetB, []string{RoleB}); err != nil {
		t.Fatal(err)
	}
	page, err := e.Roles.Mappings(ctx, G, pagination.Params{Limit: 1})
	if err != nil || len(page.Items) != 1 || page.NextCursor == "" {
		t.Fatalf("page %+v %v", page, err)
	}
	if err := e.Roles.DeleteMapping(ctx, G, IntranetB); err != nil {
		t.Fatal(err)
	}
	if err := e.Roles.DeleteMapping(ctx, G, IntranetB); problem.From(err).Status != http.StatusNotFound {
		t.Fatalf("second delete: %v", err)
	}
}

func TestReconcileOnlyManagesItsRoles(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	// The member already holds RoleB (given by an admin) and an unrelated RoleHigh.
	e.Discord.AddMember(G, discordapi.User{ID: Discord1, Username: "alice"}, RoleB, RoleHigh)
	e.Link(t, User1, Discord1)
	e.Authz.SetRoles(User1, IntranetA)
	if _, err := e.Roles.PutMapping(ctx, G, IntranetA, []string{RoleA, RoleB}); err != nil {
		t.Fatal(err)
	}
	if err := e.Roles.ReconcileUser(ctx, User1); err != nil {
		t.Fatal(err)
	}
	if got := roles(e); !slices.Equal(got, []string{RoleA, RoleB, RoleHigh}) || managedCount(t, e) != 1 {
		t.Fatalf("after add: %v (%d managed)", got, managedCount(t, e))
	}
	// A managed role removed by hand is re-applied.
	e.Discord.RemoveRoleByHand(G, Discord1, RoleA)
	if err := e.Roles.ReconcileAll(ctx); err != nil || !slices.Contains(roles(e), RoleA) {
		t.Fatalf("re-apply: %v %v", roles(e), err)
	}
	// Losing the intranet role removes only the managed role.
	e.Authz.SetRoles(User1)
	if err := e.Roles.ReconcileMember(ctx, G, Discord1); err != nil {
		t.Fatal(err)
	}
	if got := roles(e); !slices.Equal(got, []string{RoleB, RoleHigh}) || managedCount(t, e) != 0 {
		t.Fatalf("after removal: %v", got)
	}
	if e.Discord.Reasons[0] != "Intranet role synchronisation" {
		t.Fatalf("reason %v", e.Discord.Reasons)
	}
}

func TestDefaultRoleAndGuildReconcile(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	e.Discord.AddMember(G, discordapi.User{ID: Discord1, Username: "alice"})
	e.Link(t, User1, Discord1)
	if _, err := e.Roles.PutMapping(ctx, G, "DEF", []string{RoleA}); err != nil {
		t.Fatal(err)
	}
	if err := e.Roles.ReconcileGuild(ctx, G); err != nil || !slices.Equal(roles(e), []string{RoleA}) {
		t.Fatalf("default role: %v %v", roles(e), err)
	}
	// Unknown member, unlinked user, pending guild: nothing to do.
	if err := firstErr(e.Roles.ReconcileMember(ctx, G, "777"), e.Roles.ReconcileUser(ctx, "nobody"),
		e.Roles.ReconcileGuild(ctx, "999")); err != nil {
		t.Fatal(err)
	}
	// The member leaves: records are dropped, rejoining re-applies.
	if err := e.Roles.RemoveUser(ctx, User1, Discord1); err != nil || len(roles(e)) != 0 || managedCount(t, e) != 0 {
		t.Fatalf("remove user: %v %v", roles(e), err)
	}
}

func firstErr(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func TestMemberLeftAndStaleLinks(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	e.Link(t, User1, Discord1)
	_, _ = e.Store.ManagedRoles.InsertOne(context.Background(), model.Managed{ID: model.ManagedID(G, Discord1, RoleA),
		GuildID: G, DiscordUserID: Discord1, DiscordRoleID: RoleA})
	// Discord1 is not a member: its records are forgotten.
	if err := e.Roles.ReconcileUser(ctx, User1); err != nil || managedCount(t, e) != 0 {
		t.Fatalf("left member: %v", err)
	}
	// Records of an unlinked Discord user are removed by the full reconcile.
	e.Discord.AddMember(G, discordapi.User{ID: "600"}, RoleA)
	_, _ = e.Store.ManagedRoles.InsertOne(context.Background(), model.Managed{ID: model.ManagedID(G, "600", RoleA),
		GuildID: G, DiscordUserID: "600", DiscordRoleID: RoleA})
	if err := e.Roles.ReconcileAll(ctx); err != nil || len(e.Discord.MemberRoles(G, "600")) != 0 {
		t.Fatalf("stale: %v %v", e.Discord.MemberRoles(G, "600"), err)
	}
}

func TestRemoveGuildAndFailures(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	e.Discord.AddMember(G, discordapi.User{ID: Discord1})
	e.Link(t, User1, Discord1)
	e.Authz.SetRoles(User1, IntranetA)
	if _, err := e.Roles.PutMapping(ctx, G, IntranetA, []string{RoleA}); err != nil {
		t.Fatal(err)
	}
	e.Authz.Fail = true
	if err := e.Roles.ReconcileUser(ctx, User1); err == nil {
		t.Fatal("authz failure must surface")
	}
	e.Authz.Fail = false
	e.Discord.Fail = true
	if err := e.Roles.ReconcileAll(ctx); err == nil {
		t.Fatal("discord failure must surface")
	}
	if _, err := e.Roles.PutMapping(ctx, G, IntranetA, []string{RoleA}); err == nil {
		t.Fatal("put needs Discord")
	}
	e.Discord.Fail = false
	if err := e.Roles.ReconcileUser(ctx, User1); err != nil || len(roles(e)) != 1 {
		t.Fatal(err)
	}
	if err := e.Roles.RemoveGuild(ctx, G); err != nil || len(roles(e)) != 0 || managedCount(t, e) != 0 {
		t.Fatalf("remove guild: %v", err)
	}
	if n, _ := e.Store.RoleMappings.CountDocuments(context.Background(), store.Eq("guild_id", G)); n != 0 {
		t.Fatal("mappings must be deleted")
	}
	if err := e.Roles.ForgetGuild(ctx, G); err != nil {
		t.Fatal(err)
	}
}

func TestRoleTurnedPrivilegedIsWithdrawn(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	e.Discord.AddMember(G, discordapi.User{ID: Discord1})
	e.Link(t, User1, Discord1)
	e.Authz.SetRoles(User1, IntranetA)
	if _, err := e.Roles.PutMapping(ctx, G, IntranetA, []string{RoleA, RoleB}); err != nil {
		t.Fatal(err)
	}
	if err := e.Roles.ReconcileAll(ctx); err != nil || !slices.Equal(roles(e), []string{RoleA, RoleB}) {
		t.Fatalf("mapped: %v %v", roles(e), err)
	}
	// A Discord admin grants Administrator to RoleA after it was mapped: the bot stops
	// assigning it and withdraws the grants it made.
	e.Discord.SetRolePermissions(G, RoleA, discordapi.PrivilegedPermissions)
	if err := e.Roles.ReconcileAll(ctx); err != nil || !slices.Equal(roles(e), []string{RoleB}) || managedCount(t, e) != 1 {
		t.Fatalf("withdrawn: %v (%d managed) %v", roles(e), managedCount(t, e), err)
	}
}
