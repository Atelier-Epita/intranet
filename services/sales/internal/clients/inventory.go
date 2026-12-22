package clients

import (
	"cmp"
	"context"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
)

// Inventory holds, releases and consumes the stock of the items sold by orders.
type Inventory struct{ peer }

// NewInventory returns a client of the inventory API at base.
func NewInventory(base string) *Inventory {
	return &Inventory{newPeer("inventory", base, "inventory refused the stock reservation", refusedStock)}
}

// refusedStock keeps the problem code of inventory (item_not_found, not_consumable…).
func refusedStock(status int, why problem.Problem) error {
	if status == http.StatusNotFound {
		return problem.NotFound(cmp.Or(why.Code, "inventory_not_found"), "inventory resource not found")
	}
	return problem.Conflict(cmp.Or(why.Code, "inventory_rejected"), "inventory rejected the request")
}

func (i *Inventory) post(ctx context.Context, item, action string, in, out any) error {
	return i.call(ctx, http.MethodPost, "/v1/inventory/items/"+url.PathEscape(item)+"/reservations"+action, in, out)
}

// Reserve sets the reservation of key, holding what is available when the stock is short.
func (i *Inventory) Reserve(ctx context.Context, item, key string, quantity float64, reason string) (stock.Held, error) {
	var out stock.Held
	err := i.post(ctx, item, "", map[string]any{"key": key, "quantity": quantity, "reason": reason, "partial": true}, &out)
	return out, err
}

// Release ends the reservation of key without a movement.
func (i *Inventory) Release(ctx context.Context, item, key string) error {
	return i.post(ctx, item, "/release", map[string]string{"key": key}, nil)
}

// Consume takes the held quantity out of the stock; a reservation that is not there is not an error.
func (i *Inventory) Consume(ctx context.Context, item, key, reason string) error {
	err := i.post(ctx, item, "/consume", map[string]string{"key": key, "reason": reason}, nil)
	if err != nil && problem.From(err).Code == "reservation_not_found" {
		return nil
	}
	return err
}
