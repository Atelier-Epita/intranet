package authorizer

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

func (d *fakeDir) RolesGranting(_ context.Context, perm string) ([]model.Role, error) {
	var out []model.Role
	for _, r := range d.roles {
		for _, g := range r.Grants {
			if slices.Contains(catalog.Covering(perm), g.Permission) {
				out = append(out, r)
				break
			}
		}
	}
	return out, d.err
}

func (d *fakeDir) RoleUserIDs(_ context.Context, roleIDs []string) ([]string, error) {
	var out []string
	for subject, roles := range d.assign {
		for _, r := range roles {
			if slices.Contains(roleIDs, r) && subject[0] == 'u' {
				out = append(out, subject)
			}
		}
	}
	return out, d.rerr
}

func TestSubjects(t *testing.T) {
	d, _, a := fixture()
	d.roles["site"] = model.Role{ID: "site", Name: "Lyon", Grants: []model.Grant{
		grant("inventory.issue.handle", "atl:inventory:lyon:issue/*"),
	}}
	d.roles["org"] = model.Role{ID: "org", Name: "Org", Grants: []model.Grant{
		grant("inventory.issue.handle", "atl:inventory:*:issue/*"), grant("inventory.issue.handle", "bad"),
	}}
	d.roles["one"] = model.Role{ID: "one", Name: "One", Grants: []model.Grant{grant("inventory.issue.handle", "atl:inventory:paris:issue/i9")}}
	d.roles["proj"] = model.Role{ID: "proj", Name: "Resp", Scope: model.ScopeProject, ProjectID: "p1", Grants: []model.Grant{
		grant("projects.file.read", "atl:projects:paris:project/p1/*"),
	}}
	d.roles["def"] = model.Role{ID: "def", Name: "Membre", Grants: []model.Grant{grant("projects.file.read", "atl:projects:*:file/*")}}
	d.assign = map[string][]string{
		"u1": {"site"}, "u2": {"org", "site"}, "u3": {"one"}, "u4": {"proj"}, "k1": {"org"},
	}
	ctx := context.Background()
	cases := []struct {
		perm, target string
		parents      []string
		want         []string
		def          bool
	}{
		{"inventory.issue.handle", "atl:inventory:paris:issue/i1", []string{"atl:settings:paris:site/paris"}, []string{"u2"}, false},
		{"inventory.issue.handle", "atl:inventory:lyon:issue/*", nil, []string{"u1", "u2"}, false},
		{"inventory.issue.handle", "atl:inventory:paris:issue/i9", nil, []string{"u2", "u3"}, false},
		{"inventory.issue.handle", "atl:settings:*:organization/main", nil, []string{"u2"}, false},
		{"projects.file.read", "atl:projects:paris:project/p1", nil, []string{"u4"}, true},
		{"projects.file.read", "atl:projects:paris:project/p2", nil, nil, true},
	}
	for _, c := range cases {
		h, err := a.Subjects(ctx, c.perm, c.target, c.parents)
		if err != nil || !slices.Equal(h.UserIDs, c.want) || h.DefaultRole != c.def {
			t.Errorf("%s on %s: %+v %v, want %v", c.perm, c.target, h, err, c.want)
		}
	}
	if _, err := a.Subjects(ctx, "x.y.z", "atl:x:*:y/*", nil); !errors.Is(err, ErrUnknownPermission) {
		t.Fatalf("unknown: %v", err)
	}
	if _, err := a.Subjects(ctx, "inventory.issue.handle", "garbage", nil); err == nil {
		t.Fatal("bad target accepted")
	}
	d.rerr = errors.New("down")
	if _, err := a.Subjects(ctx, "inventory.issue.handle", "atl:inventory:lyon:issue/*", nil); err == nil {
		t.Fatal("members error ignored")
	}
	d.err = errors.New("down")
	if _, err := a.Subjects(ctx, "inventory.issue.handle", "atl:inventory:lyon:issue/*", nil); err == nil {
		t.Fatal("roles error ignored")
	}
}
