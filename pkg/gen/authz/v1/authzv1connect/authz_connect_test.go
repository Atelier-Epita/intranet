package authzv1connect

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"connectrpc.com/connect"

	v1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
)

// echoHandler answers every RPC with values derived from its request.
type echoHandler struct{}

func (echoHandler) Check(_ context.Context, r *connect.Request[v1.CheckRequest]) (*connect.Response[v1.CheckResponse], error) {
	return connect.NewResponse(&v1.CheckResponse{Allowed: r.Msg.GetPermission() == "p", Reason: v1.Reason_REASON_ALLOWED}), nil
}

func (echoHandler) CheckMany(_ context.Context, r *connect.Request[v1.CheckManyRequest]) (*connect.Response[v1.CheckManyResponse], error) {
	out := &v1.CheckManyResponse{}
	for range r.Msg.GetItems() {
		out.Results = append(out.Results, &v1.CheckResponse{Allowed: true})
	}
	return connect.NewResponse(out), nil
}

func (echoHandler) LookupResources(_ context.Context, r *connect.Request[v1.LookupResourcesRequest]) (*connect.Response[v1.LookupResourcesResponse], error) {
	return connect.NewResponse(&v1.LookupResourcesResponse{Ids: []string{r.Msg.GetPermission()}}), nil
}

func (echoHandler) EffectivePermissions(_ context.Context, r *connect.Request[v1.EffectivePermissionsRequest]) (*connect.Response[v1.EffectivePermissionsResponse], error) {
	return connect.NewResponse(&v1.EffectivePermissionsResponse{Permissions: []string{r.Msg.GetPrincipalToken()}}), nil
}

func (echoHandler) AuthenticateAPIKey(_ context.Context, r *connect.Request[v1.AuthenticateAPIKeyRequest]) (*connect.Response[v1.AuthenticateAPIKeyResponse], error) {
	return connect.NewResponse(&v1.AuthenticateAPIKeyResponse{KeyId: r.Msg.GetKey()}), nil
}

func (echoHandler) SubjectRoles(_ context.Context, r *connect.Request[v1.SubjectRolesRequest]) (*connect.Response[v1.SubjectRolesResponse], error) {
	return connect.NewResponse(&v1.SubjectRolesResponse{RoleIds: []string{r.Msg.GetPrincipalToken()}}), nil
}

func (echoHandler) LookupSubjects(_ context.Context, r *connect.Request[v1.LookupSubjectsRequest]) (*connect.Response[v1.LookupSubjectsResponse], error) {
	return connect.NewResponse(&v1.LookupSubjectsResponse{UserIds: []string{r.Msg.GetResource().GetArn()}}), nil
}

func (echoHandler) UserRoles(_ context.Context, r *connect.Request[v1.UserRolesRequest]) (*connect.Response[v1.UserRolesResponse], error) {
	out := &v1.UserRolesResponse{}
	for _, id := range r.Msg.GetUserIds() {
		out.Users = append(out.Users, &v1.UserRoles{UserId: id})
	}
	return connect.NewResponse(out), nil
}

func (echoHandler) StepUpChallenge(_ context.Context, r *connect.Request[v1.StepUpChallengeRequest]) (*connect.Response[v1.StepUpChallengeResponse], error) {
	return connect.NewResponse(&v1.StepUpChallengeResponse{WebauthnChallengeId: r.Msg.GetUserId()}), nil
}

func (echoHandler) StepUpVerify(_ context.Context, r *connect.Request[v1.StepUpVerifyRequest]) (*connect.Response[v1.StepUpVerifyResponse], error) {
	return connect.NewResponse(&v1.StepUpVerifyResponse{Ok: r.Msg.GetCode() != ""}), nil
}

func newClient(t *testing.T, h AuthzServiceHandler) AuthzServiceClient {
	t.Helper()
	path, handler := NewAuthzServiceHandler(h)
	mux := http.NewServeMux()
	mux.Handle(path, handler)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return NewAuthzServiceClient(srv.Client(), srv.URL+"/")
}

