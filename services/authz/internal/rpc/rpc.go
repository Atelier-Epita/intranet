// Package rpc implements the AuthzService ConnectRPC handler.
package rpc

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/authorizer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

// SubjectsReader is the only service allowed to list the holders of a permission.
const SubjectsReader = "notifications"

// MaxItems bounds CheckMany requests.
const MaxItems = 100

// Decider takes decisions.
type Decider interface {
	Decide(ctx context.Context, p principal.Principal, permission, target string, parents []string) (authzv1.Reason, error)
	Lookup(ctx context.Context, p principal.Principal, permission string) (authorizer.Scope, error)
	Effective(ctx context.Context, p principal.Principal) ([]string, bool, error)
	Roles(ctx context.Context, p principal.Principal) (global, project []string, err error)
	Subjects(ctx context.Context, permission, target string, parents []string) (authorizer.Holders, error)
}

// Authenticator validates raw API keys.
type Authenticator interface {
	Authenticate(ctx context.Context, raw string) (model.APIKey, error)
}

// Verifier verifies principal tokens.
type Verifier interface {
	Verify(token string) (principal.Principal, error)
}

// Handler serves AuthzService.
type Handler struct {
	Decider  Decider
	Keys     Authenticator
	Verifier Verifier
	MFA      StepUpper
}

var _ authzv1connect.AuthzServiceHandler = (*Handler)(nil)

func (h *Handler) principal(ctx context.Context, token string) (principal.Principal, context.Context, error) {
	p, err := h.Verifier.Verify(token)
	if err != nil {
		return p, ctx, connect.NewError(connect.CodeUnauthenticated, errors.New("invalid principal token"))
	}
	return p, principal.WithContext(ctx, p), nil
}

func unavailable(err error) error { return connect.NewError(connect.CodeUnavailable, err) }

func (h *Handler) decide(ctx context.Context, p principal.Principal, perm string, r *authzv1.Resource) (*authzv1.CheckResponse, error) {
	reason, err := h.Decider.Decide(ctx, p, perm, r.GetArn(), r.GetParents())
	if err != nil {
		return nil, unavailable(err)
	}
	return &authzv1.CheckResponse{Allowed: reason == authzv1.Reason_REASON_ALLOWED, Reason: reason}, nil
}

// Check implements AuthzService.Check.
func (h *Handler) Check(ctx context.Context, req *connect.Request[authzv1.CheckRequest]) (*connect.Response[authzv1.CheckResponse], error) {
	p, ctx, err := h.principal(ctx, req.Msg.GetPrincipalToken())
	if err != nil {
		return nil, err
	}
	res, err := h.decide(ctx, p, req.Msg.GetPermission(), req.Msg.GetResource())
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

// CheckMany implements AuthzService.CheckMany.
func (h *Handler) CheckMany(ctx context.Context, req *connect.Request[authzv1.CheckManyRequest]) (*connect.Response[authzv1.CheckManyResponse], error) {
	if len(req.Msg.GetItems()) > MaxItems {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("too many items"))
	}
	p, ctx, err := h.principal(ctx, req.Msg.GetPrincipalToken())
	if err != nil {
		return nil, err
	}
	out := &authzv1.CheckManyResponse{}
	for _, it := range req.Msg.GetItems() {
		res, err := h.decide(ctx, p, it.GetPermission(), it.GetResource())
		if err != nil {
			return nil, err
		}
		out.Results = append(out.Results, res)
	}
	return connect.NewResponse(out), nil
}

// LookupResources implements AuthzService.LookupResources.
func (h *Handler) LookupResources(ctx context.Context, req *connect.Request[authzv1.LookupResourcesRequest]) (*connect.Response[authzv1.LookupResourcesResponse], error) {
	p, ctx, err := h.principal(ctx, req.Msg.GetPrincipalToken())
	if err != nil {
		return nil, err
	}
	s, err := h.Decider.Lookup(ctx, p, req.Msg.GetPermission())
	if err != nil {
		return nil, unavailable(err)
	}
	res := &authzv1.LookupResourcesResponse{All: s.All}
	if !s.All {
		res.Sites, res.Projects, res.Ids = s.Sorted()
	}
	return connect.NewResponse(res), nil
}

// EffectivePermissions implements AuthzService.EffectivePermissions.
func (h *Handler) EffectivePermissions(ctx context.Context, req *connect.Request[authzv1.EffectivePermissionsRequest]) (*connect.Response[authzv1.EffectivePermissionsResponse], error) {
	p, ctx, err := h.principal(ctx, req.Msg.GetPrincipalToken())
	if err != nil {
		return nil, err
	}
	names, admin, err := h.Decider.Effective(ctx, p)
	if err != nil {
		return nil, unavailable(err)
	}
	return connect.NewResponse(&authzv1.EffectivePermissionsResponse{Permissions: names, CanAdminMode: admin}), nil
}

// SubjectRoles implements AuthzService.SubjectRoles.
func (h *Handler) SubjectRoles(ctx context.Context, req *connect.Request[authzv1.SubjectRolesRequest]) (*connect.Response[authzv1.SubjectRolesResponse], error) {
	p, ctx, err := h.principal(ctx, req.Msg.GetPrincipalToken())
	if err != nil {
		return nil, err
	}
	global, project, err := h.Decider.Roles(ctx, p)
	if err != nil {
		return nil, unavailable(err)
	}
	return connect.NewResponse(&authzv1.SubjectRolesResponse{RoleIds: global, ProjectRoleIds: project}), nil
}

// LookupSubjects implements AuthzService.LookupSubjects (notifications service only).
func (h *Handler) LookupSubjects(ctx context.Context, req *connect.Request[authzv1.LookupSubjectsRequest]) (*connect.Response[authzv1.LookupSubjectsResponse], error) {
	p, ctx, err := h.principal(ctx, req.Msg.GetPrincipalToken())
	if err != nil {
		return nil, err
	}
	if p.Kind != principal.KindService || p.ID != SubjectsReader {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("reserved to the notifications service"))
	}
	r := req.Msg.GetResource()
	hs, err := h.Decider.Subjects(ctx, req.Msg.GetPermission(), r.GetArn(), r.GetParents())
	switch {
	case errors.Is(err, authorizer.ErrUnknownPermission), errors.Is(err, schema.ErrTarget):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case err != nil:
		return nil, unavailable(err)
	}
	return connect.NewResponse(&authzv1.LookupSubjectsResponse{UserIds: hs.UserIDs, DefaultRole: hs.DefaultRole}), nil
}

// AuthenticateAPIKey implements AuthzService.AuthenticateAPIKey.
func (h *Handler) AuthenticateAPIKey(ctx context.Context, req *connect.Request[authzv1.AuthenticateAPIKeyRequest]) (*connect.Response[authzv1.AuthenticateAPIKeyResponse], error) {
	k, err := h.Keys.Authenticate(ctx, req.Msg.GetKey())
	switch {
	case errors.Is(err, apikeys.ErrInvalid):
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("invalid API key"))
	case err != nil:
		return nil, unavailable(err)
	}
	res := &authzv1.AuthenticateAPIKeyResponse{
		KeyId: k.ID, OwnerKind: string(k.OwnerKind), OwnerId: k.OwnerID, AllowedCidrs: k.AllowedCIDRs,
	}
	if k.ExpiresAt != nil {
		res.ExpiresAt = k.ExpiresAt.Unix()
	}
	return connect.NewResponse(res), nil
}
