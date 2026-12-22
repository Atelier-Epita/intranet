package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

// TestNothingDisclosedWithoutAudit refuses the sensitive reads that cannot be audited.
func TestNothingDisclosedWithoutAudit(t *testing.T) {
	x := newAPI(t)
	person := "/v1/borrowing/persons/" + x.createPerson().ID
	x.createSheet(admin, x.env.MemberInput())
	restore := x.env.RefuseWrites(t, "outbox")
	for _, path := range []string{person + "/identity", person + "/photo", "/v1/borrowing/sheets/export.csv"} {
		w := x.Call(http.MethodGet, path, admin+"!+", nil)
		x.Expect(w, http.StatusServiceUnavailable, nil)
		if b := w.Body.String(); strings.Contains(b, "1999-04-01") || strings.Contains(b, "JFIF") || strings.Contains(b, "Ada") {
			t.Errorf("%s disclosed %q", path, b)
		}
	}
	ct, body := form(nil, "image", testenv.JPEG)
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/identity/extract", admin, body, "Content-Type", ct), http.StatusServiceUnavailable, nil)
	if _, called := x.env.Upstream.Token("vision"); called {
		t.Error("identity document sent to vision without audit")
	}
	restore()
	x.Expect(x.Call(http.MethodGet, person+"/identity", admin+"+", nil), http.StatusOK, nil)
}

// TestDatabaseOutage answers 503 on every route using the database.
func TestDatabaseOutage(t *testing.T) {
	x := newAPI(t)
	person := "/v1/borrowing/persons/" + x.createPerson().ID
	sheet := "/v1/borrowing/sheets/" + x.createSheet(admin, x.env.MemberInput()).ID
	_ = x.env.Store.Client.Disconnect(context.Background())
	for _, r := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/v1/borrowing/persons", nil},
		{http.MethodPost, "/v1/borrowing/persons", testenv.PersonInput()},
		{http.MethodGet, person, nil},
		{http.MethodPatch, person, map[string]string{}},
		{http.MethodGet, person + "/photo", nil},
		{http.MethodGet, "/v1/borrowing/sheets", nil},
		{http.MethodGet, "/v1/borrowing/sheets/export.csv", nil},
		{http.MethodPost, "/v1/borrowing/sheets", x.env.MemberInput()},
		{http.MethodGet, sheet, nil},
		{http.MethodPost, sheet + "/approve", nil},
		{http.MethodPost, sheet + "/signing/refresh", nil},
	} {
		if w := x.Call(r.method, r.path, admin+"!+", r.body); w.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s: %d %s", r.method, r.path, w.Code, w.Body)
		}
	}
}
