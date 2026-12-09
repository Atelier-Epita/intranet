package testenv_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

func TestFakeInventoryHoldsWhatIsAvailable(t *testing.T) {
	ctx := context.Background()
	inv := testenv.NewInventory()
	inv.SetStock("i1", 10)

	h, err := inv.Reserve(ctx, "i1", "a", 6, "")
	if err != nil || h.Held != 6 || h.Short != 0 {
		t.Fatalf("first hold %+v %v", h, err)
	}
	// A second key only gets what is left; the same key is replaced, not added.
	if h, _ = inv.Reserve(ctx, "i1", "b", 6, ""); h.Held != 4 || h.Short != 2 || inv.Reserved("i1") != 10 {
		t.Fatalf("partial hold %+v reserved %v", h, inv.Reserved("i1"))
	}
	if h, _ = inv.Reserve(ctx, "i1", "a", 3, ""); h.Held != 3 || inv.Reserved("i1") != 7 {
		t.Fatalf("replaced hold %+v reserved %v", h, inv.Reserved("i1"))
	}
	// Nothing left to hold: the key ends up without a reservation.
	inv.SetStock("i2", 0)
	if h, _ = inv.Reserve(ctx, "i2", "a", 2, ""); h.Held != 0 || h.Short != 2 || inv.Reserved("i2") != 0 {
		t.Fatalf("empty stock %+v", h)
	}

	if err := inv.Release(ctx, "i1", "b"); err != nil || inv.Reserved("i1") != 3 {
		t.Fatalf("release %v %v", err, inv.Reserved("i1"))
	}
	if err := inv.Consume(ctx, "i1", "a", ""); err != nil || inv.Quantity("i1") != 7 || inv.Reserved("i1") != 0 || len(inv.Consumed) != 1 {
		t.Fatalf("consume %v quantity %v", err, inv.Quantity("i1"))
	}
	// Consuming what is not held changes nothing.
	if err := inv.Consume(ctx, "i1", "a", ""); err != nil || inv.Quantity("i1") != 7 || len(inv.Consumed) != 1 {
		t.Fatalf("second consume %v", err)
	}
}

func TestFakeInventoryFailures(t *testing.T) {
	ctx := context.Background()
	inv := testenv.NewInventory()
	inv.SetStock("i1", 1)
	inv.NotConsumable["tool"] = true
	inv.Stock["tool"] = 1

	if _, err := inv.Reserve(ctx, "missing", "k", 1, ""); err == nil {
		t.Fatal("an unknown item must fail")
	}
	if _, err := inv.Reserve(ctx, "tool", "k", 1, ""); err == nil {
		t.Fatal("a tool has no stock")
	}
	if err := inv.Release(ctx, "tool", "k"); err == nil {
		t.Fatal("release of a tool")
	}
	if err := inv.Consume(ctx, "tool", "k", ""); err == nil {
		t.Fatal("consume of a tool")
	}
	boom := errors.New("boom")
	inv.Fail = boom
	if _, err := inv.Reserve(ctx, "i1", "k", 1, ""); !errors.Is(err, boom) {
		t.Fatalf("injected failure: %v", err)
	}
}
