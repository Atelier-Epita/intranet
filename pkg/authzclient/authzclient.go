// Package authzclient is the client services use to ask the authz service for decisions.
package authzclient

import (
	"context"
	"net/http"
	"slices"
	"time"

	"connectrpc.com/connect"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Authorizer is the part of Client most services need.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
	Lookup(ctx context.Context, permission string) (Scope, error)
}

// Client checks permissions.
type Client struct {
	rpc authzv1connect.AuthzServiceClient
}

// New returns a client for the authz service base URL.
func New(baseURL string) *Client {
	hc := &http.Client{Timeout: 5 * time.Second}
	return &Client{rpc: authzv1connect.NewAuthzServiceClient(hc, baseURL)}
}

// NewWithRPC wraps an existing RPC client (tests).
func NewWithRPC(rpc authzv1connect.AuthzServiceClient) *Client { return &Client{rpc: rpc} }

// RPC exposes the raw client.
func (c *Client) RPC() authzv1connect.AuthzServiceClient { return c.rpc }

func resource(target arn.ARN, parents []arn.ARN) *authzv1.Resource {
	r := &authzv1.Resource{Arn: target.String()}
	for _, p := range parents {
		r.Parents = append(r.Parents, p.String())
	}
	return r
}

// Check returns nil when allowed, or a problem describing the denial.
func (c *Client) Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error {
	if !principal.FromContext(ctx).Authenticated() {
		return problem.Unauthorized("authentication required")
	}
	res, err := c.rpc.Check(ctx, connect.NewRequest(&authzv1.CheckRequest{
		PrincipalToken: principal.TokenFromContext(ctx), Permission: permission, Resource: resource(target, parents),
	}))
	if err != nil {
		return problem.Unavailable("authorization service unavailable").Wrap(err)
	}
	return denial(res.Msg)
}

// Allowed is Check returning a boolean; dependency errors are returned.
func (c *Client) Allowed(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) (bool, error) {
	err := c.Check(ctx, permission, target, parents...)
	if err == nil {
		return true, nil
	}
	if Denied(err) {
		return false, nil
	}
	return false, err
}

// Denied reports whether err is a denial, as opposed to a dependency error.
func Denied(err error) bool {
	s := problem.From(err).Status
	return s == http.StatusForbidden || s == http.StatusUnauthorized
}

func denial(r *authzv1.CheckResponse) error {
	if r.GetAllowed() {
		return nil
	}
	switch r.GetReason() {
	case authzv1.Reason_REASON_STEP_UP_REQUIRED:
		p := problem.Forbidden("a recent passkey validation is required")
		p.Code = "step_up_required"
		return p
	case authzv1.Reason_REASON_ADMIN_MODE_REQUIRED:
		p := problem.Forbidden("admin mode is required")
		p.Code = "admin_mode_required"
		return p
	}
	return problem.Forbidden("permission denied")
}

// Scope is the set of resources a principal may act on.
type Scope struct {
	All      bool
	Sites    []string
	Projects []string
	IDs      []string
}

// Empty reports whether nothing is granted.
func (s Scope) Empty() bool {
	return !s.All && len(s.Sites) == 0 && len(s.Projects) == 0 && len(s.IDs) == 0
}

// Union returns the resources covered by s or o.
func (s Scope) Union(o Scope) Scope {
	return Scope{All: s.All || o.All, Sites: slices.Concat(s.Sites, o.Sites),
		Projects: slices.Concat(s.Projects, o.Projects), IDs: slices.Concat(s.IDs, o.IDs)}
}

// Lookup returns the scope on which the principal holds permission.
func (c *Client) Lookup(ctx context.Context, permission string) (Scope, error) {
	if !principal.FromContext(ctx).Authenticated() {
		return Scope{}, nil
	}
	res, err := c.rpc.LookupResources(ctx, connect.NewRequest(&authzv1.LookupResourcesRequest{
		PrincipalToken: principal.TokenFromContext(ctx), Permission: permission,
	}))
	if err != nil {
		return Scope{}, problem.Unavailable("authorization service unavailable").Wrap(err)
	}
	m := res.Msg
	return Scope{All: m.GetAll(), Sites: m.GetSites(), Projects: m.GetProjects(), IDs: m.GetIds()}, nil
}

// Roles lists the roles a principal belongs to.
type Roles struct {
	// Global role IDs (including the default user role and Keycloak-synced roles).
	Global []string
	// Project role IDs.
	Project []string
}

// Roles returns the roles of the principal in ctx; anonymous principals have none.
func (c *Client) Roles(ctx context.Context) (Roles, error) {
	if !principal.FromContext(ctx).Authenticated() {
		return Roles{}, nil
	}
	res, err := c.rpc.SubjectRoles(ctx, connect.NewRequest(&authzv1.SubjectRolesRequest{
		PrincipalToken: principal.TokenFromContext(ctx),
	}))
	if err != nil {
		return Roles{}, problem.Unavailable("authorization service unavailable").Wrap(err)
	}
	return Roles{Global: res.Msg.GetRoleIds(), Project: res.Msg.GetProjectRoleIds()}, nil
}
