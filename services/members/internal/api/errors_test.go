package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

func TestListErrors(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate, api.PermValidate)
	jean := h.create(member.Input{FirstName: "Jean", LastName: "Bart"})

	lists := []string{"/statuses", "/training-types", "/trainings/expiring", "/provisionings",
		"/" + jean.ID + "/terms", "/" + jean.ID + "/mandates", "/" + jean.ID + "/trainings", "/" + jean.ID + "/history"}
	for _, path := range lists {
		t.Run("bad limit "+path, func(t *testing.T) {
			h.Expect(h.Call(http.MethodGet, "/v1/members"+path+"?limit=0", admin, nil), http.StatusBadRequest, nil)
		})
	}
	for _, sub := range []string{"terms", "mandates", "trainings", "history"} {
		t.Run(sub, func(t *testing.T) {
			h.Expect(h.Call(http.MethodGet, "/v1/members/"+jean.ID+"/"+sub, "u2", nil), http.StatusForbidden, nil)
			h.Expect(h.Call(http.MethodGet, "/v1/members/nope/"+sub, admin, nil), http.StatusNotFound, nil)
		})
	}

	h.Expect(h.Call(http.MethodGet, "/v1/members/me/export", "key:p1", nil), http.StatusForbidden, nil)
	h.Expect(h.Call(http.MethodPut, "/v1/members/"+jean.ID+"/mandates/m1", admin, map[string]string{}), http.StatusUnprocessableEntity, nil)
	h.Expect(h.Call(http.MethodPatch, "/v1/members/statuses/s1", admin, strings.NewReader("{")), http.StatusBadRequest, nil)
	h.Expect(h.Call(http.MethodPut, "/v1/members/training-types/t1", admin, strings.NewReader("{")), http.StatusBadRequest, nil)
	h.Expect(h.Call(http.MethodPost, "/v1/members/"+jean.ID+"/trainings", admin, strings.NewReader("{")), http.StatusBadRequest, nil)
	h.Expect(h.Call(http.MethodDelete, "/v1/members/statuses/s1", "u2", nil), http.StatusForbidden, nil)
}
