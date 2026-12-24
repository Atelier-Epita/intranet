package api

import (
	"net/http"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// sign completes the last signature request and applies it to the document at path.
func (x *harness) sign(path string) map[string]any {
	x.t.Helper()
	env, _ := x.env.Signatures.Last()
	x.env.Signatures.Close(env.ID, signing.StatusCompleted)
	return x.do(http.MethodPost, path+"/signature/refresh", treasurer, nil, http.StatusOK)
}

func TestQuoteSignatureAPI(t *testing.T) {
	x := newHarness(t)
	q := x.do(http.MethodPost, "/v1/finance/quotes", treasurer, map[string]any{"site_id": "paris", "project_id": project,
		"customer_id": x.customer(), "lines": lines(), "valid_until": "2026-12-01"}, http.StatusCreated)
	base := "/v1/finance/quotes/" + q["id"].(string)
	q = x.do(http.MethodPost, base+"/status", treasurer, map[string]any{"status": "sent"}, http.StatusOK)
	expectCaps(t, "sent", caps(t, q), map[string]bool{"request_signature": true, "sign": false, "convert": false})
	x.do(http.MethodPost, base+"/status", treasurer, map[string]any{"status": "signed"}, http.StatusConflict)
	x.do(http.MethodGet, base+"/signature", treasurer, nil, http.StatusConflict)
	x.do(http.MethodPost, base+"/signature", member, nil, http.StatusForbidden)
	x.do(http.MethodPost, base+"/signature", treasurer, map[string]any{"customer_name": strings.Repeat("a", 121)}, http.StatusUnprocessableEntity)
	q = x.do(http.MethodPost, base+"/signature", treasurer, map[string]any{"customer_name": "Ada"}, http.StatusOK)
	expectCaps(t, "requested", caps(t, q), map[string]bool{"request_signature": false, "sign": true})
	x.do(http.MethodGet, base+"/signature", member, nil, http.StatusForbidden)
	var st esign.Status
	w := x.Call(http.MethodGet, base+"/signature", treasurer, nil)
	x.Expect(w, http.StatusOK, &st)
	if len(st.Signers) != 1 || st.Signers[0].Session == nil || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status %+v", st)
	}
	x.do(http.MethodDelete, base+"/signature", treasurer, nil, http.StatusOK)
	x.do(http.MethodPost, base+"/signature", treasurer, nil, http.StatusOK)
	q = x.sign(base)
	if q["status"] != "signed" || q["signature"].(map[string]any)["file_id"] == "" {
		t.Fatalf("signed %v", q)
	}
}

func TestPreview(t *testing.T) {
	x := newHarness(t)
	cust := x.customer()
	for path, body := range map[string]map[string]any{
		"quotes":   {"site_id": "paris", "customer_id": cust, "lines": lines(), "valid_until": "2026-12-01"},
		"invoices": {"site_id": "paris", "customer_id": cust, "lines": lines()},
	} {
		w := x.Call(http.MethodPost, "/v1/finance/"+path+"/preview", treasurer, body)
		if w.Code != http.StatusOK || !strings.HasPrefix(w.Body.String(), "%PDF") || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: %d %s", path, w.Code, w.Header())
		}
		x.do(http.MethodPost, "/v1/finance/"+path+"/preview", testenv.Stranger, body, http.StatusForbidden)
		delete(body, "site_id")
		x.do(http.MethodPost, "/v1/finance/"+path+"/preview", treasurer, body, http.StatusUnprocessableEntity)
	}
	// Previews are never stored; editors without the creation permission may also preview.
	if n, err := x.env.Store.Quotes.CountDocuments(t.Context(), bson.D{}); err != nil || n != 0 {
		t.Fatalf("stored %d %v", n, err)
	}
	x.authz.Grant(testenv.Stranger, "finance.quote.update", authzclient.Scope{All: true})
	x.do(http.MethodPost, "/v1/finance/quotes/preview", testenv.Stranger, map[string]any{"site_id": "paris", "valid_until": "2026-12-01"}, http.StatusOK)
}
