package api

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
)

const (
	me    = "00000000-0000-4000-8000-0000000000b2"
	other = "00000000-0000-4000-8000-0000000000c3"
)

// TestOwnRecords: users read the records of their own actions without audit.record.read, which stays
// needed for the log, and no record names someone else.
func TestOwnRecords(t *testing.T) {
	st := &fakeStore{recs: []audit.Record{{ID: "3", Action: "members.member.update", Resource: "atl:members:*:member/" + other,
		ActorID: me, ActorKind: principal.KindUser, IP: "192.0.2.1", Refs: map[string]string{"member": other}}}}
	a := testkit.NewAPI(t, func(r gin.IRouter) { (&Handler{Store: st, Authz: testkit.NewAuthz()}).Register(r) })
	got := a.Own("/v1/audit/me/records", me)
	if st.own != me || len(got) != 1 {
		t.Fatalf("records of %q: %s", st.own, got)
	}
	if s := string(got[0]); strings.Contains(s, other) || !strings.Contains(s, `"atl:members:*:member/*"`) || !strings.Contains(s, "192.0.2.1") {
		t.Errorf("record %s", s)
	}
	a.Expect(a.Call(http.MethodGet, "/v1/audit/records", me, nil), http.StatusForbidden, nil)
	a.Expect(a.Call(http.MethodGet, "/v1/audit/records/3", me, nil), http.StatusForbidden, nil)
	a.Expect(a.Call(http.MethodGet, "/v1/audit/me/records?cursor="+pagination.Cursor{ID: "2"}.Encode(), me, nil), http.StatusOK, nil)
	if st.filter.Before != "2" {
		t.Errorf("cursor not applied: %+v", st.filter)
	}
	st.err = errors.New("down")
	a.Expect(a.Call(http.MethodGet, "/v1/audit/me/records", me, nil), http.StatusServiceUnavailable, nil)
}

func TestOwnResource(t *testing.T) {
	for in, want := range map[string]string{
		"atl:members:*:member/" + me:                         "atl:members:*:member/" + me,
		"atl:members:*:member/" + other + "/training/01J":    "atl:members:*:member/*/training/01J",
		"atl:events:*:calendar_token/" + other:               "atl:events:*:calendar_token/*",
		"atl:discord:*:link/" + strings.ToUpper(other):       "atl:discord:*:link/*",
		"atl:borrowing:*:person/01JAAAAAAAAAAAAAAAAAAAAAAA":  "atl:borrowing:*:person/*",
		"atl:finance:*:customer/01JAAAAAAAAAAAAAAAAAAAAAAA":  "atl:finance:*:customer/*",
		"atl:shortlinks:*:link/AbC_12":                       "atl:shortlinks:*:link/AbC_12",
		"atl:inventory:paris:item/01JAAAAAAAAAAAAAAAAAAAAAA": "atl:inventory:paris:item/01JAAAAAAAAAAAAAAAAAAAAAA",
		"Jean Dupont": "", "": "",
	} {
		if got := ownResource(in, me); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}
