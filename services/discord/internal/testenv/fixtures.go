package testenv

import (
	"context"
	"testing"

	"github.com/disgoorg/disgo/discord"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
)

// Fixture IDs: guild G with the bot role at position 10, assignable roles RoleA and RoleB,
// RoleHigh above the bot, RoleManaged managed by an integration and RoleMod (below the bot)
// carrying moderation permissions.
const (
	G           = "100"
	BotRole     = "110"
	RoleA       = "120"
	RoleB       = "121"
	RoleHigh    = "130"
	RoleManaged = "140"
	RoleMod     = "150"
	User1       = "0b6f6c6e-1111-4c5e-9a3e-000000000001"
	Discord1    = "500"
	IntranetA   = "01KAAAAAAAAAAAAAAAAAAAAAAA"
	IntranetB   = "01KBBBBBBBBBBBBBBBBBBBBBBB"
)

// AddGuild adds guild id to the fake Discord with the fixture roles and records it pending.
func (e *Env) AddGuild(t testing.TB, id string) {
	t.Helper()
	e.Discord.AddGuild(discordapi.Guild{ID: id, Name: "Guild " + id, IconURL: "https://cdn/icon.png"},
		discordapi.Role{ID: BotRole, Name: "Bot", Position: 10, Managed: true},
		discordapi.Role{ID: RoleA, Name: "A", Position: 5}, discordapi.Role{ID: RoleB, Name: "B", Position: 6},
		discordapi.Role{ID: RoleHigh, Name: "High", Position: 20}, discordapi.Role{ID: RoleManaged, Name: "Booster", Position: 3, Managed: true},
		discordapi.Role{ID: RoleMod, Name: "Mod", Position: 4, Permissions: int64(discord.PermissionKickMembers)})
	if err := e.Guilds.Joined(Service(), id); err != nil {
		t.Fatal(err)
	}
}

// Authorized adds and authorizes guild id.
func (e *Env) Authorized(t testing.TB, id string) model.Guild {
	t.Helper()
	e.AddGuild(t, id)
	g, err := e.Guilds.Authorize(testkit.As(User1), id)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// Link stores a link without going through OAuth2.
func (e *Env) Link(t testing.TB, userID, discordID string) {
	t.Helper()
	_, err := e.Store.Links.InsertOne(context.Background(), model.Link{UserID: userID, DiscordUserID: discordID, LinkedAt: e.Clock.Now()})
	if err != nil {
		t.Fatal(err)
	}
}
