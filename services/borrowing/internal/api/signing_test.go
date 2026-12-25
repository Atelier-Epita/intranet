package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

// submitSigned sends sheet id for signature as user, signs it and refreshes it: it is then
// pending approval.
func (x *testAPI) submitSigned(user, id string) sheet.View {
	x.t.Helper()
	path := "/v1/borrowing/sheets/" + id
	var v sheet.View
	x.Expect(x.Call(http.MethodPost, path+"/submit", user, nil), http.StatusOK, &v)
	if v.Status != sheet.StatusSigning || v.Signing == nil {
		x.t.Fatalf("submit %+v", v)
	}
	sh, _ := x.env.Sheets.Load(testkit.As(admin), id)
	x.env.Upstream.CloseEnvelope(sh.Signing.EnvelopeID, signing.StatusCompleted)
	x.Expect(x.Call(http.MethodPost, path+"/signing/refresh", user, nil), http.StatusOK, &v)
	if v.Status != sheet.StatusPending || v.Signature == nil || v.Signature.FileID == "" {
		x.t.Fatalf("signed %+v", v)
	}
	return v
}

func TestSigningEndpoints(t *testing.T) {
	x := newAPI(t)
	v := x.createSheet(admin, x.env.MemberInput(x.env.Items(1)...))
	path := "/v1/borrowing/sheets/" + v.ID
	x.Expect(x.Call(http.MethodGet, path+"/signing", admin, nil), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodDelete, path+"/signing", admin, nil), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodPost, path+"/submit", testenv.Other, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, path+"/submit", admin, nil), http.StatusOK, &v)

	var s signing.Session
	x.Expect(x.Call(http.MethodGet, path+"/signing", testenv.Other, nil), http.StatusForbidden, nil)
	w := x.Call(http.MethodGet, path+"/signing", testenv.Member, nil)
	x.Expect(w, http.StatusOK, &s)
	if s.Token == "" || s.SigningURL == "" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("session %+v %v", s, w.Header())
	}
	x.Expect(x.Call(http.MethodPost, path+"/signing/refresh", testenv.Member, nil), http.StatusOK, &v)
	if v.Status != sheet.StatusSigning {
		t.Fatalf("refresh pending %s", v.Status)
	}
	var draft sheet.View
	x.Expect(x.Call(http.MethodDelete, path+"/signing", testenv.Member, nil), http.StatusOK, &draft)
	if draft.Status != sheet.StatusDraft || draft.Signing != nil {
		t.Fatalf("withdraw %+v", draft)
	}
	x.Expect(x.Call(http.MethodPatch, path, testenv.Member, map[string]string{"purpose": "expo"}), http.StatusOK, nil)
	x.submitSigned(testenv.Member, v.ID)
	x.Expect(x.Call(http.MethodGet, "/v1/borrowing/sheets/nope/signing", admin, nil), http.StatusNotFound, nil)
}

// TestSessionOfSomebodyElse refuses the signing session of a member to the creator of their sheet, unless
// they run the counter.
func TestSessionOfSomebodyElse(t *testing.T) {
	x := newAPI(t)
	const creator = "00000000-0000-4000-8000-000000000004"
	for _, p := range []string{PermCreate, PermPersonManage} {
		x.authz.Grant(creator, p, authzclient.Scope{Sites: []string{testenv.Site}})
	}
	v := x.createSheet(creator, x.env.MemberInput(x.env.Items(1)...))
	session := "/v1/borrowing/sheets/" + v.ID + "/signing"
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/sheets/"+v.ID+"/submit", creator, nil), http.StatusOK, nil)
	w := x.Call(http.MethodGet, session, creator, nil)
	x.Expect(w, http.StatusForbidden, nil)
	if strings.Contains(w.Body.String(), "tok-") {
		t.Fatal("token disclosed")
	}
	x.Expect(x.Call(http.MethodGet, session, testenv.Member, nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodGet, session, admin, nil), http.StatusOK, nil)

	ext := x.createSheet(creator, x.env.ExternalInput(x.env.Person(t).ID, x.env.Items(1)...))
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/sheets/"+ext.ID+"/submit", creator, nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/borrowing/sheets/"+ext.ID+"/signing", creator, nil), http.StatusOK, nil)
}
