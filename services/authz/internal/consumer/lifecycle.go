package consumer

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/mfa"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// Lifecycle implements Members. Every method is idempotent.
type Lifecycle struct {
	Keys  *apikeys.Service
	Roles *roles.Service
	Store *store.Store
	MFA   *mfa.Service
}

// Suspend disables the personal API keys of a soft-deleted member.
func (l Lifecycle) Suspend(ctx context.Context, userID string) error {
	return l.Keys.SuspendUser(ctx, userID)
}

// Resume enables the personal API keys of a restored member again.
func (l Lifecycle) Resume(ctx context.Context, userID string) error {
	return l.Keys.ResumeUser(ctx, userID)
}

// Erase revokes the API keys, removes the role assignments and deletes the login history and
// the second factors of an erased user.
func (l Lifecycle) Erase(ctx context.Context, userID string) error {
	if err := l.Keys.RevokeOwner(ctx, principal.OwnerUser, userID); err != nil {
		return err
	}
	if err := l.Roles.RemoveSubject(ctx, model.SubjectUser, userID); err != nil {
		return err
	}
	if err := l.Store.DeleteLogins(ctx, userID); err != nil {
		return err
	}
	if err := l.MFA.Erase(ctx, userID); err != nil {
		return err
	}
	return l.Store.ResumeUser(ctx, userID)
}
