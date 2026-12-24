package api

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
)

func TestSortedProjects(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant("ada", PermCreate, authzclient.Scope{All: true})
	for _, name := range []string{"bras", "Âme", "Robot"} {
		x.create("ada", name)
	}
	testkit.CheckSorts(t, x.API, "ada", "/v1/projects?mine=true", project.Sorts)
}
