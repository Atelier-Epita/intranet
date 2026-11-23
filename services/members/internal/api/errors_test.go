package api_test

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

func TestListErrors(t *testing.T) {
	h := newHarness(t)
	h.authz.grant(admin, api.PermCreate, api.PermValidate)
	jean := h.create(member.Input{FirstName: "Jean", LastName: "Bart"})

	lists := []string{"/statuses", "/training-types", "/trainings/expiring", "/provisionings",
		"/" + jean.ID + "/terms", "/" + jean.ID + "/mandates", "/" + jean.ID + "/trainings", "/" + jean.ID + "/history"}
	for _, path := range lists {
		t.Run("bad limit "+path, func(t *testing.T) {
			h.expect(h.req(http.MethodGet, "/v1/members"+path+"?limit=0", admin, nil), http.StatusBadRequest, nil)
		})
	}
	for _, sub := range []string{"terms", "mandates", "trainings", "history"} {
		t.Run(sub, func(t *testing.T) {
			h.expect(h.req(http.MethodGet, "/v1/members/"+jean.ID+"/"+sub, "u2", nil), http.StatusForbidden, nil)
			h.expect(h.req(http.MethodGet, "/v1/members/nope/"+sub, admin, nil), http.StatusNotFound, nil)
		})
	}

	key := []string{"X-Test-Kind", string(principal.KindAPIKey)}
	h.expect(h.req(http.MethodGet, "/v1/members/me/export", "key", nil, key...), http.StatusForbidden, nil)
	h.expect(h.req(http.MethodPut, "/v1/members/"+jean.ID+"/mandates/m1", admin, map[string]string{}), http.StatusUnprocessableEntity, nil)
	h.expect(h.req(http.MethodPatch, "/v1/members/statuses/s1", admin, []byte("{")), http.StatusBadRequest, nil)
	h.expect(h.req(http.MethodPut, "/v1/members/training-types/t1", admin, []byte("{")), http.StatusBadRequest, nil)
	h.expect(h.req(http.MethodPost, "/v1/members/"+jean.ID+"/trainings", admin, []byte("{")), http.StatusBadRequest, nil)
	h.expect(h.req(http.MethodDelete, "/v1/members/statuses/s1", "u2", nil), http.StatusForbidden, nil)
}
