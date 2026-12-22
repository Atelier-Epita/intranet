package api

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/discord/internal/guilds"
	"github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

// Test users: admin holds everything (with a step-up), noStepUp is the same user without one,
// reader reads guild G, member holds nothing.
const (
	admin    = "admin!"
	noStepUp = "admin"
	reader   = "reader"
	member   = "member"
)

type harness struct {
	*testkit.API
	env *testenv.Env
	h   *Handler
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	for _, p := range []string{PermAuthorize, PermRead, PermUpdate} {
		env.Authz.Grant("admin", p, authzclient.Scope{All: true})
	}
	env.Authz.Grant(reader, PermRead, authzclient.Scope{IDs: []string{testenv.G}})
	h := &Handler{Enabled: true, ApplicationID: "42", API: env.Discord, Guilds: env.Guilds,
		Info: &guilds.InfoCache{API: env.Discord, Roles: env.Roles}, Roles: env.Roles, Events: env.Events, Links: env.Links,
		Authz: env.Authz, Log: testkit.Logger(),
		Background: func(ctx context.Context, fn func(context.Context) error) {
			if err := fn(ctx); err != nil {
				t.Errorf("background: %v", err)
			}
		}}
	return &harness{API: testkit.NewAPI(t, h.Register), env: env, h: h}
}
