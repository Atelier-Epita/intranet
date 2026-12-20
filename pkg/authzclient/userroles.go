package authzclient

import (
	"context"

	"connectrpc.com/connect"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// MaxUsers is the number of users sent per UserRoles call (the authz service limit).
const MaxUsers = 100

// UserRoles returns the global role IDs of each user (default user role included), keyed by user
// ID, in batches of MaxUsers. The principal in ctx must be a service principal.
func (c *Client) UserRoles(ctx context.Context, userIDs []string) (map[string][]string, error) {
	if principal.FromContext(ctx).Kind != principal.KindService {
		return nil, problem.Forbidden("service principal required")
	}
	out := make(map[string][]string, len(userIDs))
	for start := 0; start < len(userIDs); start += MaxUsers {
		batch := userIDs[start:min(start+MaxUsers, len(userIDs))]
		res, err := c.rpc.UserRoles(ctx, connect.NewRequest(&authzv1.UserRolesRequest{
			PrincipalToken: principal.TokenFromContext(ctx), UserIds: batch,
		}))
		if err != nil {
			return nil, problem.Unavailable("authorization service unavailable").Wrap(err)
		}
		for _, u := range res.Msg.GetUsers() {
			out[u.GetUserId()] = u.GetRoleIds()
		}
	}
	return out, nil
}
