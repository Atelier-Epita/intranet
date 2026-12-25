package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

// TestMyOrders: users read the orders they created without sales.order.read, and nothing of the customer.
func TestMyOrders(t *testing.T) {
	x := newHarness(t)
	p := x.service(t)
	x.authz.Grant(testenv.Stranger, order.PermCreate, authzclient.Scope{All: true})
	for _, user := range []string{testenv.Stranger, testenv.Seller, testenv.Stranger} {
		x.expect(x.Call(http.MethodPost, "/v1/sales/orders", user, orderBodyOf("paris", p.ID, 2)), http.StatusCreated, nil)
	}
	got := x.Own("/v1/sales/me/orders", testenv.Stranger)
	if len(got) != 2 || !strings.Contains(string(got[0]), "C-PARIS-2026-0001") || !strings.Contains(string(got[1]), "C-PARIS-2026-0003") {
		t.Fatalf("orders %s", got)
	}
	for _, o := range got {
		for _, hidden := range []string{testenv.Customer, "Club", "lines", "totals", "created_by"} {
			if strings.Contains(string(o), hidden) {
				t.Errorf("%s in %s", hidden, o)
			}
		}
	}
	if got := x.Own("/v1/sales/me/orders", testenv.Reader); len(got) != 0 {
		t.Errorf("a reader of orders created none: %s", got)
	}
}
