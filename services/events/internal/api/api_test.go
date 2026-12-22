package api

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
)

var paris, _ = time.LoadLocation("Europe/Paris")

func at(d, h int) time.Time { return time.Date(2026, 10, d, h, 0, 0, 0, paris) }

// fakeSync is a Resyncer returning n and err.
type fakeSync struct {
	n   int
	err error
}

func (f *fakeSync) SyncAll(context.Context) (int, error) { return f.n, f.err }

// failSigner never signs.
type failSigner struct{}

func (failSigner) Sign(principal.Principal) (string, error) { return "", errors.New("no key") }

// fakeAuthz adds the authz roles of the callers.
type fakeAuthz struct {
	*testkit.Authz
	roles map[string]authzclient.Roles
	// roleCalls counts the Roles calls.
	roleCalls int
}

func (a *fakeAuthz) Roles(ctx context.Context) (authzclient.Roles, error) {
	a.roleCalls++
	if a.Fail {
		return authzclient.Roles{}, problem.Unavailable("authorization service unavailable")
	}
	return a.roles[principal.FromContext(ctx).ID], nil
}

type harness struct {
	*testkit.API
	env   *testenv.Env
	authz *fakeAuthz
	sync  *fakeSync
	h     *Handler
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	signer, err := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	x := &harness{env: testenv.New(t), sync: &fakeSync{n: 3},
		authz: &fakeAuthz{Authz: testkit.NewAuthz(PermManageAll), roles: map[string]authzclient.Roles{}}}
	x.h = &Handler{Events: x.env.Events, Tokens: x.env.Tokens, Sync: x.sync, Authz: x.authz, Signer: signer,
		Feed: Feed{Name: "Atelier", Host: "api.test", TZ: paris}, Clock: x.env.Clock.Now}
	x.API = testkit.NewAPI(t, x.h.Register)
	return x
}

// create creates an event through the API as user.
func (x *harness) create(user string, d event.Details) event.Event {
	var e event.Event
	x.Expect(x.Call(http.MethodPost, "/v1/events", user, d), http.StatusCreated, &e)
	return e
}

func q(from, to time.Time) string {
	return "from=" + url.QueryEscape(from.Format(time.RFC3339)) + "&to=" + url.QueryEscape(to.Format(time.RFC3339))
}
