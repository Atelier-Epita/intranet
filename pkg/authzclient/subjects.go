package authzclient

import (
	"context"

	"connectrpc.com/connect"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Holders lists the users holding a permission on a resource.
type Holders struct {
	// UserIDs are the explicit holders (role assignments, manual or Keycloak-synced), sorted.
	UserIDs []string
	// DefaultRole is true when the default user role grants the permission (every user holds it).
	DefaultRole bool
}

// Subjects returns the users holding permission on target (with its parents).
// The principal in ctx must be a service principal.
func (c *Client) Subjects(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) (Holders, error) {
	if principal.FromContext(ctx).Kind != principal.KindService {
		return Holders{}, problem.Forbidden("service principal required")
	}
	res, err := c.rpc.LookupSubjects(ctx, connect.NewRequest(&authzv1.LookupSubjectsRequest{
		PrincipalToken: principal.TokenFromContext(ctx), Permission: permission, Resource: resource(target, parents),
	}))
	if err != nil {
		return Holders{}, problem.Unavailable("authorization service unavailable").Wrap(err)
	}
	return Holders{UserIDs: res.Msg.GetUserIds(), DefaultRole: res.Msg.GetDefaultRole()}, nil
}
