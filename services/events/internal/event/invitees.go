package event

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Limits on invitations.
const (
	MaxInvitedUsers = 500
	MaxInvitedRoles = 50
)

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// ValidUserID reports whether s is a Keycloak user ID (lower case).
func ValidUserID(s string) bool { return uuidRe.MatchString(s) }

// normalizeInvitees deduplicates the invitee lists and records invalid ones in f.
func normalizeInvitees(in *Invitees, f map[string]string) {
	users := make([]string, 0, len(in.UserIDs))
	for _, u := range compact(in.UserIDs) {
		if u = strings.ToLower(u); !slices.Contains(users, u) {
			users = append(users, u)
		}
	}
	in.UserIDs, in.RoleIDs, in.ProjectRoleIDs = users, compact(in.RoleIDs), compact(in.ProjectRoleIDs)
	if len(users) > MaxInvitedUsers || slices.ContainsFunc(users, func(s string) bool { return !ValidUserID(s) }) {
		f["invitees.user_ids"] = "invalid"
	}
	invalid := func(s string) bool { return !ids.Valid(s) }
	if len(in.RoleIDs) > MaxInvitedRoles || slices.ContainsFunc(in.RoleIDs, invalid) {
		f["invitees.role_ids"] = "invalid"
	}
	if len(in.ProjectRoleIDs) > MaxInvitedRoles || slices.ContainsFunc(in.ProjectRoleIDs, invalid) {
		f["invitees.project_role_ids"] = "invalid"
	}
}

// invited reports whether one of the reader's IDs is in list.
func invited(list, mine []string) bool {
	return slices.ContainsFunc(mine, func(id string) bool { return slices.Contains(list, id) })
}

// Invitations returns a page of the live events naming userID among their invited users, ordered by ID.
func (s *Service) Invitations(ctx context.Context, userID, after string, limit int) ([]Event, error) {
	out, err := mongox.Page[Event](ctx, s.Store.Calendar, mongox.NotDeleted(bson.D{{Key: "invitees.user_ids", Value: userID}}), after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
