package stock_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/stock"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

func TestPoster(t *testing.T) {
	inv := testenv.NewInventory()
	inv.Add(clients.Item{ID: "c", Kind: "consumable", Unit: "m"})
	inv.Add(clients.Item{ID: "t", Kind: "tool"})
	p := &stock.Poster{Inventory: inv}
	ctx := context.Background()
	for id, want := range map[string]string{"c": "", "t": stock.ErrCodeRejected, "x": stock.ErrCodeNotFound} {
		if _, code, err := p.Consumable(ctx, id); err != nil || code != want {
			t.Errorf("%s: %q %v", id, code, err)
		}
	}
	inv.ItemErr = errors.New("down")
	if _, _, err := p.Consumable(ctx, "c"); err == nil {
		t.Fatal("error swallowed")
	}
	line := model.StockLine{ItemID: "c", Quantity: 1.0000001, Reference: "r1", Status: model.StockPending}
	for err, want := range map[error]string{
		clients.ErrForbidden: model.StockFailed, clients.ErrRejected: model.StockFailed,
		clients.ErrNotFound: model.StockFailed, problem.Unavailable("down"): model.StockPending,
	} {
		inv.MoveErr = err
		if got := p.Post(ctx, line, "", "", false, false); got.Status != want {
			t.Errorf("%v: %+v", err, got)
		}
	}
	inv.MoveErr = nil
	if got := p.Post(ctx, line, "p", "why", true, true); got.Status != model.StockDone || inv.Moved()[0].Movement.Quantity != 1 {
		t.Fatalf("post: %+v %+v", got, inv.Moved())
	}
	if got := p.Post(ctx, line, "p", "why", true, true); got.Status != model.StockDone || len(inv.Moved()) != 1 {
		t.Fatal("reference not checked")
	}
	inv.HasErr = problem.Unavailable("down")
	if got := p.Post(ctx, line, "", "", true, false); got.Status != model.StockPending {
		t.Fatalf("check failure: %+v", got)
	}
}
