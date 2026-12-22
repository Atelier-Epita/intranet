package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

// TestAPIKeyIsNotItsOwner: a user key needs scopes, even on the sheets of its owner.
func TestAPIKeyIsNotItsOwner(t *testing.T) {
	x := newHarness(t)
	const key = "ukey:" + testenv.Member
	site := authzclient.Scope{Sites: []string{testenv.Site}}
	x.authz.Grant(testenv.Member, PermCreate, site)
	v := x.createSheet(testenv.Member, x.env.MemberInput(x.env.Items(1)...))
	path := "/v1/borrowing/sheets/" + v.ID
	denied := func(method, path string, body any) {
		t.Helper()
		if w := x.call(method, path, key, body); w.Code != http.StatusForbidden {
			t.Errorf("%s %s: %d", method, path, w.Code)
		}
	}
	denied(http.MethodGet, path, nil)
	denied(http.MethodPatch, path, map[string]string{"purpose": "x"})
	denied(http.MethodPost, path+"/submit", nil)
	denied(http.MethodPost, path+"/cancel", nil)
	for _, action := range []string{ActionRead, ActionWrite} {
		if got := x.authorize(key, sheet.ARN(testenv.Site, v.ID).String(), action); got != http.StatusForbidden {
			t.Errorf("attachment %s: %d", action, got)
		}
	}
	for _, q := range []string{"", "?mine=true"} {
		if n := len(x.list(key, q).Items); n != 0 {
			t.Errorf("list %q: %d sheets", q, n)
		}
	}
	x.submitSigned(testenv.Member, v.ID)
	denied(http.MethodPost, path+"/approve", nil)

	x.authz.Grant(key, PermRead, site)
	x.expect(x.call(http.MethodGet, path, key, nil), http.StatusOK, nil)
	if n := len(x.list(key, "").Items); n != 1 {
		t.Errorf("list with scope: %d", n)
	}
	x.authz.Grant(key, PermApprove, site)
	x.expect(x.call(http.MethodPost, path+"/approve", key, nil), http.StatusOK, nil)
}
