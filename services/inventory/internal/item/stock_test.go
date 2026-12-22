package item_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/sites"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestMovementValidate(t *testing.T) {
	bad := []item.Movement{{Type: "x", Quantity: 1}, {Type: item.MoveIn}, {Type: item.MoveOut, Quantity: -1},
		{Type: item.MoveAdjust}, {Type: item.MoveIn, Quantity: 1, ProjectID: "a b"}}
	for i, m := range bad {
		if m.Validate() == nil {
			t.Errorf("movement %d accepted", i)
		}
	}
}

func TestStock(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	in := consumable("Fil PLA", 10)
	in.LowStockThreshold = new(3.0)
	c := mustCreate(t, e, in)
	move := func(m item.Movement) (item.Item, error) {
		out, err := e.Items.MoveStock(ctx, c.ID, m)
		return out.Item, err
	}
	// Alerts are disabled by default: crossing emits no event.
	if it, err := move(item.Movement{Type: item.MoveOut, Quantity: 8, ProjectID: "p1", Reference: "r1"}); err != nil || !it.LowStock {
		t.Fatalf("out: %+v %v", it, err)
	}
	if _, err := move(item.Movement{Type: item.MoveOut, Quantity: 5}); code(err) != "insufficient_stock" {
		t.Fatal(err)
	}
	if _, err := move(item.Movement{Type: item.MoveIn, Quantity: 10}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Sites.Put(ctx, sites.Settings{SiteID: "paris", LowStockAlerts: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := move(item.Movement{Type: item.MoveOut, Quantity: 10, ProjectID: "p1"}); err != nil {
		t.Fatal(err)
	}
	// Still below the threshold: no second alert.
	it, err := move(item.Movement{Type: item.MoveAdjust, Quantity: -4, Reason: "inventaire"})
	if err != nil || *it.Quantity != -2 {
		t.Fatalf("adjust: %+v %v", it, err)
	}
	if _, err := move(item.Movement{Type: item.MoveOut, Quantity: 1, Version: new(int64(1))}); code(err) != "version_mismatch" {
		t.Fatal(err)
	}
	if _, err := move(item.Movement{Type: "bad"}); err == nil {
		t.Fatal("bad movement accepted")
	}
	stock := e.EventTypes(t, "inventory.stock.v1")
	low := 0
	for _, s := range stock {
		if s == item.EventStockLow {
			low++
		}
	}
	if low != 1 || len(stock) != 5 {
		t.Fatalf("stock events %v", stock)
	}
	tl := mustCreate(t, e, tool("Pince"))
	if _, err := e.Items.MoveStock(ctx, tl.ID, item.Movement{Type: item.MoveIn, Quantity: 1}); code(err) != "not_consumable" {
		t.Fatal(err)
	}

	ms, err := e.Items.Movements(ctx, c.ID, "", 2)
	if err != nil || len(ms) != 2 || ms[0].Type != item.MoveAdjust || ms[0].ActorID != testenv.User {
		t.Fatalf("movements %+v %v", ms, err)
	}
	older, err := e.Items.Movements(ctx, c.ID, ms[1].ID, 10)
	if err != nil || len(older) != 2 {
		t.Fatalf("older movements %d %v", len(older), err)
	}

	costs, err := e.Items.ProjectCosts(ctx, "p1", authzclient.Scope{All: true})
	if err != nil || costs.Total != 9 || len(costs.Lines) != 1 || costs.Lines[0].Name != "Fil PLA" || costs.Lines[0].Quantity != 18 {
		t.Fatalf("costs %+v %v", costs, err)
	}
	none, err := e.Items.ProjectCosts(ctx, "p1", authzclient.Scope{Sites: []string{"strasbourg"}})
	if err != nil || none.Total != 0 || len(none.Lines) != 0 {
		t.Fatalf("scoped costs %+v %v", none, err)
	}
	if len(e.Audits(t, "inventory.stock.adjust")) != 1 || len(e.Audits(t, "inventory.stock.out")) != 2 || len(e.Audits(t, "inventory.stock.in")) != 1 {
		t.Fatal("a movement is not audited")
	}
}
