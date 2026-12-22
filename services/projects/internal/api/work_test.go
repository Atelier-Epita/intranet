package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

func TestNeedsAndProducts(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant("*", PermCreate, all)
	p := x.create(testenv.Owner, "Décor")
	if err := x.env.Projects.AssignmentChanged(testenv.Service(), assignment(p.Roles.ParticipantID, testenv.Member)); err != nil {
		t.Fatal(err)
	}
	base := "/v1/projects/" + p.ID
	var n work.Need
	x.Expect(x.Call(http.MethodPost, base+"/needs", testenv.Member, map[string]any{"kind": "tool", "description": "Scie", "quantity": 1}), http.StatusCreated, &n)
	x.Expect(x.Call(http.MethodPatch, base+"/needs/"+n.ID, testenv.Member, map[string]any{"status": "available"}), http.StatusOK, &n)
	if n.Status != "available" {
		t.Fatalf("need %+v", n)
	}
	x.Expect(x.Call(http.MethodPost, base+"/needs", testenv.Member, map[string]any{"kind": "x", "description": "Scie", "quantity": 1}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, base+"/needs", testenv.Member, "nope"), http.StatusBadRequest, nil)
	// Readers who are not members cannot edit.
	x.authz.Grant(testenv.Stranger, PermRead, all)
	x.Expect(x.Call(http.MethodPost, base+"/needs", testenv.Stranger, map[string]any{"kind": "tool", "description": "Scie", "quantity": 1}), http.StatusForbidden, nil)
	var needs pagination.Page[work.Need]
	x.Expect(x.Call(http.MethodGet, base+"/needs?status=available&kind=tool", testenv.Stranger, nil), http.StatusOK, &needs)
	if len(needs.Items) != 1 {
		t.Fatalf("needs %+v", needs)
	}
	x.Expect(x.Call(http.MethodGet, base+"/needs?status=x", testenv.Stranger, nil), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodGet, base+"/needs?cursor=x", testenv.Stranger, nil), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/projects/01JM1SS1NG0000000000000000/needs", testenv.Stranger, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodDelete, base+"/needs/"+n.ID, testenv.Stranger, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodDelete, base+"/needs/"+n.ID, testenv.Member, nil), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodDelete, base+"/needs/"+n.ID, testenv.Member, nil), http.StatusNotFound, nil)

	var pr work.Product
	x.Expect(x.Call(http.MethodPost, base+"/products", testenv.Member, map[string]any{"name": "Arbre", "quantity": 2}), http.StatusCreated, &pr)
	x.Expect(x.Call(http.MethodPatch, base+"/products/"+pr.ID, testenv.Member, map[string]any{"done_quantity": 1}), http.StatusOK, &pr)
	x.Expect(x.Call(http.MethodPatch, base+"/products/"+pr.ID, testenv.Member, map[string]any{"done_quantity": 3}), http.StatusUnprocessableEntity, nil)
	var products pagination.Page[work.Product]
	x.Expect(x.Call(http.MethodGet, base+"/products", testenv.Stranger, nil), http.StatusOK, &products)
	if len(products.Items) != 1 || products.Items[0].DoneQuantity != 1 {
		t.Fatalf("products %+v", products)
	}
	x.Expect(x.Call(http.MethodGet, base+"/products?limit=x", testenv.Stranger, nil), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/projects/01JM1SS1NG0000000000000000/products", testenv.Stranger, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodDelete, base+"/products/"+pr.ID, testenv.Owner, nil), http.StatusNoContent, nil)
}

func TestCosts(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant("*", PermCreate, all)
	p := x.create(testenv.Owner, "Expo")
	if err := x.env.Projects.AssignmentChanged(testenv.Service(), assignment(p.Roles.ParticipantID, testenv.Member)); err != nil {
		t.Fatal(err)
	}
	base := "/v1/projects/" + p.ID
	entry := map[string]any{"label": "Vis", "amount_cents": 1000, "date": "2026-10-01"}
	x.Expect(x.Call(http.MethodPost, base+"/costs/entries", testenv.Member, entry), http.StatusForbidden, nil)
	var c work.CostEntry
	x.Expect(x.Call(http.MethodPost, base+"/costs/entries", testenv.Owner, entry), http.StatusCreated, &c)
	x.authz.Grant(testenv.Member, PermUpdate, authzclient.Scope{Projects: []string{p.ID}})
	x.Expect(x.Call(http.MethodPatch, base+"/costs/entries/"+c.ID, testenv.Member, map[string]any{"amount_cents": 1500}), http.StatusOK, &c)
	if c.AmountCents != 1500 {
		t.Fatalf("entry %+v", c)
	}
	var entries pagination.Page[work.CostEntry]
	x.Expect(x.Call(http.MethodGet, base+"/costs/entries", testenv.Member, nil), http.StatusOK, &entries)
	if len(entries.Items) != 1 {
		t.Fatalf("entries %+v", entries)
	}
	x.Expect(x.Call(http.MethodGet, base+"/costs/entries?limit=-1", testenv.Member, nil), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/projects/01JM1SS1NG0000000000000000/costs/entries", testenv.Member, nil), http.StatusNotFound, nil)
	x.env.Inventory.Costs = clients.Costs{Total: 2}
	var s work.Summary
	x.Expect(x.Call(http.MethodGet, base+"/costs", testenv.Member, nil), http.StatusOK, &s)
	if s.TotalCents != 1700 || !s.Inventory.Available {
		t.Fatalf("summary %+v", s)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/projects/01JM1SS1NG0000000000000000/costs", testenv.Member, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodDelete, base+"/costs/entries/"+c.ID, testenv.Member, nil), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodPatch, base+"/costs/entries/"+c.ID, testenv.Member, map[string]any{"amount_cents": 1}), http.StatusNotFound, nil)
}
