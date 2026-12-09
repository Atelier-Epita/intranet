package item

import (
	"context"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// MaxReservations bounds the open reservations of one consumable.
const MaxReservations = 200

// Reservation holds a quantity of a consumable for a use, identified by an opaque key (for
// example a sales order line). It is part of the item, so availability is checked and updated
// atomically with the stock.
type Reservation struct {
	Key       string    `bson:"key" json:"key"`
	Quantity  float64   `bson:"quantity" json:"quantity"`
	Reason    string    `bson:"reason,omitempty" json:"reason,omitempty"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// ReserveInput sets the reservation of Key to Quantity (zero releases it).
type ReserveInput struct {
	Key      string  `json:"key"`
	Quantity float64 `json:"quantity"`
	Reason   string  `json:"reason"`
	// Partial holds what is available instead of failing when the stock is short.
	Partial bool `json:"partial"`
}

// KeyInput names a reservation.
type KeyInput struct {
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

// Held is the outcome of a reservation: what is held and what is missing.
type Held struct {
	Key       string  `json:"key"`
	Requested float64 `json:"requested"`
	Held      float64 `json:"held"`
	Short     float64 `json:"short"`
}

// Validate checks a reservation request.
func (r ReserveInput) Validate() error {
	f := fieldErrors{}
	f.check(validKey(r.Key), "key", "required")
	f.check(!math.IsNaN(r.Quantity) && !math.IsInf(r.Quantity, 0) && r.Quantity >= 0 && r.Quantity < 1e12, "quantity", "number")
	f.check(maxLen(r.Reason, 500), "reason", "max")
	return f.err()
}

// Validate checks a key.
func (k KeyInput) Validate() error {
	f := fieldErrors{}
	f.check(validKey(k.Key), "key", "required")
	f.check(maxLen(k.Reason, 500), "reason", "max")
	return f.err()
}

func validKey(k string) bool { return k != "" && maxLen(k, 128) }

var (
	errNoReservation = problem.NotFound("reservation_not_found", "reservation not found")
	errTooMany       = problem.Conflict("too_many_reservations", "too many open reservations on this item")
)

// total is the quantity held by the reservations.
func total(rs []Reservation) float64 {
	n := 0.0
	for _, r := range rs {
		n += r.Quantity
	}
	return round(n)
}

// without returns the reservations other than key.
func (it Item) without(key string) []Reservation {
	return slices.DeleteFunc(slices.Clone(it.Reservations), func(r Reservation) bool { return r.Key == key })
}

func (it Item) held(key string) float64 {
	for _, r := range it.Reservations {
		if r.Key == key {
			return r.Quantity
		}
	}
	return 0
}

// setReservations replaces the reservations and the reserved total.
func (it *Item) setReservations(rs []Reservation) {
	it.Reservations, it.Reserved = rs, nil
	if len(rs) == 0 {
		it.Reservations = nil
		return
	}
	n := total(rs)
	it.Reserved = &n
}

// Available is the quantity not held by a reservation (zero for an item without a stock).
func (it Item) Available() float64 {
	if it.Quantity == nil {
		return 0
	}
	return round(*it.Quantity - total(it.Reservations))
}

// Reserve sets the reservation of in.Key and reports what is held. Without Partial a request
// above the available stock fails with insufficient_stock.
func (s *Service) Reserve(ctx context.Context, id string, in ReserveInput) (Item, Held, error) {
	if err := in.Validate(); err != nil {
		return Item{}, Held{}, err
	}
	var it Item
	var h Held
	err := retry(func() error {
		var err error
		it, h, err = s.reserve(ctx, id, in)
		return err
	})
	return it, h, err
}

func (s *Service) reserve(ctx context.Context, id string, in ReserveInput) (Item, Held, error) {
	it, err := s.loadLive(ctx, id)
	if err != nil {
		return it, Held{}, err
	}
	if !it.IsConsumable() {
		return it, Held{}, problem.Conflict("not_consumable", "only consumables have a stock")
	}
	rest := it.without(in.Key)
	room := round(math.Max(*it.Quantity-total(rest), 0))
	h := Held{Key: in.Key, Requested: in.Quantity, Held: in.Quantity}
	if in.Quantity > room {
		if !in.Partial {
			return it, h, errInsufficient
		}
		h.Held = room
	}
	h.Short = round(in.Quantity - h.Held)
	if h.Held == it.held(in.Key) {
		return it, h, nil
	}
	if h.Held > 0 {
		if len(rest) >= MaxReservations {
			return it, h, errTooMany
		}
		now := s.now()
		r := Reservation{Key: in.Key, Quantity: h.Held, Reason: in.Reason, CreatedAt: now, UpdatedAt: now}
		for _, old := range it.Reservations {
			if old.Key == in.Key {
				r.CreatedAt = old.CreatedAt
			}
		}
		rest = append(rest, r)
	}
	expected := it.Version
	it.setReservations(rest)
	data := StockReservedData{ItemID: it.ID, SiteID: it.SiteID, Key: in.Key, Requested: in.Quantity, Held: h.Held,
		Reserved: total(rest), Unit: it.Unit}
	err = s.save(ctx, &it, expected, "inventory.stock.reserve", eventstore.Change{Type: EventStockReserved, Data: data})
	return it, h, err
}

// Release ends the reservation of key without a movement; releasing a missing one is a no-op.
func (s *Service) Release(ctx context.Context, id string, in KeyInput) (Item, error) {
	if err := in.Validate(); err != nil {
		return Item{}, err
	}
	var it Item
	err := retry(func() error {
		var err error
		it, err = s.release(ctx, id, in.Key)
		return err
	})
	return it, err
}

func (s *Service) release(ctx context.Context, id, key string) (Item, error) {
	it, err := s.loadLive(ctx, id)
	if err != nil {
		return it, err
	}
	held := it.held(key)
	if held == 0 {
		return it, nil
	}
	expected := it.Version
	it.setReservations(it.without(key))
	data := StockReleasedData{ItemID: it.ID, SiteID: it.SiteID, Key: key, Released: held, Reserved: total(it.Reservations), Unit: it.Unit}
	err = s.save(ctx, &it, expected, "inventory.stock.release", eventstore.Change{Type: EventStockReleased, Data: data})
	return it, err
}

// Consume turns the reservation of key into a stock out of the held quantity.
func (s *Service) Consume(ctx context.Context, id string, in KeyInput) (Item, StockMovedData, error) {
	if err := in.Validate(); err != nil {
		return Item{}, StockMovedData{}, err
	}
	var it Item
	var data StockMovedData
	err := retry(func() error {
		var err error
		it, data, err = s.consume(ctx, id, in)
		return err
	})
	return it, data, err
}

func (s *Service) consume(ctx context.Context, id string, in KeyInput) (Item, StockMovedData, error) {
	it, err := s.loadLive(ctx, id)
	if err != nil {
		return it, StockMovedData{}, err
	}
	held := it.held(in.Key)
	if held == 0 {
		return it, StockMovedData{}, errNoReservation
	}
	it, data, err := s.move(ctx, it, Movement{Type: MoveOut, Quantity: held, Reason: in.Reason, Reference: in.Key}, in.Key)
	if errors.Is(err, errInsufficient) {
		return it, data, problem.Conflict("insufficient_stock", "the stock no longer covers the reservation")
	}
	return it, data, err
}
