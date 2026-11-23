package testenv

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func TestNew(t *testing.T) {
	e := New(t, "")
	ctx := context.Background()
	if err := e.Permify.Ping(ctx); err != nil {
		t.Fatalf("permify: %v", err)
	}
	if roles, err := e.Store.AllRoles(ctx); err != nil || len(roles) != 0 {
		t.Fatalf("fresh store: %v %v", roles, err)
	}
}

func TestPrincipals(t *testing.T) {
	for _, tc := range []struct {
		ctx  context.Context
		id   string
		kind principal.Kind
	}{
		{As("k1", principal.KindAPIKey), "k1", principal.KindAPIKey},
		{Admin(), "admin", principal.KindUser},
	} {
		if p := principal.FromContext(tc.ctx); p.ID != tc.id || p.Kind != tc.kind {
			t.Errorf("principal: %+v, want %s/%s", p, tc.id, tc.kind)
		}
	}
}
