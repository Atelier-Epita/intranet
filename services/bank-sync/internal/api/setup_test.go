package api

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

const (
	treasurer = testenv.Treasurer
	reader    = testenv.Reader
	stranger  = testenv.Stranger
)

var (
	all   = authzclient.Scope{All: true}
	paris = authzclient.Scope{Sites: []string{"paris"}}
)

// fakeAuthz answers every check with err when it is set (e.g. a step-up requirement).
type fakeAuthz struct {
	*testkit.Authz
	err error
}

func (a *fakeAuthz) Check(ctx context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	if a.err != nil {
		return a.err
	}
	return a.Authz.Check(ctx, perm, target, parents...)
}

type harness struct {
	*testkit.API
	env   *testenv.Env
	authz *fakeAuthz
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	env, authz := testenv.New(t), &fakeAuthz{Authz: testkit.NewAuthz()}
	h := &Handler{Bank: env.Bank, Authz: authz}
	return &harness{API: testkit.NewAPI(t, h.Register), env: env, authz: authz}
}

type listPage[T any] = pagination.Page[T]
