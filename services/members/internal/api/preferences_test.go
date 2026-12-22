package api_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/history"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

// TestPreferences: members keep the language and theme of the web app on their own profile.
func TestPreferences(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate, api.PermRead)
	jean := h.create(member.Input{FirstName: "Jean", LastName: "Dupont"})
	path := "/v1/members/" + jean.ID

	var v member.View
	h.Expect(h.Call(http.MethodGet, "/v1/members/me", jean.ID, nil), http.StatusOK, &v)
	if v.Theme != "" || v.Locale != "fr" {
		t.Fatalf("defaults: %+v", v)
	}
	h.Expect(h.Call(http.MethodPatch, path, jean.ID, map[string]string{"theme": "dark", "locale": "en"}), http.StatusOK, &v)
	if v.Theme != "dark" || v.Locale != "en" {
		t.Fatalf("update: %+v", v)
	}
	h.Expect(h.Call(http.MethodPatch, path, jean.ID, map[string]string{"theme": "sepia"}), http.StatusUnprocessableEntity, nil)

	v = member.View{}
	h.Expect(h.Call(http.MethodGet, "/v1/members/me", jean.ID, nil), http.StatusOK, &v)
	if v.Theme != "dark" || v.Locale != "en" {
		t.Fatalf("saved: %+v", v)
	}

	// Others do not see the theme, nor change it without members.member.update.
	v = member.View{}
	h.Expect(h.Call(http.MethodGet, path, admin, nil), http.StatusOK, &v)
	if v.Theme != "" {
		t.Fatalf("theme shown to others: %+v", v)
	}
	h.Expect(h.Call(http.MethodPatch, path, admin, map[string]string{"theme": "light"}), http.StatusForbidden, nil)

	var entries page[history.Entry]
	h.Expect(h.Call(http.MethodGet, path+"/history", jean.ID, nil), http.StatusOK, &entries)
	if slices.ContainsFunc(entries.Items, func(e history.Entry) bool { return e.Kind == "profile_updated" }) {
		t.Fatalf("preferences in the history: %+v", entries.Items)
	}
}
