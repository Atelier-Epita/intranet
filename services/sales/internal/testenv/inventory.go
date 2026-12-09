package testenv

import (
	"context"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
)

// Inventory is a fake inventory: consumables with a stock, their reservations and injectable
// failures.
type Inventory struct {
	mu sync.Mutex
	// Stock is the quantity on hand by item; an item that is not there does not exist.
	Stock map[string]float64
	// Held are the reservations by item and key.
	Held map[string]map[string]float64
	// Consumed lists the keys consumed, in order.
	Consumed []string
	// Fail makes every call fail with this error.
	Fail error
	// NotConsumable lists the items that are not consumables.
	NotConsumable map[string]bool
}

// NewInventory returns an empty fake.
func NewInventory() *Inventory {
	return &Inventory{Stock: map[string]float64{}, Held: map[string]map[string]float64{}, NotConsumable: map[string]bool{}}
}

// SetStock registers an item with its quantity.
func (i *Inventory) SetStock(item string, quantity float64) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.Stock[item] = quantity
}

// Reserved is the quantity held for an item.
func (i *Inventory) Reserved(item string) float64 {
	i.mu.Lock()
	defer i.mu.Unlock()
	n := 0.0
	for _, q := range i.Held[item] {
		n += q
	}
	return n
}

// Quantity is the stock on hand of an item.
func (i *Inventory) Quantity(item string) float64 {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.Stock[item]
}

func (i *Inventory) check(item string) error {
	switch {
	case i.Fail != nil:
		return i.Fail
	case i.NotConsumable[item]:
		return problem.Conflict("not_consumable", "only consumables have a stock")
	}
	if _, ok := i.Stock[item]; !ok {
		return problem.NotFound("item_not_found", "item not found")
	}
	return nil
}

// Reserve implements stock.Inventory with the partial semantics of the real service.
func (i *Inventory) Reserve(_ context.Context, item, key string, quantity float64, _ string) (stock.Held, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.check(item); err != nil {
		return stock.Held{}, err
	}
	others := 0.0
	for k, q := range i.Held[item] {
		if k != key {
			others += q
		}
	}
	room := max(i.Stock[item]-others, 0)
	h := stock.Held{Key: key, Requested: quantity, Held: min(quantity, room)}
	h.Short = quantity - h.Held
	if i.Held[item] == nil {
		i.Held[item] = map[string]float64{}
	}
	if h.Held > 0 {
		i.Held[item][key] = h.Held
	} else {
		delete(i.Held[item], key)
	}
	return h, nil
}

// Release implements stock.Inventory.
func (i *Inventory) Release(_ context.Context, item, key string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.check(item); err != nil {
		return err
	}
	delete(i.Held[item], key)
	return nil
}

// Consume implements stock.Inventory.
func (i *Inventory) Consume(_ context.Context, item, key, _ string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.check(item); err != nil {
		return err
	}
	q, ok := i.Held[item][key]
	if !ok {
		return nil
	}
	i.Stock[item] -= q
	delete(i.Held[item], key)
	i.Consumed = append(i.Consumed, key)
	return nil
}

var _ stock.Inventory = (*Inventory)(nil)
