package api_test

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

func TestDirectory(t *testing.T) {
	h := newHarness(t)
	h.authz.grant(admin, api.PermCreate, api.PermDelete, api.PermForceDelete)
	elodie := h.create(member.Input{FirstName: "Élodie", LastName: "Martin", PersonalEmail: "e@perso.fr"})
	paul := h.create(member.Input{FirstName: "Paul", LastName: "Martin"})
	gone := h.create(member.Input{FirstName: "Gone", LastName: "Martin"})
	erased := h.create(member.Input{FirstName: "Erased", LastName: "Martin"})
	h.expect(h.req(http.MethodDelete, "/v1/members/"+gone.ID, admin, nil), http.StatusOK, nil)
	h.expect(h.req(http.MethodDelete, "/v1/members/"+erased.ID+"?force=true", admin, nil), http.StatusOK, nil)

	// Any user may search, without any grant; only public fields are returned.
	w := h.req(http.MethodGet, "/v1/members/directory?q=martin&limit=1", "nobody", nil)
	if strings.Contains(w.Body.String(), "email") || strings.Contains(w.Body.String(), "first_name") {
		t.Fatalf("private fields leaked: %s", w.Body)
	}
	var p page[member.Entry]
	h.expect(w, http.StatusOK, &p)
	if len(p.Items) != 1 || p.NextCursor == "" {
		t.Fatalf("first page: %+v", p)
	}
	var rest page[member.Entry]
	h.expect(h.req(http.MethodGet, "/v1/members/directory?q=martin&cursor="+p.NextCursor, "nobody", nil), http.StatusOK, &rest)
	if len(rest.Items) != 1 || rest.NextCursor != "" {
		t.Fatalf("second page: %+v", rest)
	}
	if got := []string{p.Items[0].ID, rest.Items[0].ID}; !slices.Contains(got, elodie.ID) || !slices.Contains(got, paul.ID) {
		t.Fatalf("deleted or erased member listed: %v", got)
	}
	h.expect(h.req(http.MethodGet, "/v1/members/directory?q=elo", "nobody", nil), http.StatusOK, &p)
	if len(p.Items) != 1 || p.Items[0].DisplayName != "Élodie Martin" {
		t.Fatalf("search: %+v", p)
	}

	// IDs resolve names; deleted members are left out.
	ids := elodie.ID + ",%20" + gone.ID + "," + elodie.ID + ",,"
	h.expect(h.req(http.MethodGet, "/v1/members/directory?ids="+ids+"&limit=500", "nobody", nil), http.StatusOK, &p)
	if len(p.Items) != 1 || p.Items[0].ID != elodie.ID {
		t.Fatalf("ids: %+v", p)
	}
	many := make([]string, member.MaxDirectoryIDs+1)
	for i := range many {
		many[i] = strconv.Itoa(i)
	}
	h.expect(h.req(http.MethodGet, "/v1/members/directory?ids="+strings.Join(many, ","), "nobody", nil), http.StatusUnprocessableEntity, nil)
	h.expect(h.req(http.MethodGet, "/v1/members/directory?limit=0", "nobody", nil), http.StatusBadRequest, nil)
	h.expect(h.req(http.MethodGet, "/v1/members/directory?q="+strings.Repeat("a", 200), "nobody", nil), http.StatusUnprocessableEntity, nil)
	h.expect(h.req(http.MethodGet, "/v1/members/directory", "", nil), http.StatusUnauthorized, nil)

	// API keys need members.member.read.
	key := []string{"X-Test-Kind", string(principal.KindAPIKey)}
	h.expect(h.req(http.MethodGet, "/v1/members/directory", "key", nil, key...), http.StatusForbidden, nil)
	h.authz.grant("key", api.PermRead)
	h.expect(h.req(http.MethodGet, "/v1/members/directory", "key", nil, key...), http.StatusOK, &p)
	if len(p.Items) != 2 {
		t.Fatalf("key listing: %+v", p)
	}
}
