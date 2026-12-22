package rpc

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"connectrpc.com/connect"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func TestUserRoles(t *testing.T) {
	d := &fakeDecider{}
	c, sign := serve(t, &Handler{Decider: d})
	svc := sign(UserRolesReader, principal.KindService)
	user := sign("u1", principal.KindUser)
	other := sign("events", principal.KindService)
	call := func(tok string, ids ...string) (*connect.Response[authzv1.UserRolesResponse], error) {
		return c.UserRoles(context.Background(), connect.NewRequest(&authzv1.UserRolesRequest{PrincipalToken: tok, UserIds: ids}))
	}
	res, err := call(svc, "u1", "u2")
	if err != nil || len(res.Msg.GetUsers()) != 2 || res.Msg.GetUsers()[1].GetUserId() != "u2" ||
		!slices.Equal(res.Msg.GetUsers()[0].GetRoleIds(), []string{"R1"}) {
		t.Fatalf("user roles: %v %v", res, err)
	}
	if d.last.Kind != principal.KindUser || d.last.ID != "u2" {
		t.Fatalf("roles must be evaluated as the user: %+v", d.last)
	}
	many := make([]string, MaxUsers+1)
	for i := range many {
		many[i] = fmt.Sprint(i)
	}
	cases := []struct {
		tok  string
		ids  []string
		code connect.Code
	}{
		{"bad", []string{"u1"}, connect.CodeUnauthenticated},
		{user, []string{"u1"}, connect.CodePermissionDenied},
		{other, []string{"u1"}, connect.CodePermissionDenied},
		{svc, many, connect.CodeInvalidArgument},
		{svc, []string{""}, connect.CodeInvalidArgument},
	}
	for _, cs := range cases {
		if _, err := call(cs.tok, cs.ids...); connect.CodeOf(err) != cs.code {
			t.Errorf("%d ids: %v, want %v", len(cs.ids), err, cs.code)
		}
	}
	d.err = errors.New("down")
	if _, err := call(svc, "u1"); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("down: %v", err)
	}
}
