package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestInvoiceShowsProvisionalPayment(t *testing.T) {
	x := newHarness(t)
	inv := x.do(http.MethodPost, "/v1/finance/invoices", treasurer,
		map[string]any{"site_id": "paris", "customer_id": x.customer(), "lines": lines()}, http.StatusCreated)
	id := inv["id"].(string)
	issued := x.do(http.MethodPost, "/v1/finance/invoices/"+id+"/issue", treasurer, x.reviewed("/v1/finance/invoices/"+id), http.StatusOK)
	gross := int64(issued["totals"].(map[string]any)["gross_cents"].(float64))
	read := func() (map[string]any, map[string]any) {
		one := x.do(http.MethodGet, "/v1/finance/invoices/"+id, treasurer, nil, http.StatusOK)
		var list listPage[map[string]any]
		x.Expect(x.Call(http.MethodGet, "/v1/finance/invoices?site=paris", treasurer, nil), http.StatusOK, &list)
		return one, list.Items[0]
	}
	if one, _ := read(); one["provisional_paid_cents"] != nil {
		t.Fatalf("provisional amount without a match: %v", one)
	}
	err := x.env.Payments.Ingest(testenv.Service(), payment.Transaction{ID: "t1", AccountID: "acc1", SiteID: "paris", AmountCents: gross,
		Currency: "EUR", BookingDate: "2026-10-09", Counterparty: "ACME", Remittance: issued["number"].(string)})
	if err != nil {
		t.Fatal(err)
	}
	one, listed := read()
	if one["provisional_paid_cents"] != float64(gross) || listed["provisional_paid_cents"] != float64(gross) || one["paid_cents"] != float64(0) {
		t.Fatalf("provisional payment not reported: %v / %v", one, listed)
	}
}