func TestClientHandlerRoundTrip(t *testing.T) {
	c := newClient(t, echoHandler{})
	ctx := context.Background()

	check, err := c.Check(ctx, connect.NewRequest(&v1.CheckRequest{Permission: "p"}))
	if err != nil || !check.Msg.GetAllowed() || check.Msg.GetReason() != v1.Reason_REASON_ALLOWED {
		t.Errorf("Check = %v, %v", check, err)
	}
	many, err := c.CheckMany(ctx, connect.NewRequest(&v1.CheckManyRequest{Items: []*v1.CheckItem{{}, {}}}))
	if err != nil || len(many.Msg.GetResults()) != 2 {
		t.Errorf("CheckMany = %v, %v", many, err)
	}
	lookup, err := c.LookupResources(ctx, connect.NewRequest(&v1.LookupResourcesRequest{Permission: "read"}))
	if err != nil || !slices.Equal(lookup.Msg.GetIds(), []string{"read"}) {
		t.Errorf("LookupResources = %v, %v", lookup, err)
	}
	eff, err := c.EffectivePermissions(ctx, connect.NewRequest(&v1.EffectivePermissionsRequest{PrincipalToken: "tok"}))
	if err != nil || !slices.Equal(eff.Msg.GetPermissions(), []string{"tok"}) {
		t.Errorf("EffectivePermissions = %v, %v", eff, err)
	}
	key, err := c.AuthenticateAPIKey(ctx, connect.NewRequest(&v1.AuthenticateAPIKeyRequest{Key: "k1"}))
	if err != nil || key.Msg.GetKeyId() != "k1" {
		t.Errorf("AuthenticateAPIKey = %v, %v", key, err)
	}
	roles, err := c.SubjectRoles(ctx, connect.NewRequest(&v1.SubjectRolesRequest{PrincipalToken: "tok"}))
	if err != nil || !slices.Equal(roles.Msg.GetRoleIds(), []string{"tok"}) {
		t.Errorf("SubjectRoles = %v, %v", roles, err)
	}
	subjects, err := c.LookupSubjects(ctx, connect.NewRequest(&v1.LookupSubjectsRequest{Resource: &v1.Resource{Arn: "arn"}}))
	if err != nil || !slices.Equal(subjects.Msg.GetUserIds(), []string{"arn"}) {
		t.Errorf("LookupSubjects = %v, %v", subjects, err)
	}
	users, err := c.UserRoles(ctx, connect.NewRequest(&v1.UserRolesRequest{UserIds: []string{"u1"}}))
	if err != nil || len(users.Msg.GetUsers()) != 1 || users.Msg.GetUsers()[0].GetUserId() != "u1" {
		t.Errorf("UserRoles = %v, %v", users, err)
	}
	ch, err := c.StepUpChallenge(ctx, connect.NewRequest(&v1.StepUpChallengeRequest{UserId: "u1"}))
	if err != nil || ch.Msg.GetWebauthnChallengeId() != "u1" {
		t.Errorf("StepUpChallenge = %v, %v", ch, err)
	}
	verify, err := c.StepUpVerify(ctx, connect.NewRequest(&v1.StepUpVerifyRequest{Code: "123456"}))
	if err != nil || !verify.Msg.GetOk() {
		t.Errorf("StepUpVerify = %v, %v", verify, err)
	}
}

func TestUnimplementedHandler(t *testing.T) {
	c := newClient(t, UnimplementedAuthzServiceHandler{})
	ctx := context.Background()
	calls := map[string]func() error{
		"Check": func() error { _, err := c.Check(ctx, connect.NewRequest(&v1.CheckRequest{})); return err },
		"CheckMany": func() error {
			_, err := c.CheckMany(ctx, connect.NewRequest(&v1.CheckManyRequest{}))
			return err
		},
		"LookupResources": func() error {
			_, err := c.LookupResources(ctx, connect.NewRequest(&v1.LookupResourcesRequest{}))
			return err
		},
		"EffectivePermissions": func() error {
			_, err := c.EffectivePermissions(ctx, connect.NewRequest(&v1.EffectivePermissionsRequest{}))
			return err
		},
		"AuthenticateAPIKey": func() error {
			_, err := c.AuthenticateAPIKey(ctx, connect.NewRequest(&v1.AuthenticateAPIKeyRequest{}))
			return err
		},
		"SubjectRoles": func() error {
			_, err := c.SubjectRoles(ctx, connect.NewRequest(&v1.SubjectRolesRequest{}))
			return err
		},
		"LookupSubjects": func() error {
			_, err := c.LookupSubjects(ctx, connect.NewRequest(&v1.LookupSubjectsRequest{}))
			return err
		},
		"UserRoles": func() error {
			_, err := c.UserRoles(ctx, connect.NewRequest(&v1.UserRolesRequest{}))
			return err
		},
		"StepUpChallenge": func() error {
			_, err := c.StepUpChallenge(ctx, connect.NewRequest(&v1.StepUpChallengeRequest{}))
			return err
		},
		"StepUpVerify": func() error {
			_, err := c.StepUpVerify(ctx, connect.NewRequest(&v1.StepUpVerifyRequest{}))
			return err
		},
	}
	for name, call := range calls {
		if got := connect.CodeOf(call()); got != connect.CodeUnimplemented {
			t.Errorf("%s: code = %v, want unimplemented", name, got)
		}
	}
}

func TestUnknownProcedure(t *testing.T) {
	path, handler := NewAuthzServiceHandler(echoHandler{})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path+"Nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
