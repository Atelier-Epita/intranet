package authzclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

type userRolesFake struct {
	authzv1connect.UnimplementedAuthzServiceHandler
	fail  bool
	calls int
}

func (f *userRolesFake) UserRoles(_ context.Context, r *connect.Request[authzv1.UserRolesRequest]) (*connect.Response[authzv1.UserRolesResponse], error) {
	f.calls++
	if f.fail || r.Msg.GetPrincipalToken() != "svc" || len(r.Msg.GetUserIds()) > MaxUsers {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("down"))
	}
	out := &authzv1.UserRolesResponse{}
	for _, id := range r.Msg.GetUserIds() {
		out.Users = append(out.Users, &authzv1.UserRoles{UserId: id, RoleIds: []string{"def", "R-" + id}})
	}
	return connect.NewResponse(out), nil
}

func TestUserRoles(t *testing.T) {
	f := &userRolesFake{}
	_, h := authzv1connect.NewAuthzServiceHandler(f)
	srv := httptest.NewServer(h)
	defer srv.Close()
	c := New(srv.URL)
	ctx := principal.WithToken(principal.WithContext(context.Background(), principal.Principal{ID: "discord", Kind: principal.KindService}), "svc")
	ids := make([]string, MaxUsers+3)
	for i := range ids {
		ids[i] = fmt.Sprint("u", i)
	}
	got, err := c.UserRoles(ctx, ids)
	if err != nil || len(got) != len(ids) || got["u101"][1] != "R-u101" || f.calls != 2 {
		t.Fatalf("user roles: %d %v (%d calls)", len(got), err, f.calls)
	}
	user := principal.WithContext(context.Background(), principal.Principal{ID: "u", Kind: principal.KindUser})
	if _, err := c.UserRoles(user, ids[:1]); problem.From(err).Status != http.StatusForbidden {
		t.Fatalf("user caller: %v", err)
	}
	f.fail = true
	if _, err := c.UserRoles(ctx, ids[:1]); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("unavailable: %v", err)
	}
}
