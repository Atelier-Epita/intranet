package api

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

var all = authzclient.Scope{All: true}

type harness struct {
	*testkit.API
	t     *testing.T
	env   *testenv.Env
	authz *testkit.Authz
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	x := &harness{t: t, env: env, authz: testkit.NewAuthz()}
	x.authz.Typed = true
	x.API = testkit.NewAPI(t, (&Handler{Devices: env.Devices, Jobs: env.Jobs, Prints: env.Prints, Labels: env.Inventory,
		ProjectLabels: sourceLabels("projects"), LocationLabels: sourceLabels("location"), Authz: x.authz}).Register)
	x.User = func(user string) principal.Principal {
		if key, dev, ok := strings.Cut(user, "@"); ok {
			return principal.Principal{ID: key, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerDevice, OwnerID: dev}
		}
		return testkit.User(user)
	}
	return x
}

// agent performs a request with the API key of device d.
func (x *harness) agent(method, path string, d model.Device, body any) *httptest.ResponseRecorder {
	x.t.Helper()
	return x.Call(method, path, x.env.Reload(x.t, d.ID).KeyID+"@"+d.ID, body)
}

type listPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}

// sourceLabels renders the labels of one job source.
type sourceLabels string

func (s sourceLabels) LabelSVG(_ context.Context, id, template string) ([]byte, error) {
	return []byte(`<svg data-source="` + string(s) + `" data-template="` + template + `">` + id + `</svg>`), nil
}
