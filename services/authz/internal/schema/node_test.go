package schema

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
)

func TestResolveNode(t *testing.T) {
	read, _ := catalog.Get("projects.file.read")
	issue, _ := catalog.Get("inventory.issue.handle")
	cases := []struct {
		p       catalog.Permission
		target  string
		parents []string
		want    Target
	}{
		{issue, "atl:settings:*:organization/main", nil, Target{Level: LevelOrganization}},
		{issue, "atl:inventory:paris:issue/*", nil, Target{Level: LevelSite, Site: "paris"}},
		{read, "atl:projects:paris:project/p1", nil, Target{Level: LevelProject, Site: "paris", Project: "p1"}},
		{issue, "atl:inventory:*:issue/i1", []string{"atl:settings:paris:site/paris", "atl:projects:paris:project/p1"},
			Target{Level: LevelResource, Site: "paris", Project: "p1", ID: "i1"}},
		{read, "atl:projects:paris:project/p1/file/f1", nil, Target{Level: LevelResource, Site: "paris", Project: "p1", ID: "f1"}},
	}
	for _, c := range cases {
		got, err := ResolveNode(c.p, c.target, c.parents, "paris")
		if err != nil || got != c.want {
			t.Errorf("%s: %+v %v, want %+v", c.target, got, err, c.want)
		}
	}
	if _, err := ResolveNode(issue, "bad", nil, ""); err == nil {
		t.Fatal("bad target accepted")
	}
}

func TestCovers(t *testing.T) {
	org, site := Target{Level: LevelOrganization}, Target{Level: LevelSite, Site: "paris"}
	proj := Target{Level: LevelProject, Site: "paris", Project: "p1"}
	res := Target{Level: LevelResource, Site: "paris", Project: "p1", ID: "r1"}
	cases := []struct {
		g, t Target
		want bool
	}{
		{org, res, true}, {site, org, false}, {site, proj, true}, {site, Target{Level: LevelSite, Site: "lyon"}, false},
		{proj, res, true}, {proj, site, false}, {res, res, true}, {res, proj, false}, {Target{}, res, false},
	}
	for i, c := range cases {
		if got := c.g.Covers(c.t); got != c.want {
			t.Errorf("case %d: %v", i, got)
		}
	}
}
