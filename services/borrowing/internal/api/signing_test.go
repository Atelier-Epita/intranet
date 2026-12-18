package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

// submitSigned sends sheet id for signature as user, signs it and refreshes it: it is then
// pending approval.
func (x *harness) submitSigned(user, id string) sheet.View {
	x.t.Helper()
	path := "/v1/borrowing/sheets/" + id
	var v sheet.View
	x.expect(x.call(http.MethodPost, path+"/submit", user, nil), http.StatusOK, &v)
	if v.Status != sheet.StatusSigning || v.Signing == nil {
		x.t.Fatalf("submit %+v", v)
	}
	sh, _ := x.env.Sheets.Load(testenv.As(admin), id)
	x.env.Upstream.CloseEnvelope(sh.Signing.EnvelopeID, clients.EnvelopeCompleted)
	x.expect(x.call(http.MethodPost, path+"/signing/refresh", user, nil), http.StatusOK, &v)
	if v.Status != sheet.StatusPending || v.Signature == nil || v.Signature.FileID == "" {
		x.t.Fatalf("signed %+v", v)
	}
	return v
}

func TestSigningEndpoints(t *testing.T) {
	x := newHarness(t)
	v := x.createSheet(admin, x.env.MemberInput(x.env.Items(1)...))
	path := "/v1/borrowing/sheets/" + v.ID
	x.expect(x.call(http.MethodGet, path+"/signing", admin, nil), http.StatusConflict, nil)
	x.expect(x.call(http.MethodDelete, path+"/signing", admin, nil), http.StatusConflict, nil)
	x.expect(x.call(http.MethodPost, path+"/submit", testenv.Other, nil), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodPost, path+"/submit", admin, nil), http.StatusOK, &v)

	var s sheet.Session
	x.expect(x.call(http.MethodGet, path+"/signing", testenv.Other, nil), http.StatusForbidden, nil)
	w := x.call(http.MethodGet, path+"/signing", testenv.Member, nil)
	x.expect(w, http.StatusOK, &s)
	if s.Token == "" || s.SigningURL == "" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("session %+v %v", s, w.Header())
	}
	x.expect(x.call(http.MethodPost, path+"/signing/refresh", testenv.Member, nil), http.StatusOK, &v)
	if v.Status != sheet.StatusSigning {
		t.Fatalf("refresh pending %s", v.Status)
	}
	var draft sheet.View
	x.expect(x.call(http.MethodDelete, path+"/signing", testenv.Member, nil), http.StatusOK, &draft)
	if draft.Status != sheet.StatusDraft || draft.Signing != nil {
		t.Fatalf("withdraw %+v", draft)
	}
	x.expect(x.call(http.MethodPatch, path, testenv.Member, map[string]string{"purpose": "expo"}), http.StatusOK, nil)
	x.submitSigned(testenv.Member, v.ID)
	x.expect(x.call(http.MethodGet, "/v1/borrowing/sheets/nope/signing", admin, nil), http.StatusNotFound, nil)
}
