package api_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

func TestSortedMembers(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate, api.PermRead)
	for _, first := range []string{"zoé", "Élodie", "Adam", "emma"} {
		h.create(member.Input{FirstName: first, LastName: "Test", SiteIDs: []string{"paris"}})
	}
	var p page[member.View]
	h.Expect(h.Call(http.MethodGet, "/v1/members?sort=name", admin, nil), http.StatusOK, &p)
	var names []string
	for _, v := range p.Items {
		names = append(names, v.FirstName)
	}
	if want := []string{"Adam", "Élodie", "emma", "zoé"}; !slices.Equal(names, want) {
		t.Errorf("by name: %v, want %v", names, want)
	}
	testkit.CheckSorts(t, h.API, admin, "/v1/members", member.Sorts)
}
