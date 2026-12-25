package api

import (
	"image/color"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
)

// TestPrintOfDocuments: layouts are tried on drafts only, and previews keep the files of the draft.
func TestPrintOfDocuments(t *testing.T) {
	x := newHarness(t)
	cust := x.customer()
	design := x.env.Files.AddPicture("design.png", 20, 20, color.Black)
	root := ids.New()
	tree := []map[string]any{
		{"id": root, "description": "Sweat", "quantity": 1000, "unit_price_cents": 2500, "vat_rate_bp": 2000},
		{"parent_id": root, "description": "Broderie", "quantity": 1000, "unit_price_cents": 1000, "vat_rate_bp": 2000,
			"personalization": []map[string]any{{"key": "design", "label": "Visuel", "type": "image", "files": []map[string]any{{"id": design.ID, "name": "forged"}}}}},
	}
	for _, kind := range []string{"quotes", "invoices"} {
		base := "/v1/finance/" + kind
		x.env.Files.Private = nil
		body := map[string]any{"site_id": "paris", "customer_id": cust, "lines": tree, "print": map[string]any{"options": "summary"}}
		if kind == "quotes" {
			body["valid_until"] = "2026-12-01"
		}
		doc := x.do(http.MethodPost, base, treasurer, body, http.StatusCreated)
		id := doc["id"].(string)
		if p := doc["print"].(map[string]any); p["options"] != "summary" || p["images"] != true {
			t.Errorf("%s: print %v", kind, p)
		}
		file := doc["lines"].([]any)[1].(map[string]any)["personalization"].([]any)[0].(map[string]any)["files"].([]any)[0].(map[string]any)
		if file["name"] != "design.png" || file["sha256"] != design.SHA256 {
			t.Errorf("%s: file %v", kind, file)
		}
		for query, want := range map[string]int{"": 200, "?options=tree&images=false": 200, "?options=x": 422, "?personalization=x": 422} {
			x.Expect(x.Call(http.MethodGet, base+"/"+id+"/pdf"+query, treasurer, nil), want, nil)
		}

		// The caller may edit the document without being able to read the file.
		x.env.Files.Private = map[string]bool{design.ID: true}
		x.Expect(x.Call(http.MethodPost, base+"/preview", treasurer, body), http.StatusUnprocessableEntity, nil)
		body["id"] = id
		x.Expect(x.Call(http.MethodPost, base+"/preview", treasurer, body), http.StatusOK, nil)
		x.authz.Grant(member, "finance.quote.create", authzclient.Scope{Sites: []string{"paris"}})
		x.authz.Grant(member, "finance.invoice.create", authzclient.Scope{Sites: []string{"paris"}})
		x.Expect(x.Call(http.MethodPost, base+"/preview", member, body), http.StatusNotFound, nil)
		body["id"] = ids.New()
		x.Expect(x.Call(http.MethodPost, base+"/preview", treasurer, body), http.StatusNotFound, nil)

		if kind == "quotes" {
			x.do(http.MethodPost, base+"/"+id+"/status", treasurer, map[string]any{"status": "sent"}, http.StatusOK)
		} else {
			x.do(http.MethodPost, base+"/"+id+"/issue", treasurer, x.reviewed(base+"/"+id), http.StatusOK)
			x.Expect(x.Call(http.MethodGet, base+"/"+id+"/facturx.xml", treasurer, nil), http.StatusOK, nil)
		}
		x.Expect(x.Call(http.MethodGet, base+"/"+id+"/pdf", treasurer, nil), http.StatusOK, nil)
		if out := x.do(http.MethodGet, base+"/"+id+"/pdf?options=tree", treasurer, nil, http.StatusConflict); out != nil && out["code"] != "print_frozen" {
			t.Errorf("%s: %v", kind, out)
		}
	}
}
