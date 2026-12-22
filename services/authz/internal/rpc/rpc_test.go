package rpc

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/authorizer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

type fakeDecider struct {
	err  error
	last principal.Principal
}

func (f *fakeDecider) Decide(_ context.Context, p principal.Principal, perm, target string, parents []string) (authzv1.Reason, error) {
	f.last = p
	if perm == "inventory.item.read" && target == "atl:inventory:paris:item/i1" && len(parents) == 1 {
		return authzv1.Reason_REASON_ALLOWED, f.err
	}
	return authzv1.Reason_REASON_STEP_UP_REQUIRED, f.err
}

func (f *fakeDecider) Lookup(_ context.Context, p principal.Principal, perm string) (authorizer.Scope, error) {
	if perm == "all" {
		return authorizer.Scope{All: true}, f.err
	}
	return authorizer.Scope{Sites: map[string]bool{"paris": true}, Projects: map[string]string{"p1": ""},
		IDs: map[string]schema.Target{"i1": {}}}, f.err
}

func (f *fakeDecider) Effective(context.Context, principal.Principal) ([]string, bool, error) {
	return []string{"a.b.c"}, true, f.err
}

func (f *fakeDecider) Roles(_ context.Context, p principal.Principal) ([]string, []string, error) {
	f.last = p
	return []string{"R1"}, []string{"PR1"}, f.err
}

type fakeKeys struct{ err error }

func (f fakeKeys) Authenticate(_ context.Context, raw string) (model.APIKey, error) {
	if f.err != nil {
		return model.APIKey{}, f.err
	}
	if raw != "good" {
		return model.APIKey{}, apikeys.ErrInvalid
	}
	exp := time.Unix(1700000000, 0)
	return model.APIKey{ID: "k", OwnerKind: principal.OwnerProject, OwnerID: "p", AllowedCIDRs: []string{"10.0.0.0/8"}, ExpiresAt: &exp}, nil
}

// serve exposes h, with a fresh verifier, and returns a client and a function signing principals.
func serve(t *testing.T, h *Handler) (authzv1connect.AuthzServiceClient, func(id string, kind principal.Kind) string) {
	seed := make([]byte, ed25519.SeedSize)
	_, _ = rand.Read(seed)
	signer, _ := principal.NewSigner(base64.StdEncoding.EncodeToString(seed))
	h.Verifier, _ = principal.NewVerifier(signer.PublicKey())
	mux := http.NewServeMux()
	mux.Handle(authzv1connect.NewAuthzServiceHandler(h))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return authzv1connect.NewAuthzServiceClient(srv.Client(), srv.URL), func(id string, kind principal.Kind) string {
		tok, _ := signer.Sign(principal.Principal{ID: id, Kind: kind})
		return tok
	}
}

func setup(t *testing.T) (authzv1connect.AuthzServiceClient, *fakeDecider, *fakeKeys, string) {
	d, k := &fakeDecider{}, &fakeKeys{}
	c, sign := serve(t, &Handler{Decider: d, Keys: k})
	return c, d, k, sign("u1", principal.KindUser)
}

