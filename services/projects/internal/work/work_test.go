package work_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

func status(err error) int { return problem.From(err).Status }

func TestNeeds(t *testing.T) {
	e := testenv.New(t)
	p := e.Create(t, testenv.Owner, "Cosplay")
	ctx := testkit.As(testenv.Owner)
	n, err := e.Work.CreateNeed(ctx, p, work.NeedPatch{Kind: new("material"), Description: new(" Tissu "), Quantity: new(2.5), Unit: new("m")})
	if err != nil || n.Status != "planned" || n.Description != "Tissu" || n.Unit != "m" {
		t.Fatalf("create %+v %v", n, err)
	}
	if _, err := e.Work.CreateNeed(ctx, p, work.NeedPatch{Kind: new("x"), Quantity: new(0.0), ItemID: new("bad"), Status: new("x"), PurchaseRequestID: new("x")}); len(problem.From(err).Fields) != 6 {
		t.Fatalf("invalid need %v", problem.From(err).Fields)
	}
	n, err = e.Work.UpdateNeed(ctx, p, n.ID, work.NeedPatch{Status: new("ordered")})
	if err != nil || n.Status != "ordered" || n.Kind != "material" {
		t.Fatalf("update %+v %v", n, err)
	}
	if _, err := e.Work.UpdateNeed(ctx, p, n.ID, work.NeedPatch{Quantity: new(-1.0)}); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("invalid update %v", err)
	}
	other := e.Create(t, testenv.Owner, "Autre")
	if _, err := e.Work.UpdateNeed(ctx, other, n.ID, work.NeedPatch{}); status(err) != http.StatusNotFound {
		t.Fatalf("cross project update %v", err)
	}
	if _, err := e.Work.UpdateNeed(ctx, p, "bad", work.NeedPatch{}); status(err) != http.StatusNotFound {
		t.Fatalf("bad id %v", err)
	}
	_, _ = e.Work.CreateNeed(ctx, p, work.NeedPatch{Kind: new("tool"), Description: new("Machine"), Quantity: new(1.0)})
	if got, err := e.Work.ListNeeds(ctx, p, work.NeedFilter{Status: "ordered"}, "", 10); err != nil || len(got) != 1 {
		t.Fatalf("filter status %v %v", got, err)
	}
	if got, _ := e.Work.ListNeeds(ctx, p, work.NeedFilter{Kind: "tool"}, "", 10); len(got) != 1 {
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
	ctx := testkit.As(testenv.Owner)
	pr, err := e.Work.CreateProduct(ctx, p, work.ProductPatch{Name: new("Tabouret"), Quantity: new(4), Notes: new("chêne")})
	if err != nil || pr.DoneQuantity != 0 {
		t.Fatalf("create %+v %v", pr, err)
	}
	if pr, err = e.Work.UpdateProduct(ctx, p, pr.ID, work.ProductPatch{DoneQuantity: new(3)}); err != nil || pr.DoneQuantity != 3 {
		t.Fatalf("update %+v %v", pr, err)
	}
	if _, err := e.Work.UpdateProduct(ctx, p, pr.ID, work.ProductPatch{DoneQuantity: new(5)}); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("done > quantity %v", err)
	}
	if _, err := e.Work.CreateProduct(ctx, p, work.ProductPatch{Quantity: new(0)}); len(problem.From(err).Fields) != 2 {
		t.Fatalf("invalid %v", err)
	}
	if _, err := e.Work.UpdateProduct(ctx, p, "01JM1SS1NG0000000000000000", work.ProductPatch{}); status(err) != http.StatusNotFound {
		t.Fatalf("missing %v", err)
	}
	if got, err := e.Work.ListProducts(ctx, p, "", 10); err != nil || len(got) != 1 {
		t.Fatalf("list %v %v", got, err)
	}
}

func TestCosts(t *testing.T) {
	e := testenv.New(t)
	p := e.Create(t, testenv.Owner, "Expo")
	ctx := testkit.As(testenv.Owner)
	c, err := e.Work.CreateCost(ctx, p, work.CostPatch{Label: new("Vis"), AmountCents: new(int64(1250)), Date: new("2026-10-01")})
	if err != nil || c.Currency != "EUR" || c.CreatedBy != testenv.Owner {
		t.Fatalf("create %+v %v", c, err)
	}
	if _, err := e.Work.CreateCost(ctx, p, work.CostPatch{AmountCents: new(int64(0)), Currency: new("usd"), Date: new("01/10/2026")}); len(problem.From(err).Fields) != 4 {
		t.Fatalf("invalid %v", problem.From(err).Fields)
	}
	if c, err = e.Work.UpdateCost(ctx, p, c.ID, work.CostPatch{AmountCents: new(int64(-250))}); err != nil || c.AmountCents != -250 {
		t.Fatalf("refund %+v %v", c, err)
	}
	if _, err := e.Work.UpdateCost(ctx, p, c.ID, work.CostPatch{Label: new("")}); status(err) != http.StatusUnprocessableEntity {
		t.Fatal("empty label")
	}
	if _, err := e.Work.UpdateCost(ctx, p, "x", work.CostPatch{}); status(err) != http.StatusNotFound {
		t.Fatal("bad id")
	}
	_, _ = e.Work.CreateCost(ctx, p, work.CostPatch{Label: new("Bois"), AmountCents: new(int64(10000)), Date: new("2026-10-02")})
	if got, _ := e.Work.ListCosts(ctx, p, "", 10); len(got) != 2 {
		t.Fatalf("list %v", got)
	}
	e.Inventory.Costs = clients.Costs{Total: 3.456, Lines: []clients.CostLine{{ItemID: "I1", Unit: "m", Quantity: 2, Cost: new(3.456)}, {ItemID: "I2", Unit: "m", Quantity: 1}}}
	s, err := e.Work.Costs(ctx, p)
	if err != nil || s.Manual.TotalCents != 9750 || s.Manual.Count != 2 || !s.Inventory.Available ||
		s.Inventory.TotalCents != 346 || *s.Inventory.Lines[0].CostCents != 346 || s.Inventory.Lines[1].CostCents != nil || s.TotalCents != 10096 || s.Purchases.Available {
		t.Fatalf("summary %+v %v", s, err)
	}
	if e.Inventory.Token != "token-"+testenv.Owner {
		t.Fatal("principal not forwarded")
	}
	e.Inventory.Err = svcclient.ErrForbidden
	if s, err = e.Work.Costs(ctx, p); err != nil || s.Inventory.Available || s.TotalCents != 9750 {
		t.Fatalf("inventory denied %+v %v", s, err)
	}
	e.Inventory.Err = context.Canceled
	if _, err := e.Work.Costs(ctx, p); err == nil {
		t.Fatal("cancelled request not reported")
	}
}

func TestStoreOutage(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Owner)
	p := e.Create(t, testenv.Owner, "Expo")
	const id = "01JM1SS1NG0000000000000000"
	if err := e.Store.Client.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}
	_, get := e.Work.UpdateProduct(ctx, p, id, work.ProductPatch{})
	_, list := e.Work.ListProducts(ctx, p, "", 10)
	_, costs := e.Work.Costs(ctx, p)
	for name, err := range map[string]error{"get": get, "list": list, "costs": costs, "delete": e.Work.Delete(ctx, work.TypeProduct, p, id)} {
		if status(err) != http.StatusServiceUnavailable {
			t.Errorf("%s: %v", name, err)
		}
	}
}
