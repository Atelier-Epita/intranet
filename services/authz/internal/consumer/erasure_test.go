package consumer

import (
	"context"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

type step func(context.Context) error

func (f step) RevokeOwner(ctx context.Context, _ principal.OwnerKind, _ string) error { return f(ctx) }
func (f step) RemoveSubject(ctx context.Context, _ model.SubjectKind, _ string) error { return f(ctx) }
func (f step) DeleteLogins(ctx context.Context, _ string) error                       { return f(ctx) }
func (f step) Erase(ctx context.Context, _ string) error                              { return f(ctx) }

func TestErasureStopsAtFirstFailure(t *testing.T) {
	boom := errors.New("boom")
	ok := step(func(context.Context) error { return nil })
	bad := step(func(context.Context) error { return boom })
	for name, e := range map[string]Erasure{
		"keys":   {Keys: bad, Roles: ok, Logins: ok, MFA: ok},
		"roles":  {Keys: ok, Roles: bad, Logins: ok, MFA: ok},
		"logins": {Keys: ok, Roles: ok, Logins: bad, MFA: ok},
		"mfa":    {Keys: ok, Roles: ok, Logins: ok, MFA: bad},
	} {
		if err := e.Erase(context.Background(), "u1"); !errors.Is(err, boom) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := (Erasure{Keys: ok, Roles: ok, Logins: ok, MFA: ok}).Erase(context.Background(), "u1"); err != nil {
		t.Fatal(err)
	}
}
