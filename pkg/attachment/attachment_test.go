package attachment_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
)

func TestAuthorize(t *testing.T) {
	var got attachment.Request
	api := testkit.NewAPI(t, func(r gin.IRouter) {
		attachment.Register(r, "things", func(_ context.Context, req attachment.Request) error {
			got = req
			if req.Write {
				return problem.Forbidden("read only")
			}
			return nil
		})
	})
	const owner = "atl:things:paris:thing/T1"
	for _, tc := range []struct {
		user, owner, action string
		status              int
	}{
		{"u", owner, "read", http.StatusNoContent},
		{"u", owner, "write", http.StatusForbidden},
		{"", owner, "read", http.StatusUnauthorized},
		{"u", owner, "delete", http.StatusUnprocessableEntity}, // no file
		{"u", owner, "rename", http.StatusUnprocessableEntity},
		{"u", "nope", "read", http.StatusNotFound},
		{"u", "atl:others:paris:thing/T1", "read", http.StatusNotFound},
		{"u", owner + "/part/P1", "read", http.StatusNotFound},
	} {
		got = attachment.Request{}
		w := api.Call(http.MethodPost, "/internal/v1/attachments/authorize", tc.user,
			map[string]any{"owner": tc.owner, "action": tc.action, "parents": []string{"p"}})
		if w.Code != tc.status {
			t.Errorf("%+v: %d %s", tc, w.Code, w.Body)
		}
		asked := tc.status == http.StatusNoContent || tc.status == http.StatusForbidden
		if asked != (got.Owner.String() == owner) || asked && len(got.Parents) != 1 {
			t.Errorf("%+v: request %+v", tc, got)
		}
	}
}

// A deletion names its file and stays a write for the services that ignore it.
func TestAuthorizeDelete(t *testing.T) {
	var got attachment.Request
	authorize := func(_ context.Context, req attachment.Request) error {
		got = req
		return nil
	}
	api := testkit.NewAPI(t, func(r gin.IRouter) { attachment.Register(r, "things", authorize) })
	const owner = "atl:things:paris:thing/T1"
	file := attachment.File{ID: "F1", Purpose: "scan", UploadedBy: "u2"}
	for action, want := range map[string]attachment.Request{"read": {}, "write": {Write: true}, "delete": {Write: true, Delete: &file}} {
		w := api.Call(http.MethodPost, "/internal/v1/attachments/authorize", "u", map[string]any{"owner": owner, "action": action, "file": file})
		if w.Code != http.StatusNoContent || got.Owner.String() != owner || got.Write != want.Write || (got.Delete == nil) != (want.Delete == nil) ||
			got.Delete != nil && *got.Delete != file {
			t.Errorf("%s: %d %s, %+v", action, w.Code, w.Body, got)
		}
	}
}

type thing struct{ site, project string }

func (r thing) ARN() arn.ARN { return arn.New("things", r.site, "thing", "T1") }
func (r thing) Parents() []arn.ARN {
	return []arn.ARN{arn.Site(r.site), arn.Project(r.site, r.project)}
}

func TestCheck(t *testing.T) {
	authz := testkit.NewAuthz()
	authz.Grant("reader", "things.thing.read", authzclient.Scope{Projects: []string{"P1"}})
	authz.Grant("writer", "things.thing.update", authzclient.Scope{Projects: []string{"P1"}})
	errLoad := problem.Unavailable("down")
	for _, tc := range []struct {
		name, user string
		res        thing
		load       error
		read       int
		write      int
	}{
		{"reader", "reader", thing{"paris", "P1"}, nil, 0, http.StatusForbidden},
		{"writer", "writer", thing{"paris", "P1"}, nil, http.StatusForbidden, 0},
		{"other project", "reader", thing{"paris", "P2"}, nil, http.StatusForbidden, http.StatusForbidden},
		{"other site", "reader", thing{"lyon", "P1"}, nil, http.StatusNotFound, http.StatusNotFound},
		{"not loaded", "reader", thing{"paris", "P1"}, errLoad, http.StatusServiceUnavailable, http.StatusServiceUnavailable},
	} {
		for write, want := range map[bool]int{false: tc.read, true: tc.write} {
			// The parents of the request are ignored.
			req := attachment.Request{Owner: arn.New("things", "paris", "thing", "T1"), Parents: []string{"atl:projects:paris:project/P1"}, Write: write}
			err := attachment.Check(testkit.As(tc.user), authz, req, tc.res, tc.load)
			if want == 0 && err != nil || want != 0 && (err == nil || problem.From(err).Status != want) {
				t.Errorf("%s, write %v: %v, want %d", tc.name, write, err, want)
			}
		}
	}
}
