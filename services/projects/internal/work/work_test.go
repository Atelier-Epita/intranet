package work_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

func ptr[T any](v T) *T { return &v }

func status(err error) int { return problem.From(err).Status }

func TestNeeds(t *testing.T) {
	e := testenv.New(t)
	p := e.Create(t, testenv.Owner, "Cosplay")
	ctx := testenv.As(testenv.Owner)
	n, err := e.Work.CreateNeed(ctx, p, work.NeedPatch{Kind: ptr("materiau"), Description: ptr(" Tissu "), Quantity: ptr(2.5), Unit: ptr("m")})
	if err != nil || n.Status != "a_prevoir" || n.Description != "Tissu" || n.Unit != "m" {
		t.Fatalf("create %+v %v", n, err)
	}
	if _, err := e.Work.CreateNeed(ctx, p, work.NeedPatch{Kind: ptr("x"), Quantity: ptr(0.0), ItemID: ptr("bad"), Status: ptr("x"), PurchaseRequestID: ptr("x")}); len(problem.From(err).Fields) != 6 {
		t.Fatalf("invalid need %v", problem.From(err).Fields)
	}
	n, err = e.Work.UpdateNeed(ctx, p, n.ID, work.NeedPatch{Status: ptr("commande")})
	if err != nil || n.Status != "commande" || n.Kind != "materiau" {
		t.Fatalf("update %+v %v", n, err)
	}
	if _, err := e.Work.UpdateNeed(ctx, p, n.ID, work.NeedPatch{Quantity: ptr(-1.0)}); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("invalid update %v", err)
	}
	other := e.Create(t, testenv.Owner, "Autre")
	if _, err := e.Work.UpdateNeed(ctx, other, n.ID, work.NeedPatch{}); status(err) != http.StatusNotFound {
		t.Fatalf("cross project update %v", err)
	}
	if _, err := e.Work.UpdateNeed(ctx, p, "bad", work.NeedPatch{}); status(err) != http.StatusNotFound {
		t.Fatalf("bad id %v", err)
	}
	_, _ = e.Work.CreateNeed(ctx, p, work.NeedPatch{Kind: ptr("outil"), Description: ptr("Machine"), Quantity: ptr(1.0)})
	if got, err := e.Work.ListNeeds(ctx, p, work.NeedFilter{Status: "commande"}, "", 10); err != nil || len(got) != 1 {
		t.Fatalf("filter status %v %v", got, err)
	}
	if got, _ := e.Work.ListNeeds(ctx, p, work.NeedFilter{Kind: "outil"}, "", 10); len(got) != 1 {
		t.Fatalf("filter kind %v", got)
	}
	if err := e.Work.Delete(ctx, work.TypeNeed, p, n.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.Work.Delete(ctx, work.TypeNeed, p, n.ID); status(err) != http.StatusNotFound {
		t.Fatalf("double delete %v", err)
	}
	if err := e.Work.Delete(ctx, work.TypeNeed, p, "x"); status(err) != http.StatusNotFound {
		t.Fatalf("bad delete %v", err)
	}
	recs := e.Audits(t, "projects.need.create")
	if len(recs) != 2 || recs[0].Refs["project"] != p.ARN().String() {
		t.Fatalf("audits %+v", recs)
	}
}

func TestProducts(t *testing.T) {
	e := testenv.New(t)
	p := e.Create(t, testenv.Owner, "Mobilier")
	ctx := testenv.As(testenv.Owner)
	pr, err := e.Work.CreateProduct(ctx, p, work.ProductPatch{Name: ptr("Tabouret"), Quantity: ptr(4), Notes: ptr("chêne")})
	if err != nil || pr.DoneQuantity != 0 {
		t.Fatalf("create %+v %v", pr, err)
	}
	if pr, err = e.Work.UpdateProduct(ctx, p, pr.ID, work.ProductPatch{DoneQuantity: ptr(3)}); err != nil || pr.DoneQuantity != 3 {
		t.Fatalf("update %+v %v", pr, err)
	}
	if _, err := e.Work.UpdateProduct(ctx, p, pr.ID, work.ProductPatch{DoneQuantity: ptr(5)}); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("done > quantity %v", err)
	}
	if _, err := e.Work.CreateProduct(ctx, p, work.ProductPatch{Quantity: ptr(0)}); len(problem.From(err).Fields) != 2 {
		t.Fatalf("invalid %v", err)
	}
	if _, err := e.Work.UpdateProduct(ctx, p, "01JMISSING0000000000000000", work.ProductPatch{}); status(err) != http.StatusNotFound {
		t.Fatalf("missing %v", err)
	}
	if got, err := e.Work.ListProducts(ctx, p, "", 10); err != nil || len(got) != 1 {
		t.Fatalf("list %v %v", got, err)
	}
}

func TestCosts(t *testing.T) {
	e := testenv.New(t)
	p := e.Create(t, testenv.Owner, "Expo")
	ctx := testenv.As(testenv.Owner)
	c, err := e.Work.CreateCost(ctx, p, work.CostPatch{Label: ptr("Vis"), AmountCents: ptr(int64(1250)), Date: ptr("2026-10-01")})
	if err != nil || c.Currency != "EUR" || c.CreatedBy != testenv.Owner {
		t.Fatalf("create %+v %v", c, err)
	}
	if _, err := e.Work.CreateCost(ctx, p, work.CostPatch{AmountCents: ptr(int64(0)), Currency: ptr("usd"), Date: ptr("01/10/2026")}); len(problem.From(err).Fields) != 4 {
		t.Fatalf("invalid %v", problem.From(err).Fields)
	}
	if c, err = e.Work.UpdateCost(ctx, p, c.ID, work.CostPatch{AmountCents: ptr(int64(-250))}); err != nil || c.AmountCents != -250 {
		t.Fatalf("refund %+v %v", c, err)
	}
	if _, err := e.Work.UpdateCost(ctx, p, c.ID, work.CostPatch{Label: ptr("")}); status(err) != http.StatusUnprocessableEntity {
		t.Fatal("empty label")
	}
	if _, err := e.Work.UpdateCost(ctx, p, "x", work.CostPatch{}); status(err) != http.StatusNotFound {
		t.Fatal("bad id")
	}
	_, _ = e.Work.CreateCost(ctx, p, work.CostPatch{Label: ptr("Bois"), AmountCents: ptr(int64(10000)), Date: ptr("2026-10-02")})
	if got, _ := e.Work.ListCosts(ctx, p, "", 10); len(got) != 2 {
		t.Fatalf("list %v", got)
	}
	e.Inventory.Costs = clients.Costs{Total: 3.456, Lines: []clients.CostLine{{ItemID: "I1", Unit: "m", Quantity: 2, Cost: 3.456}}}
	s, err := e.Work.Costs(ctx, p)
	if err != nil || s.Manual.TotalCents != 9750 || s.Manual.Count != 2 || !s.Inventory.Available ||
		s.Inventory.TotalCents != 346 || s.Inventory.Lines[0].CostCents != 346 || s.TotalCents != 10096 || s.Purchases.Available {
		t.Fatalf("summary %+v %v", s, err)
	}
	if e.Inventory.Token != "token-"+testenv.Owner {
		t.Fatal("principal not forwarded")
	}
	e.Inventory.Err = clients.ErrForbidden
	if s, err = e.Work.Costs(ctx, p); err != nil || s.Inventory.Available || s.TotalCents != 9750 {
		t.Fatalf("inventory denied %+v %v", s, err)
	}
	e.Inventory.Err = context.Canceled
	if _, err := e.Work.Costs(ctx, p); err == nil {
		t.Fatal("cancelled request not reported")
	}
}
