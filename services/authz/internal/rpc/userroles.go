package rpc

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// MaxUsers bounds UserRoles requests.
const MaxUsers = 100

// UserRolesReader is the only service principal allowed to read user roles in bulk (the
// discord role sync; its principal ID is its service name).
const UserRolesReader = "discord"

// UserRoles implements AuthzService.UserRoles (discord service only): the global roles of
// each requested user, default user role included.
func (h *Handler) UserRoles(ctx context.Context, req *connect.Request[authzv1.UserRolesRequest]) (*connect.Response[authzv1.UserRolesResponse], error) {
	if len(req.Msg.GetUserIds()) > MaxUsers {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("too many users"))
	}
	p, ctx, err := h.principal(ctx, req.Msg.GetPrincipalToken())
	if err != nil {
		return nil, err
	}
	if p.Kind != principal.KindService || p.ID != UserRolesReader {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("discord service principal required"))
	}
	out := &authzv1.UserRolesResponse{}
	for _, id := range req.Msg.GetUserIds() {
		if id == "" {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("empty user ID"))
		}
		global, _, err := h.Decider.Roles(ctx, principal.Principal{ID: id, Kind: principal.KindUser})
		if err != nil {
			return nil, unavailable(err)
		}
		out.Users = append(out.Users, &authzv1.UserRoles{UserId: id, RoleIds: global})
	}
	return connect.NewResponse(out), nil
}
