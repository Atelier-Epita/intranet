package rolesync_test

import (
	"context"
	"slices"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
	. "github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

// mapped sets up an authorized guild where User1 (linked to Discord1) should get RoleA.
func mapped(t *testing.T) *Env {
	e := New(t)
	e.Authorized(t, G)
	e.Discord.AddMember(G, discordapi.User{ID: Discord1})
	e.Link(t, User1, Discord1)
	if _, err := e.Roles.PutMapping(Service(), G, "DEF", []string{RoleA}); err != nil {
		t.Fatal(err)
	}
	return e
}

func setStatus(t *testing.T, e *Env, id, status string) {
	_, err := e.Store.Guilds.UpdateOne(context.Background(), mongox.ByID(id),
		bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: status}}}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAddSkippedOnceRevoking(t *testing.T) {
	e := mapped(t)
	// The revocation starts after the targets were read, before the grant is recorded.
	e.Discord.Before = func(name string) {
		if name == "Member" {
			setStatus(t, e, G, model.StatusRevoking)
		}
	}
	if err := e.Roles.ReconcileUser(Service(), User1); err != nil {
		t.Fatal(err)
	}
	if len(roles(e)) != 0 || managedCount(t, e) != 0 || e.Discord.Calls["AddRole"] != 0 {
		t.Fatalf("nothing must be added: %v", roles(e))
	}
}

func TestAddUndoneWhenRevokedInFlight(t *testing.T) {
	e := mapped(t)
	// The revocation marks the guild and RemoveGuild reads (and drops) the records while the
	// Discord call is in flight: the grant lands afterwards and must be undone.
	e.Discord.Before = func(name string) {
		if name == "AddRole" {
			setStatus(t, e, G, model.StatusRevoking)
			// What RemoveGuild does on another replica (in this process it waits for the
			// member lock held by the reconcile).
			if _, err := e.Store.ManagedRoles.DeleteMany(context.Background(), store.Eq("guild_id", G)); err != nil {
				t.Error(err)
			}
		}
	}
	if err := e.Roles.ReconcileUser(Service(), User1); err != nil {
		t.Fatal(err)
	}
	if len(roles(e)) != 0 || managedCount(t, e) != 0 {
		t.Fatalf("grant must be undone: %v (%d managed)", roles(e), managedCount(t, e))
	}
}

func TestSweepUnauthorizedGuilds(t *testing.T) {
	e := mapped(t)
	ctx := Service()
	if err := e.Roles.ReconcileUser(ctx, User1); err != nil || len(roles(e)) != 1 {
		t.Fatal(err)
	}
	// A revocation left the grant behind (undo failed midway): the full reconcile removes it.
	setStatus(t, e, G, model.StatusPending)
	if err := e.Roles.ReconcileAll(ctx); err != nil || len(roles(e)) != 0 || managedCount(t, e) != 0 {
		t.Fatalf("sweep: %v %v", roles(e), err)
	}
	// Records of a guild the bot is no longer in are dropped without calling Discord.
	_, _ = e.Store.ManagedRoles.InsertOne(context.Background(), model.Managed{ID: model.ManagedID("999", Discord1, RoleA),
		GuildID: "999", DiscordUserID: Discord1, DiscordRoleID: RoleA})
	removes := e.Discord.Calls["RemoveRole"]
	if err := e.Roles.ReconcileAll(ctx); err != nil || e.Discord.Calls["RemoveRole"] != removes {
		t.Fatalf("gone guild: %v", err)
	}
	if n, _ := e.Store.ManagedRoles.CountDocuments(context.Background(), bson.D{}); n != 0 {
		t.Fatalf("%d records left", n)
	}
	// Authorized guilds are untouched by the sweep.
	setStatus(t, e, G, model.StatusAuthorized)
	if err := e.Roles.ReconcileAll(ctx); err != nil || !slices.Equal(roles(e), []string{RoleA}) {
		t.Fatalf("authorized: %v %v", roles(e), err)
	}
}
