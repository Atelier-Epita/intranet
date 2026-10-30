package api_test

import (
    "net/http"
    "testing"

    "github.com/Atelier-Epita/intranet/services/members/internal/api"
    "github.com/Atelier-Epita/intranet/services/members/internal/member"
)

func TestBlamesPermissionAndValidation(t *testing.T) {
    h := newHarness(t)
    h.authz.grant(admin, api.PermCreate, api.PermRead, api.PermBlameManage)
    m := h.create(member.Input{FirstName: "Alex", LastName: "Staff"})
    uri := "/v1/members/" + m.ID + "/blames"
    var got member.View
    h.expect(h.req(http.MethodPost, uri, m.ID, map[string]int{"delta": 1}), http.StatusForbidden, nil)
    h.authz.grant("staff", api.PermUpdate, api.PermRead)
    h.expect(h.req(http.MethodPost, uri, "staff", map[string]int{"delta": 1}), http.StatusForbidden, nil)
    h.expect(h.req(http.MethodPost, uri, admin, map[string]int{"delta": 0}), http.StatusUnprocessableEntity, nil)
    h.expect(h.req(http.MethodPost, uri, admin, map[string]int{"delta": 2}), http.StatusUnprocessableEntity, nil)
    h.expect(h.req(http.MethodPost, uri, admin, map[string]int{"delta": 1}), http.StatusOK, &got)
    if got.BlameCount != 1 { t.Fatalf("increment: %d", got.BlameCount) }
    h.expect(h.req(http.MethodPost, uri, admin, map[string]int{"delta": -1}), http.StatusOK, &got)
    if got.BlameCount != 0 { t.Fatalf("decrement: %d", got.BlameCount) }
    h.expect(h.req(http.MethodPost, uri, admin, map[string]int{"delta": -1}), http.StatusUnprocessableEntity, nil)
    h.expect(h.req(http.MethodGet, "/v1/members/"+m.ID, "staff", nil), http.StatusOK, &got)
    if got.BlameCount != 0 { t.Fatalf("visible counter: %+v", got) }
}
