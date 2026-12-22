package item_test

import (
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestReservationValidate(t *testing.T) {
	long := string(make([]rune, 129))
	for i, in := range []item.ReserveInput{{}, {Key: "k", Quantity: -1}, {Key: long, Quantity: 1}, {Key: "k", Quantity: 1e12}} {
		if in.Validate() == nil {
			t.Errorf("reservation %d accepted", i)
		}
	}
	if (item.KeyInput{}).Validate() == nil || (item.KeyInput{Key: "k", Reason: string(make([]rune, 501))}).Validate() == nil {
		t.Error("bad key accepted")
	}
	if (item.ReserveInput{Key: "k"}).Validate() != nil || (item.KeyInput{Key: "k"}).Validate() != nil {
		t.Error("good input refused")
	}
}

func TestReservations(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	c := mustCreate(t, e, consumable("Sweat blanc", 10))
	reserve := func(key string, q float64, partial bool) (item.Reserved, error) {
		return e.Items.Reserve(ctx, c.ID, item.ReserveInput{Key: key, Quantity: q, Partial: partial})
	}

	h, err := reserve("order/1", 6, false)
	if err != nil || h.Held != 6 || h.Short != 0 || *h.Item.Reserved != 6 || h.Item.Available() != 4 {
		t.Fatalf("reserve: %+v %v", h, err)
	}
	// The same key is set, not added: asking again for 6 changes nothing.
	if h, err = reserve("order/1", 6, false); err != nil || *h.Item.Reserved != 6 || len(h.Item.Reservations) != 1 {
		t.Fatalf("same: %+v %v", h, err)
	}
	if _, err := reserve("order/2", 6, false); code(err) != "insufficient_stock" {
		t.Fatal(err)
	}
	h, err = reserve("order/2", 6, true)
	if err != nil || h.Held != 4 || h.Short != 2 || *h.Item.Reserved != 10 || h.Item.Available() != 0 {
		t.Fatalf("partial: %+v %v", h, err)
	}
	// Shrinking a reservation frees the stock for the other one.
	if h, err = reserve("order/1", 2, false); err != nil || *h.Item.Reserved != 6 {
		t.Fatalf("shrink: %+v %v", h, err)
	}
	if h, err = reserve("order/2", 8, true); err != nil || h.Held != 8 || h.Short != 0 || *h.Item.Reserved != 10 {
		t.Fatalf("grow: %+v %v", h, err)
	}

	// Others cannot take what is reserved, but the free quantity stays usable.
	if _, err := e.Items.MoveStock(ctx, c.ID, item.Movement{Type: item.MoveOut, Quantity: 1}); code(err) != "stock_reserved" {
		t.Fatal(err)
	}
	m, err := e.Items.MoveStock(ctx, c.ID, item.Movement{Type: item.MoveIn, Quantity: 5})
	if err != nil || m.Item.Available() != 5 {
		t.Fatalf("in: %+v %v", m, err)
	}
	if m, err = e.Items.MoveStock(ctx, c.ID, item.Movement{Type: item.MoveOut, Quantity: 5}); err != nil || m.Item.Available() != 0 {
		t.Fatalf("free out: %+v %v", m, err)
	}

	// Consuming writes the out movement of the held quantity and drops the reservation.
	m, err = e.Items.Consume(ctx, c.ID, item.KeyInput{Key: "order/2", Reason: "livraison"})
	if err != nil || m.Movement.Quantity != 8 || m.Movement.Reference != "order/2" || *m.Item.Quantity != 2 ||
		len(m.Item.Reservations) != 1 || *m.Item.Reserved != 2 {
		t.Fatalf("consume: %+v %v", m, err)
	}
	if _, err := e.Items.Consume(ctx, c.ID, item.KeyInput{Key: "order/2"}); code(err) != "reservation_not_found" {
		t.Fatal(err)
	}
	// Releasing frees it; releasing again is a no-op.
	it, err := e.Items.Release(ctx, c.ID, item.KeyInput{Key: "order/1"})
	if err != nil || it.Reserved != nil || it.Reservations != nil || it.Available() != 2 {
		t.Fatalf("release: %+v %v", it, err)
	}
	if _, err = e.Items.Release(ctx, c.ID, item.KeyInput{Key: "order/1"}); err != nil {
		t.Fatal(err)
	}
	// Zero releases through reserve too.
	if _, err = reserve("order/3", 1, false); err != nil {
		t.Fatal(err)
	}
	if h, err = reserve("order/3", 0, false); err != nil || h.Item.Reserved != nil {
		t.Fatalf("zero: %+v %v", h, err)
	}

	// An adjustment may go below the reservations; the consumption then fails.
	if _, err = reserve("order/4", 2, false); err != nil {
		t.Fatal(err)
	}
	if _, err = e.Items.MoveStock(ctx, c.ID, item.Movement{Type: item.MoveAdjust, Quantity: -1, Reason: "casse"}); err != nil {
		t.Fatal(err)
	}
	if _, err = e.Items.Consume(ctx, c.ID, item.KeyInput{Key: "order/4"}); code(err) != "insufficient_stock" {
		t.Fatal(err)
	}

	tl := mustCreate(t, e, tool("Pince"))
	if _, err = e.Items.Reserve(ctx, tl.ID, item.ReserveInput{Key: "k", Quantity: 1}); code(err) != "not_consumable" {
		t.Fatal(err)
	}
	if _, err = e.Items.Reserve(ctx, "missing", item.ReserveInput{Key: "k", Quantity: 1}); code(err) != "item_not_found" {
		t.Fatal(err)
	}
	stock := e.EventTypes(t, "inventory.stock.v1")
	if !slices.Contains(stock, item.EventStockReserved) || !slices.Contains(stock, item.EventStockReleased) {
		t.Fatalf("stock events %v", stock)
	}
	for action, want := range map[string]int{"inventory.stock.reserve": 7, "inventory.stock.release": 1} {
		if n := len(e.Audits(t, action)); n != want {
			t.Errorf("%d %s audit records, want %d", n, action, want)
		}
	}
}

func TestReservationLimit(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	c := mustCreate(t, e, consumable("Bouton", 1000))
	for i := range item.MaxReservations {
		if _, err := e.Items.Reserve(ctx, c.ID, item.ReserveInput{Key: "k" + string(rune('A'+i%26)) + string(rune('a'+i/26)), Quantity: 1}); err != nil {
			t.Fatal(i, err)
		}
	}
	if _, err := e.Items.Reserve(ctx, c.ID, item.ReserveInput{Key: "one-more", Quantity: 1}); code(err) != "too_many_reservations" {
		t.Fatal(err)
	}
}
