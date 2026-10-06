package authorizer

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

func TestRoles(t *testing.T) {
	d, _, a := fixture()
	d.roles["proj"] = model.Role{ID: "proj", Name: "Équipe", Scope: model.ScopeProject, ProjectID: "p1"}
	d.roles["lab"] = model.Role{ID: "lab", Name: "Lab", Scope: model.ScopeGlobal}
	d.assign["u1"] = []string{"lab", "proj", "deleted", "lab"}
	d.assign["k2"] = []string{"proj"}
	ctx := context.Background()
	cases := []struct {
		p       principal.Principal
		global  []string
		project []string
	}{
		// Users get their assignments plus the default role.
		{principal.Principal{ID: "u1", Kind: principal.KindUser}, []string{"def", "lab"}, []string{"proj"}},
		{principal.Principal{ID: "u9", Kind: principal.KindUser}, []string{"def"}, nil},
		// API keys only report their own roles, not their owner's.
		{principal.Principal{ID: "k1", Kind: principal.KindAPIKey}, []string{"lab"}, nil},
		{principal.Principal{ID: "k2", Kind: principal.KindAPIKey}, nil, []string{"proj"}},
		{principal.Principal{ID: "old", Kind: principal.KindAPIKey}, nil, nil},
		{principal.Principal{ID: "missing", Kind: principal.KindAPIKey}, nil, nil},
		{principal.Principal{ID: "events", Kind: principal.KindService}, nil, nil},
		{principal.Principal{Kind: principal.KindAnonymous}, nil, nil},
	}
	for _, c := range cases {
		g, p, err := a.Roles(ctx, c.p)
		if err != nil || !slices.Equal(g, c.global) || !slices.Equal(p, c.project) {
			t.Errorf("%+v: %v %v %v", c.p, g, p, err)
		}
	}
	user := principal.Principal{ID: "u1", Kind: principal.KindUser}
	d.rerr = errors.New("down")
	if _, _, err := a.Roles(ctx, user); err == nil {
		t.Fatal("roles error must surface")
	}
	d.rerr, d.err = nil, errors.New("down")
	if _, _, err := a.Roles(ctx, user); err == nil {
		t.Fatal("assignments error must surface")
	}
}

func TestRolesDefaultRoleError(t *testing.T) {
	d, _, a := fixture()
	d.assign["u1"] = nil
	failing := &failingDefault{fakeDir: d}
	a.dir = failing
	if _, _, err := a.Roles(context.Background(), principal.Principal{ID: "u1", Kind: principal.KindUser}); err == nil {
		t.Fatal("default role error must surface")
	}
}

// failingDefault fails only the default role lookup.
type failingDefault struct{ *fakeDir }

func (f *failingDefault) RoleByName(context.Context, string, string) (model.Role, bool, error) {
	return model.Role{}, false, errors.New("down")
}
