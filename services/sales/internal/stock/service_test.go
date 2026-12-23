package stock_test

import (
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

var ctx = testkit.As(testenv.Seller)

type shop struct {
	*testenv.Env
	item string
	good catalog.Product
}

// newShop sells a resold sweatshirt linked to an inventory consumable holding qty units.
func newShop(t *testing.T, qty float64) *shop {
	t.Helper()
	s := &shop{Env: testenv.New(t), item: ids.New()}
	s.Inventory.SetStock(s.item, qty)
	p, err := s.Catalog.CreateProduct(ctx, catalog.ProductInput{SKU: "SWEAT", Name: "Sweat blanc", Kind: catalog.KindGood, Unit: "pièce",
		PriceCents: 1500, VATRateBP: 2000, Active: true, InventoryItemID: s.item})
	if err != nil {
		t.Fatal(err)
	}
	s.good = p
	return s
}

func (s *shop) input(qty int64) order.Input {
	return order.Input{SiteID: "paris", CustomerID: testenv.Customer, Subject: "Club",
		Lines: []order.LineInput{{ProductID: s.good.ID, Quantity: qty}}}
}

func (s *shop) order(t *testing.T, qty int64, to ...string) order.Order {
	t.Helper()
	o, err := s.Orders.Prepare(ctx, s.input(qty))
	if err == nil {
		o, err = s.Orders.Create(ctx, o)
	}
	for _, st := range to {
		if err == nil {
			o, err = s.Orders.ChangeStatus(ctx, o, st)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func (s *shop) sync(t *testing.T, o order.Order) stock.Reservation {
	t.Helper()
	rs, err := s.Stock.Sync(ctx, o)
	if err != nil || len(rs) != 1 {
		t.Fatalf("sync: %+v %v", rs, err)
	}
	return rs[0]
}

func TestConfirmingReservesWhatTheStockHolds(t *testing.T) {
	s := newShop(t, 6)
	o := s.order(t, 10)
	// A draft holds nothing.
	if rs, err := s.Stock.Sync(ctx, o); err != nil || len(rs) != 0 || s.Inventory.Reserved(s.item) != 0 {
		t.Fatalf("draft: %+v %v", rs, err)
	}
	o, err := s.Orders.ChangeStatus(ctx, o, order.StatusConfirmed)
	if err != nil {
		t.Fatal(err)
	}
	r := s.sync(t, o)
	if r.Status != stock.Short || r.Held != 6 || r.Missing != 4 || r.Quantity != 10 || r.ItemID != s.item || r.NeedID != "" {
		t.Fatalf("record %+v", r)
	}
	if s.Inventory.Reserved(s.item) != 6 || len(s.Projects.Needs) != 0 {
		t.Fatalf("reserved %v needs %d", s.Inventory.Reserved(s.item), len(s.Projects.Needs))
	}

	// Syncing again changes nothing: no new record version, no second audit record.
	again := s.sync(t, o)
	if again.Version != r.Version || len(s.Audits(t, "sales.stock.reserve")) != 1 {
		t.Fatalf("second sync %+v", again)
	}

	// The project exists: the missing units become a need, once, linked in the purchasing trace.
	o, err = s.Orders.CreateProject(ctx, o, "")
	if err != nil {
		t.Fatal(err)
	}
	r = s.sync(t, o)
	if r.NeedID == "" || len(s.Projects.Needs) != 1 {
		t.Fatalf("need %+v / %d", r, len(s.Projects.Needs))
	}
	n := s.Projects.Needs[0]
	if n.ProjectID != o.ProjectID || n.Kind != "consumable" || n.Quantity != 4 || n.Description != "Stock manquant : Sweat blanc" {
		t.Fatalf("need call %+v", n)
	}
	links, err := s.Purchasing.Links(ctx, o.ID)
	if err != nil || len(links) != 1 || links[0].RefID != r.NeedID || links[0].LineID != r.LineID {
		t.Fatalf("links %+v %v", links, err)
	}
	s.sync(t, o)
	if len(s.Projects.Needs) != 1 {
		t.Fatal("the need was opened twice")
	}

	// The stock arrives: the next sync holds the rest; the need stays.
	s.Inventory.SetStock(s.item, 10)
	if r = s.sync(t, o); r.Status != stock.Reserved || r.Held != 10 || r.Missing != 0 || r.NeedID == "" {
		t.Fatalf("restocked %+v", r)
	}
	if sum := stock.Summarize([]stock.Reservation{r}); sum.Held != 10 || sum.Lines != 1 {
		t.Fatalf("summary %+v", sum)
	}
}

func TestAmendingAndDelivering(t *testing.T) {
	s := newShop(t, 10)
	o := s.order(t, 4, order.StatusConfirmed)
	if r := s.sync(t, o); r.Status != stock.Reserved || r.Held != 4 {
		t.Fatalf("reserved %+v", r)
	}
	in := s.input(7)
	in.Lines[0].ID = o.Lines[0].ID
	in.Reason = "le client en veut plus"
	o, err := s.Orders.Update(ctx, o, in)
	if err != nil {
		t.Fatal(err)
	}
	if r := s.sync(t, o); r.Held != 7 || s.Inventory.Reserved(s.item) != 7 {
		t.Fatalf("amended %+v", r)
	}

	for _, st := range []string{order.StatusInProduction, order.StatusReady} {
		if o, err = s.Orders.ChangeStatus(ctx, o, st); err != nil {
			t.Fatal(err)
		}
		if r := s.sync(t, o); r.Status != stock.Reserved {
			t.Fatalf("%s: %+v", st, r)
		}
	}
	if o, err = s.Orders.ChangeStatus(ctx, o, order.StatusDelivered); err != nil {
		t.Fatal(err)
	}
	r := s.sync(t, o)
	if r.Status != stock.Consumed || s.Inventory.Quantity(s.item) != 3 || s.Inventory.Reserved(s.item) != 0 || len(s.Inventory.Consumed) != 1 {
		t.Fatalf("delivered %+v stock %v", r, s.Inventory.Quantity(s.item))
	}
	if again := s.sync(t, o); again.Version != r.Version || len(s.Inventory.Consumed) != 1 {
		t.Fatalf("consumed twice %+v", again)
	}
	if len(s.Published(t, "sales.stock.v1", "sales.stock.consume")) != 1 || len(s.Audits(t, "sales.stock.consume")) != 1 {
		t.Fatal("events or audit")
	}
}

func TestCancellingReleasesAndLineChangesFollow(t *testing.T) {
	s := newShop(t, 10)
	o := s.order(t, 4, order.StatusConfirmed)
	s.sync(t, o)

	// The line is removed by an amendment: its reservation is released.
	in := s.input(1)
	price, vat := int64(100), 2000
	in.Lines = []order.LineInput{{Description: "Frais", Quantity: 1, UnitPriceCents: &price, VATRateBP: &vat}}
	in.Reason = "plus de sweat"
	amended, err := s.Orders.Update(ctx, o, in)
	if err != nil {
		t.Fatal(err)
	}
	rs, err := s.Stock.Sync(ctx, amended)
	if err != nil || len(rs) != 1 || rs[0].Status != stock.Released || s.Inventory.Reserved(s.item) != 0 {
		t.Fatalf("line removed: %+v %v", rs, err)
	}

	// Cancelling releases what a line still holds.
	c := s.order(t, 3, order.StatusConfirmed)
	s.sync(t, c)
	if s.Inventory.Reserved(s.item) != 3 {
		t.Fatalf("reserved %v", s.Inventory.Reserved(s.item))
	}
	c, err = s.Orders.ChangeStatus(ctx, c, order.StatusCancelled)
	if err != nil {
		t.Fatal(err)
	}
	if r := s.sync(t, c); r.Status != stock.Released || s.Inventory.Reserved(s.item) != 0 {
		t.Fatalf("cancelled %+v", r)
	}
}

func TestInventoryFailuresAreKeptAndRetried(t *testing.T) {
	s := newShop(t, 10)
	o := s.order(t, 4, order.StatusConfirmed)

	s.Inventory.Fail = problem.Unavailable("inventory unavailable")
	r := s.sync(t, o)
	if r.Status != stock.Failed || r.Error != "unavailable" || r.Held != 0 {
		t.Fatalf("failed %+v", r)
	}
	if sum := stock.Summarize([]stock.Reservation{r}); sum.Failed != 1 {
		t.Fatalf("summary %+v", sum)
	}
	s.Inventory.Fail = nil
	if r = s.sync(t, o); r.Status != stock.Reserved || r.Error != "" || r.Held != 4 {
		t.Fatalf("retried %+v", r)
	}

	// A failing release keeps the record open for the next sync.
	s.Inventory.Fail = errors.New("boom")
	c, err := s.Orders.ChangeStatus(ctx, o, order.StatusCancelled)
	if err != nil {
		t.Fatal(err)
	}
	if r = s.sync(t, c); r.Status != stock.Failed || s.Inventory.Reserved(s.item) != 4 {
		t.Fatalf("release failed %+v", r)
	}
	s.Inventory.Fail = nil
	if r = s.sync(t, c); r.Status != stock.Released || s.Inventory.Reserved(s.item) != 0 {
		t.Fatalf("release retried %+v", r)
	}
}

func TestItemsThatAreNotConsumables(t *testing.T) {
	s := newShop(t, 10)
	s.Inventory.NotConsumable[s.item] = true
	r := s.sync(t, s.order(t, 2, order.StatusConfirmed))
	if r.Status != stock.Failed || r.Error != "not_consumable" {
		t.Fatalf("record %+v", r)
	}
}

func TestNeedFailuresAreRetried(t *testing.T) {
	s := newShop(t, 1)
	o, err := s.Orders.CreateProject(ctx, s.order(t, 3, order.StatusConfirmed), "")
	if err != nil {
		t.Fatal(err)
	}
	s.Projects.FailNeed = errors.New("projects down")
	if r := s.sync(t, o); r.NeedID != "" || r.Status != stock.Short {
		t.Fatalf("first %+v", r)
	}
	if r := s.sync(t, o); r.NeedID == "" || len(s.Projects.Needs) != 1 {
		t.Fatalf("retry %+v", r)
	}
}
