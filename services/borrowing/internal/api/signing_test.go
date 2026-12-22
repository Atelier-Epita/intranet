package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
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
	x.env.Upstream.CloseEnvelope(sh.Signing.EnvelopeID, clients.EnvelopeCompleted)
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

	var s sheet.Session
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
