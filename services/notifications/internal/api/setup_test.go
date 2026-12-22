package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/sources"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
)

const (
	alice = testenv.Alice
	bob   = testenv.Bob
)

// fakeAuthz allows the permissions granted per user.
type fakeAuthz struct {
	grants  map[string]map[string]bool
	targets []string
}

func (f *fakeAuthz) Check(ctx context.Context, perm string, target arn.ARN, _ ...arn.ARN) error {
	f.targets = append(f.targets, target.String())
	if f.grants[principal.FromContext(ctx).ID][perm] {
		return nil
	}
	return problem.Forbidden("permission denied")
}

func (f *fakeAuthz) grant(user, perm string) {
	if f.grants[user] == nil {
		f.grants[user] = map[string]bool{}
	}
	f.grants[user][perm] = true
}

type fakeTester struct{ fail bool }

func (f *fakeTester) Deliver(context.Context, model.Webhook, string, model.Message) error {
	if f.fail {
		return delivery.Permanent("http_404")
	}
	return nil
}

type fakeAlerts struct {
	batches []sources.AlertBatch
	kind    principal.Kind
}

func (f *fakeAlerts) Handle(ctx context.Context, b sources.AlertBatch) (int, error) {
	f.batches = append(f.batches, b)
	f.kind = principal.FromContext(ctx).Kind
	return len(b.Alerts), nil
}

type harness struct {
	t      *testing.T
	env    *testenv.Env
	authz  *fakeAuthz
	tester *fakeTester
	alerts *fakeAlerts
	srv    http.Handler
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	x := &harness{t: t, env: env, authz: &fakeAuthz{grants: map[string]map[string]bool{}}, tester: &fakeTester{}, alerts: &fakeAlerts{}}
	s := httpx.New(config.Common{Service: "notifications", Env: config.EnvTest}, testenv.Logger())
	s.Engine.Use(func(c *gin.Context) {
		p := principal.Anonymous("", "")
		switch u := c.GetHeader("X-Test-User"); u {
		case "":
		case "service":
			p = principal.Principal{ID: "svc", Kind: principal.KindService}
		default:
			p = principal.Principal{ID: u, Kind: principal.KindUser}
			if owner, ok := strings.CutPrefix(u, "ukey:"); ok {
				p = principal.Principal{ID: u, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerUser, OwnerID: owner}
			}
		}
		c.Request = c.Request.WithContext(principal.WithContext(c.Request.Context(), p))
	})
	(&Handler{Store: env.Store, Inbox: env.Inbox, Prefs: env.Prefs, Webhooks: env.Webhooks, Broadcasts: env.Broadcasts,
		Authz: x.authz, Tester: x.tester, Alerts: x.alerts, AlertToken: "secret", Now: env.Clock.Now}).Register(s.Engine)
	x.srv = s.Engine
	return x
}

// call performs a request as user ("" for anonymous).
func (x *harness) call(method, path, user string, body any, headers ...string) *httptest.ResponseRecorder {
	x.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	if user != "" {
		req.Header.Set("X-Test-User", user)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	x.srv.ServeHTTP(w, req)
	return w
}

// expect fails unless the response has the given status, and decodes the body into out.
func (x *harness) expect(w *httptest.ResponseRecorder, status int, out any) {
	x.t.Helper()
	if w.Code != status {
		x.t.Fatalf("status %d, want %d: %s", w.Code, status, w.Body)
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			x.t.Fatal(err)
		}
	}
}

type listPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}
