package rpc

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"connectrpc.com/connect"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func TestUserRoles(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	_, _ = rand.Read(seed)
	signer, _ := principal.NewSigner(base64.StdEncoding.EncodeToString(seed))
	verifier, _ := principal.NewVerifier(signer.PublicKey())
	d := &fakeDecider{}
	path, h := authzv1connect.NewAuthzServiceHandler(&Handler{Decider: d, Keys: fakeKeys{}, Verifier: verifier})
	mux := http.NewServeMux()
	mux.Handle(path, h)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := authzv1connect.NewAuthzServiceClient(srv.Client(), srv.URL)
	svc, _ := signer.Sign(principal.Principal{ID: UserRolesReader, Kind: principal.KindService})
	user, _ := signer.Sign(principal.Principal{ID: "u1", Kind: principal.KindUser})
	other, _ := signer.Sign(principal.Principal{ID: "events", Kind: principal.KindService})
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
