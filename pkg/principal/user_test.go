package principal_test

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
)

func TestRequireUser(t *testing.T) {
	a := testkit.NewAPI(t, func(r gin.IRouter) {
		r.GET("/me", principal.RequireUser(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	})
	for user, want := range map[string]int{"u1": http.StatusNoContent, "": http.StatusUnauthorized, "ukey:u1": http.StatusForbidden,
		"key:p1": http.StatusForbidden} {
		if w := a.Call(http.MethodGet, "/me", user, nil); w.Code != want {
			t.Errorf("%q: %d, want %d", user, w.Code, want)
		}
	}
	for _, kind := range []principal.Kind{principal.KindService, principal.KindDelegated} {
		a.User = func(id string) principal.Principal { return principal.Principal{ID: id, Kind: kind} }
		if w := a.Call(http.MethodGet, "/me", "u1", nil); w.Code != http.StatusForbidden {
			t.Errorf("%s: %d", kind, w.Code)
		}
	}
}
