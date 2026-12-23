package testkit

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// TestAuthz: a fake granting too much would hide missing permission checks in every service.
func TestAuthz(t *testing.T) {
	a := NewAuthz("things.thing.read_all")
	target, site, project := arn.New("things", "paris", "thing", "T1"), arn.Site("paris"), arn.Project("paris", "P1")
	for user, s := range map[string]authzclient.Scope{
		"all": {All: true}, "site": {Sites: []string{"paris"}}, "id": {IDs: []string{"T1", "*"}}, "project": {Projects: []string{"P1"}},
		"other": {Sites: []string{"lyon"}, IDs: []string{"T2"}, Projects: []string{"P2", "T1"}},
	} {
		a.Grant(user, "things.thing.read", s)
	}
	a.Grant("*", "things.thing.create", authzclient.Scope{All: true})
	a.Grant("all", "things.thing.read_all", authzclient.Scope{All: true})
	admin := principal.WithContext(context.Background(), User("all!"))
	for _, tc := range []struct {
		name   string
		ctx    context.Context
		perm   string
		target arn.ARN
		code   string
	}{
		{"all", As("all"), "things.thing.read", target, ""},
		{"site", As("site"), "things.thing.read", target, ""},
		{"id", As("id"), "things.thing.read", target, ""},
		{"wildcard is not an ID", As("id"), "things.thing.read", arn.New("things", "paris", "thing", arn.Wildcard), "forbidden"},
		{"project parent", As("project"), "things.thing.read", target, ""},
		{"project itself", As("project"), "things.thing.read", project, ""},
		{"other scope", As("other"), "things.thing.read", target, "forbidden"},
		{"no grant", As("nobody"), "things.thing.read", target, "forbidden"},
		{"granted to everyone", As("nobody"), "things.thing.create", target, ""},
		{"anonymous", context.Background(), "things.thing.create", target, "unauthenticated"},
		{"elevated", As("all"), "things.thing.read_all", target, "admin_mode_required"},
		{"elevated in admin mode", admin, "things.thing.read_all", target, ""},
	} {
		err := a.Check(tc.ctx, tc.perm, tc.target, site, project)
		if tc.code == "" && err != nil || tc.code != "" && problem.From(err).Code != tc.code {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	if c := a.Checks(); len(c) != 12 || c[0] != "things.thing.read "+target.String() {
		t.Errorf("checks %v", c)
	}
	if s, _ := a.Lookup(As("all"), "things.thing.read_all"); !s.Empty() {
		t.Error("elevated lookup without admin mode")
	}
	if s, _ := a.Lookup(admin, "things.thing.read_all"); !s.All {
		t.Error("elevated lookup in admin mode")
	}
	a.Typed = true
	for perm, want := range map[string]map[string]bool{
		"things.thing.read":     {target.String(): true, "atl:things:paris:part/T1": false, "atl:things:paris:part/*": true, site.String(): true},
		"projects.project.read": {project.String(): true, target.String(): false},
	} {
		a.Grant("typed", perm, authzclient.Scope{All: true})
		for on, ok := range want {
			target, err := arn.Parse(on)
			if err != nil {
				t.Fatal(err)
			}
			if err := a.Check(As("typed"), perm, target); (err == nil) != ok {
				t.Errorf("%s on %s: %v", perm, on, err)
			}
		}
	}
	a.Fail = true
	if _, err := a.Lookup(As("all"), "things.thing.read"); err == nil || a.Check(As("all"), "things.thing.read", target) == nil {
		t.Error("outage hidden")
	}
}

func TestAPI(t *testing.T) {
	var got principal.Principal
	var token string
	a := NewAPI(t, func(r gin.IRouter) {
		r.POST("/x", func(c *gin.Context) {
			ctx := c.Request.Context()
			got, token = principal.FromContext(ctx), principal.TokenFromContext(ctx)
			c.JSON(http.StatusOK, gin.H{"h": c.GetHeader("X-H")})
		})
	})
	for user, want := range map[string]principal.Principal{
		"":       {Kind: principal.KindAnonymous},
		"u":      {ID: "u", Kind: principal.KindUser},
		"u!":     {ID: "u", Kind: principal.KindUser, AdminMode: true},
		"ukey:u": {ID: "ukey:u", Kind: principal.KindAPIKey, OwnerKind: principal.OwnerUser, OwnerID: "u"},
		"key:p":  {ID: "key:p", Kind: principal.KindAPIKey, OwnerKind: principal.OwnerProject, OwnerID: "p"},
	} {
		var out struct{ H string }
		a.Expect(a.Call(http.MethodPost, "/x", user, map[string]int{"a": 1}, "X-H", "v"), http.StatusOK, &out)
		if got != want || out.H != "v" || (token == "") != (user == "") {
			t.Errorf("%q: %+v %q %+v", user, got, token, out)
		}
	}
}

func TestCode(t *testing.T) {
	a := NewAPI(t, func(r gin.IRouter) {
		r.GET("/x", func(c *gin.Context) { httpx.Fail(c, problem.Conflict("taken", "already taken")) })
	})
	if c := Code(a.Call(http.MethodGet, "/x", "", nil)); c != "taken" {
		t.Fatal(c)
	}
}

func TestClock(t *testing.T) {
	c := NewClock(time.Unix(0, 0))
	if c.Advance(time.Hour); !c.Now().Equal(time.Unix(3600, 0)) {
		t.Fatal(c.Now())
	}
}
