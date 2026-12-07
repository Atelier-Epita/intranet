package consumer

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// Erasure revokes the API keys, removes the role assignments and deletes the login history and
// the second factors of an erased user.
type Erasure struct {
	Keys interface {
		RevokeOwner(ctx context.Context, owner principal.OwnerKind, ownerID string) error
	}
	Roles interface {
		RemoveSubject(ctx context.Context, kind model.SubjectKind, id string) error
	}
	Logins interface {
		DeleteLogins(ctx context.Context, userID string) error
	}
	MFA interface {
		Erase(ctx context.Context, userID string) error
	}
}

// Erase implements Eraser. It is idempotent.
func (e Erasure) Erase(ctx context.Context, userID string) error {
	if err := e.Keys.RevokeOwner(ctx, principal.OwnerUser, userID); err != nil {
		return err
	}
	if err := e.Roles.RemoveSubject(ctx, model.SubjectUser, userID); err != nil {
		return err
	}
	if err := e.Logins.DeleteLogins(ctx, userID); err != nil {
		return err
	}
	return e.MFA.Erase(ctx, userID)
}