func TestCheck(t *testing.T) {
	c, d, _, tok := setup(t)
	ctx := context.Background()
	res, err := c.Check(ctx, connect.NewRequest(&authzv1.CheckRequest{PrincipalToken: tok, Permission: "inventory.item.read",
		Resource: &authzv1.Resource{Arn: "atl:inventory:paris:item/i1", Parents: []string{"atl:settings:paris:site/paris"}}}))
	if err != nil || !res.Msg.GetAllowed() || d.last.ID != "u1" {
		t.Fatalf("check: %v %v", res, err)
	}
	if _, err := c.Check(ctx, connect.NewRequest(&authzv1.CheckRequest{PrincipalToken: "bad"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("bad token: %v", err)
	}
	many, err := c.CheckMany(ctx, connect.NewRequest(&authzv1.CheckManyRequest{PrincipalToken: tok, Items: []*authzv1.CheckItem{
		{Permission: "x.y.z", Resource: &authzv1.Resource{Arn: "a"}}, {Permission: "inventory.item.read", Resource: &authzv1.Resource{Arn: "a"}},
	}}))
	if err != nil || len(many.Msg.GetResults()) != 2 || many.Msg.GetResults()[0].GetReason() != authzv1.Reason_REASON_STEP_UP_REQUIRED {
		t.Fatalf("check many: %v %v", many, err)
	}
	if _, err := c.CheckMany(ctx, connect.NewRequest(&authzv1.CheckManyRequest{PrincipalToken: "bad"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("check many bad token: %v", err)
	}
	if _, err := c.CheckMany(ctx, connect.NewRequest(&authzv1.CheckManyRequest{Items: make([]*authzv1.CheckItem, MaxItems+1)})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("too many: %v", err)
	}
	d.err = errors.New("down")
	if _, err := c.Check(ctx, connect.NewRequest(&authzv1.CheckRequest{PrincipalToken: tok})); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("down: %v", err)
	}
	if _, err := c.CheckMany(ctx, connect.NewRequest(&authzv1.CheckManyRequest{PrincipalToken: tok, Items: []*authzv1.CheckItem{{}}})); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("many down: %v", err)
	}
}

func TestLookupAndEffective(t *testing.T) {
	c, d, _, tok := setup(t)
	ctx := context.Background()
	res, err := c.LookupResources(ctx, connect.NewRequest(&authzv1.LookupResourcesRequest{PrincipalToken: tok, Permission: "some"}))
	if err != nil || res.Msg.GetAll() || res.Msg.GetSites()[0] != "paris" || res.Msg.GetProjects()[0] != "p1" || res.Msg.GetIds()[0] != "i1" {
		t.Fatalf("lookup: %v %v", res, err)
	}
	res, _ = c.LookupResources(ctx, connect.NewRequest(&authzv1.LookupResourcesRequest{PrincipalToken: tok, Permission: "all"}))
	if !res.Msg.GetAll() || len(res.Msg.GetSites()) != 0 {
		t.Fatalf("lookup all: %v", res)
	}
	eff, err := c.EffectivePermissions(ctx, connect.NewRequest(&authzv1.EffectivePermissionsRequest{PrincipalToken: tok}))
	if err != nil || !eff.Msg.GetCanAdminMode() || eff.Msg.GetPermissions()[0] != "a.b.c" {
		t.Fatalf("effective: %v %v", eff, err)
	}
	roles, err := c.SubjectRoles(ctx, connect.NewRequest(&authzv1.SubjectRolesRequest{PrincipalToken: tok}))
	if err != nil || roles.Msg.GetRoleIds()[0] != "R1" || roles.Msg.GetProjectRoleIds()[0] != "PR1" {
		t.Fatalf("roles: %v %v", roles, err)
	}
	for _, call := range []func() error{
		func() error {
			_, err := c.SubjectRoles(ctx, connect.NewRequest(&authzv1.SubjectRolesRequest{}))
			return err
		},
		func() error {
			_, err := c.LookupResources(ctx, connect.NewRequest(&authzv1.LookupResourcesRequest{}))
			return err
		},
		func() error {
			_, err := c.EffectivePermissions(ctx, connect.NewRequest(&authzv1.EffectivePermissionsRequest{}))
			return err
		},
	} {
		if connect.CodeOf(call()) != connect.CodeUnauthenticated {
			t.Fatal("missing token must be rejected")
		}
	}
	d.err = errors.New("down")
	if _, err := c.LookupResources(ctx, connect.NewRequest(&authzv1.LookupResourcesRequest{PrincipalToken: tok})); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("lookup down: %v", err)
	}
	if _, err := c.EffectivePermissions(ctx, connect.NewRequest(&authzv1.EffectivePermissionsRequest{PrincipalToken: tok})); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("effective down: %v", err)
	}
	if _, err := c.SubjectRoles(ctx, connect.NewRequest(&authzv1.SubjectRolesRequest{PrincipalToken: tok})); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("roles down: %v", err)
	}
}

func TestAuthenticateAPIKey(t *testing.T) {
	c, _, k, _ := setup(t)
	ctx := context.Background()
	res, err := c.AuthenticateAPIKey(ctx, connect.NewRequest(&authzv1.AuthenticateAPIKeyRequest{Key: "good"}))
	if err != nil || res.Msg.GetKeyId() != "k" || res.Msg.GetOwnerKind() != "project" || res.Msg.GetExpiresAt() != 1700000000 || len(res.Msg.GetAllowedCidrs()) != 1 {
		t.Fatalf("auth: %v %v", res, err)
	}
	if _, err := c.AuthenticateAPIKey(ctx, connect.NewRequest(&authzv1.AuthenticateAPIKeyRequest{Key: "bad"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("bad key: %v", err)
	}
	k.err = errors.New("down")
	if _, err := c.AuthenticateAPIKey(ctx, connect.NewRequest(&authzv1.AuthenticateAPIKeyRequest{Key: "good"})); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("down: %v", err)
	}
}
