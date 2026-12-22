package api

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/sources"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
)

const (
	alice = testenv.Alice
	bob   = testenv.Bob
)

type fakeTester struct{ fail bool }

func (f *fakeTester) Deliver(context.Context, model.Webhook, string, model.Message) error {
	if f.fail {
		return delivery.Permanent("http_404")
	}
	return nil
}

type fakeAlerts struct{ kind principal.Kind }

func (f *fakeAlerts) Handle(ctx context.Context, b sources.AlertBatch) (int, error) {
	f.kind = principal.FromContext(ctx).Kind
	return len(b.Alerts), nil
}

type harness struct {
	*testkit.API
	env    *testenv.Env
	authz  *testkit.Authz
	tester *fakeTester
	alerts *fakeAlerts
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	x := &harness{env: env, authz: testkit.NewAuthz(), tester: &fakeTester{}, alerts: &fakeAlerts{}}
	x.API = testkit.NewAPI(t, (&Handler{Store: env.Store, Inbox: env.Inbox, Prefs: env.Prefs, Webhooks: env.Webhooks, Broadcasts: env.Broadcasts,
		Authz: x.authz, Tester: x.tester, Alerts: x.alerts, AlertToken: "secret", Clock: env.Clock.Now}).Register)
	x.User = func(user string) principal.Principal {
		if user == "service" {
			return principal.Principal{ID: "svc", Kind: principal.KindService}
		}
		return testkit.User(user)
	}
	return x
}

type listPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}
