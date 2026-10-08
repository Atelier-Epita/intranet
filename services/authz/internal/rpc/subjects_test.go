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
	"testing"

	"connectrpc.com/connect"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/authorizer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

func (f *fakeDecider) Subjects(_ context.Context, perm, target string, parents []string) (authorizer.Holders, error) {
	switch perm {
	case "unknown":
		return authorizer.Holders{}, authorizer.ErrUnknownPermission
	case "badtarget":
		return authorizer.Holders{}, fmt.Errorf("%w: x", schema.ErrTarget)
	}
	if target != "atl:inventory:paris:issue/i1" || len(parents) != 1 {
		return authorizer.Holders{}, errors.New("unexpected target")
	}
	return authorizer.Holders{UserIDs: []string{"u1", "u2"}, DefaultRole: true}, f.err
}

func TestLookupSubjects(t *testing.T) {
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
	svc, _ := signer.Sign(principal.Principal{ID: "notifications", Kind: principal.KindService})
	user, _ := signer.Sign(principal.Principal{ID: "u1", Kind: principal.KindUser})
	ctx := context.Background()
	call := func(tok, perm string) (*connect.Response[authzv1.LookupSubjectsResponse], error) {
		return c.LookupSubjects(ctx, connect.NewRequest(&authzv1.LookupSubjectsRequest{PrincipalToken: tok, Permission: perm,
			Resource: &authzv1.Resource{Arn: "atl:inventory:paris:issue/i1", Parents: []string{"atl:settings:paris:site/paris"}}}))
	}
	res, err := call(svc, "inventory.issue.handle")
	if err != nil || len(res.Msg.GetUserIds()) != 2 || !res.Msg.GetDefaultRole() {
		t.Fatalf("lookup subjects: %v %v", res, err)
	}
	cases := []struct {
		tok, perm string
		code      connect.Code
	}{
		{"bad", "x", connect.CodeUnauthenticated},
		{user, "inventory.issue.handle", connect.CodePermissionDenied},
		{svc, "unknown", connect.CodeInvalidArgument},
		{svc, "badtarget", connect.CodeInvalidArgument},
	}
	for _, cs := range cases {
		if _, err := call(cs.tok, cs.perm); connect.CodeOf(err) != cs.code {
			t.Errorf("%s: %v, want %v", cs.perm, err, cs.code)
		}
	}
	d.err = errors.New("down")
	if _, err := call(svc, "inventory.issue.handle"); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("down: %v", err)
	}
}
