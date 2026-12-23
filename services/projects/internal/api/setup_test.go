package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

type harness struct {
	*testkit.API
	env   *testenv.Env
	authz *testkit.Authz
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	env, authz := testenv.New(t), testkit.NewAuthz(PermReadAll)
	authz.Typed = true
	h := &Handler{Projects: env.Projects, Work: env.Work, Presets: env.Presets, Production: env.Production, Authz: authz}
	return &harness{API: testkit.NewAPI(t, h.Register), env: env, authz: authz}
}

// create creates a project through the API as user (granted projects.project.create).
func (x *harness) create(user, name string) project.Project {
	var p project.Project
	x.Expect(x.Call(http.MethodPost, "/v1/projects", user, map[string]any{"name": name, "site_id": "paris"}), http.StatusCreated, &p)
	return p
}
