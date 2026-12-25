package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestReceivedInvoicesAPI(t *testing.T) {
	x := newHarness(t)
	x.env.Platform.Receive(afnor.TypeSupplierInvoice, afnor.SyntaxUBL, testenv.SupplierUBL("U1", false), nil)
	if _, err := x.env.EInvoicing.Run(testenv.Service()); err != nil {
		t.Fatal(err)
	}
	const base = "/v1/finance/received-invoices"
	x.do(http.MethodGet, base, member, nil, http.StatusForbidden)
	x.authz.Grant(member, "finance.received_invoice.read", authzclient.Scope{All: true})
	var page listPage[map[string]any]
	x.Expect(x.Call(http.MethodGet, base+"?status=received&q=bois", member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("list %v", page.Items)
	}
	r := page.Items[0]
	path := base + "/" + r["id"].(string)
	expectCaps(t, "reader", caps(t, r), map[string]bool{"answer": false, "attach": false})
	expectCaps(t, "treasurer", caps(t, x.do(http.MethodGet, path, treasurer, nil, http.StatusOK)), map[string]bool{"answer": true, "attach": true})
	x.do(http.MethodPost, path+"/answer", member, map[string]any{"status": "approved"}, http.StatusForbidden)

	// Its file is read by those who read the invoice, and only written by the service.
	owner := map[string]any{"owner": "atl:finance:*:received_invoice/" + r["id"].(string), "action": "read"}
	x.Expect(x.Call(http.MethodPost, "/internal/v1/attachments/authorize", member, owner), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodPost, "/internal/v1/attachments/authorize", stranger, owner), http.StatusForbidden, nil)
	owner["action"] = "write"
	x.Expect(x.Call(http.MethodPost, "/internal/v1/attachments/authorize", treasurer, owner), http.StatusNotFound, nil)

	bois := x.env.Supplier(t, "Bois", "98765432100018")
	p := x.do(http.MethodPost, "/v1/finance/purchases", treasurer, map[string]any{"site_id": "paris", "title": "Bois", "supplier_id": bois.ID, "lines": lines()}, http.StatusCreated)
	attach := map[string]any{"purchase_id": p["id"]}
	x.do(http.MethodPost, path+"/purchase", treasurer, map[string]any{"purchase_id": "x"}, http.StatusUnprocessableEntity)
	x.do(http.MethodPost, path+"/purchase", treasurer, attach, http.StatusConflict)
	purchase := "/v1/finance/purchases/" + p["id"].(string)
	x.authz.Grant(member, "finance.purchase.read", authzclient.Scope{All: true})
	x.authz.Grant(member, "finance.purchase.approve", authzclient.Scope{All: true})
	x.do(http.MethodPost, purchase+"/approve", member, x.reviewed(purchase), http.StatusOK) // not by its requester
	for _, step := range []string{"order", "receive"} {
		x.do(http.MethodPost, purchase+"/"+step, treasurer, x.reviewed(purchase), http.StatusOK)
	}
	x.authz.Grant(stranger, "finance.received_invoice.read", authzclient.Scope{All: true})
	x.authz.Grant(stranger, "finance.received_invoice.process", authzclient.Scope{All: true})
	x.do(http.MethodPost, path+"/purchase", stranger, attach, http.StatusNotFound) // cannot read the purchase
	if got := x.do(http.MethodPost, path+"/purchase", treasurer, attach, http.StatusOK); got["purchase_id"] != p["id"] {
		t.Fatalf("attached %v", got)
	}
	if got := x.do(http.MethodPost, path+"/answer", treasurer, map[string]any{"status": "approved"}, http.StatusOK); got["status"] != "approved" {
		t.Fatalf("approved %v", got)
	}
}

func TestTransmissionAPI(t *testing.T) {
	x := newHarness(t)
	x.env.EInvoicing.Client = nil
	inv := x.do(http.MethodPost, "/v1/finance/invoices", treasurer, map[string]any{"site_id": "paris", "customer_id": x.customer(), "lines": lines()}, http.StatusCreated)
	path := "/v1/finance/invoices/" + inv["id"].(string)
	x.do(http.MethodGet, path+"/checks", stranger, nil, http.StatusNotFound)
	if r := x.do(http.MethodGet, path+"/checks", treasurer, nil, http.StatusOK); r["regime"] != "b2b" || r["platform"] != false {
		t.Fatalf("checks %v", r)
	}
	inv = x.do(http.MethodPost, path+"/issue", treasurer, x.reviewed(path), http.StatusOK)
	expectCaps(t, "no platform", caps(t, inv), map[string]bool{"transmit": false})
	x.do(http.MethodGet, path+"/checks", treasurer, nil, http.StatusConflict)
	if s := x.do(http.MethodGet, "/v1/finance/e-invoicing", treasurer, nil, http.StatusOK); s["configured"] != false {
		t.Fatalf("status %v", s)
	}
	x.env.EInvoicing.Client = x.env.Platform
	expectCaps(t, "platform", caps(t, x.do(http.MethodGet, path, treasurer, nil, http.StatusOK)), map[string]bool{"transmit": true})
	var page listPage[map[string]any]
	x.Expect(x.Call(http.MethodGet, "/v1/finance/invoices?transmission=not_configured", treasurer, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("filter %v", page.Items)
	}
	inv = x.do(http.MethodPost, path+"/transmit", treasurer, nil, http.StatusOK)
	if inv["transmission"].(map[string]any)["state"] != "pending" {
		t.Fatalf("transmission %v", inv["transmission"])
	}
	x.do(http.MethodPost, path+"/transmit", treasurer, nil, http.StatusConflict)
}
