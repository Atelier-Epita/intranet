package purchasing_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

var ctx = testkit.As(testenv.Seller)

func code(t *testing.T, err error, want string) {
	t.Helper()
	if got := problem.From(err).Code; err == nil || got != want {
		t.Fatalf("error %v (code %q), want %q", err, got, want)
	}
}

// producedOrder sells 3 hoodies and creates the project.
func producedOrder(t *testing.T, e *testenv.Env) order.Order {
	t.Helper()
	p, err := e.Catalog.CreateProduct(ctx, catalog.ProductInput{SKU: "H", Name: "Hoodie", Kind: catalog.KindGood, Unit: "pièce",
		PriceCents: 3000, VATRateBP: 2000, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	o, err := e.Orders.Prepare(ctx, order.Input{SiteID: "paris", CustomerID: testenv.Customer, Subject: "Club",
		Lines: []order.LineInput{{ProductID: p.ID, Quantity: 3}}})
	if err == nil {
		o, err = e.Orders.Create(ctx, o)
	}
	if err == nil {
		o, err = e.Orders.ChangeStatus(ctx, o, order.StatusConfirmed)
	}
	if err == nil {
		o, err = e.Orders.CreateProject(ctx, o, "")
	}
	if err != nil {
		t.Fatal(err)
	}
	var items []purchasing.Item
	for range 3 {
		items = append(items, purchasing.Item{ID: ids.New(), OrderID: o.ID, LineID: o.Lines[0].ID, Kind: "unit", Status: "todo"})
	}
	e.Projects.SetItems(o.ProjectID, items...)
	if err := e.Orders.SyncProduction(ctx, order.ProductionEvent{OrderID: o.ID, ProjectID: o.ProjectID, Items: 3, At: e.Clock.Now()}); err != nil {
		t.Fatal(err)
	}
	if o, err = e.Orders.Load(ctx, o.ID); err != nil {
		t.Fatal(err)
	}
	return o
}

func TestLinkPurchasesAndComputeTheMargin(t *testing.T) {
	e := testenv.New(t)
	o := producedOrder(t, e)
	cloth, blank := ids.New(), ids.New()
	e.Finance.SetPurchase(purchasing.PurchaseInfo{ID: cloth, Title: "Tissu", Status: "ordered", NetCents: 4_000})
	e.Finance.SetPurchase(purchasing.PurchaseInfo{ID: blank, Title: "Blanks", Status: "requested", NetCents: 1_500})
	items, _ := e.Projects.Items(ctx, o.ProjectID)

	l1, err := e.Purchasing.Add(ctx, o, purchasing.LinkInput{Kind: purchasing.KindPurchase, RefID: cloth, LineID: o.Lines[0].ID, Note: " tissu du lot "})
	if err != nil || l1.AmountCents != 4_000 || l1.Title != "Tissu" || l1.Note != "tissu du lot" || l1.SiteID != "paris" {
		t.Fatalf("link %+v %v", l1, err)
	}
	l2, err := e.Purchasing.Add(ctx, o, purchasing.LinkInput{Kind: purchasing.KindPurchase, RefID: blank, ItemID: items[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Purchasing.Add(ctx, o, purchasing.LinkInput{Kind: purchasing.KindNeed, RefID: ids.New()}); err != nil {
		t.Fatal(err)
	}
	if len(e.Published(t, "sales.order.v1", "sales.order.purchase_linked")) != 3 || len(e.Audits(t, "sales.order.link_purchase")) != 3 {
		t.Fatal("events or audit")
	}

	m, err := e.Purchasing.Margin(ctx, o)
	want := purchasing.Margin{RevenueCents: o.Totals.NetCents, PurchasesCents: 5_500, MarginCents: o.Totals.NetCents - 5_500, Units: 3, Links: 3, Pending: 1}
	want.MarginBP = int(want.MarginCents * 10000 / want.RevenueCents)
	if err != nil || m != want {
		t.Fatalf("margin %+v, want %+v (%v)", m, want, err)
	}
	tr, err := e.Purchasing.Trace(ctx, o)
	if err != nil || len(tr.Lines) != 1 || len(tr.Lines[0].Items) != 3 || len(tr.Lines[0].Purchases) != 2 || len(tr.Unassigned) != 1 {
		t.Fatalf("trace %+v %v", tr, err)
	}

	// The amount follows finance once refreshed; needs have nothing to refresh.
	e.Finance.SetPurchase(purchasing.PurchaseInfo{ID: cloth, Title: "Tissu", Status: "invoiced", NetCents: 4_200})
	got, err := e.Purchasing.Refresh(ctx, l1)
	if err != nil || got.AmountCents != 4_200 || got.Status != "invoiced" {
		t.Fatalf("refresh %+v %v", got, err)
	}
	if m, _ := e.Purchasing.Margin(ctx, o); m.PurchasesCents != 5_700 {
		t.Fatalf("purchases %d", m.PurchasesCents)
	}

	if err := e.Purchasing.Remove(ctx, l2); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Purchasing.Link(ctx, o.ID, l2.ID); err == nil {
		t.Fatal("removed link readable")
	}
	if ls, err := e.Purchasing.Links(ctx, o.ID); err != nil || len(ls) != 2 {
		t.Fatalf("links %d %v", len(ls), err)
	}
}

func TestLinkValidation(t *testing.T) {
	e := testenv.New(t)
	o := producedOrder(t, e)
	purchase := ids.New()
	e.Finance.SetPurchase(purchasing.PurchaseInfo{ID: purchase, Status: "ordered", NetCents: 100})
	in := purchasing.LinkInput{Kind: purchasing.KindPurchase, RefID: purchase}
	if _, err := e.Purchasing.Add(ctx, o, in); err != nil {
		t.Fatal(err)
	}
	_, err := e.Purchasing.Add(ctx, o, in)
	code(t, err, "link_exists")
	_, err = e.Purchasing.Add(ctx, o, purchasing.LinkInput{Kind: purchasing.KindPurchase, RefID: ids.New()})
	code(t, err, "finance_not_found")
	for key, bad := range map[string]purchasing.LinkInput{
		"line_id": {Kind: purchasing.KindNeed, RefID: purchase, LineID: ids.New()},
		"item_id": {Kind: purchasing.KindNeed, RefID: purchase, ItemID: ids.New()},
		"ref_id":  {Kind: purchasing.KindNeed, RefID: "x"},
	} {
		if _, err := e.Purchasing.Add(ctx, o, bad); problem.From(err).Fields[key] == "" {
			t.Fatalf("%s: %v", key, err)
		}
	}
	// Items cannot be checked while projects is down; without access to them the trace goes on.
	items, _ := e.Projects.Items(ctx, o.ProjectID)
	e.Projects.FailItems = problem.Unavailable("projects unavailable")
	_, err = e.Purchasing.Add(ctx, o, purchasing.LinkInput{Kind: purchasing.KindNeed, RefID: ids.New(), ItemID: items[0].ID})
	code(t, err, "unavailable")
	_, err = e.Purchasing.Trace(ctx, o)
	code(t, err, "unavailable")
	e.Projects.FailItems = problem.Forbidden("no")
	if tr, err := e.Purchasing.Trace(ctx, o); err != nil || !tr.ItemsHidden || len(tr.Lines) != 1 {
		t.Fatalf("hidden items %+v %v", tr, err)
	}
	// Refreshing a need does nothing; an unknown link is not found.
	need, err := e.Purchasing.Add(ctx, o, purchasing.LinkInput{Kind: purchasing.KindNeed, RefID: ids.New()})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := e.Purchasing.Refresh(ctx, need); err != nil || got.ID != need.ID {
		t.Fatalf("refresh need %v", err)
	}
	_, err = e.Purchasing.Link(ctx, o.ID, "bad")
	code(t, err, "link_not_found")
}
