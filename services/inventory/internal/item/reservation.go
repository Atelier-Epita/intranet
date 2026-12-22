package item

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/valid"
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

// Reserved is the outcome of a reservation: what is held and what is missing.
type Reserved struct {
	Item      Item    `json:"item"`
	Key       string  `json:"key"`
	Requested float64 `json:"requested"`
	Held      float64 `json:"held"`
	Short     float64 `json:"short"`
}

// Validate checks a reservation request.
func (r ReserveInput) Validate() error {
	f := valid.Fields{}
	f.Check(validKey(r.Key), "key", "required")
	f.Check(finite(r.Quantity) && r.Quantity >= 0, "quantity", "number")
	f.Check(valid.Max(r.Reason, 500), "reason", "max")
	return f.Err()
}

// Validate checks a key.
func (k KeyInput) Validate() error {
	f := valid.Fields{}
	f.Check(validKey(k.Key), "key", "required")
	f.Check(valid.Max(k.Reason, 500), "reason", "max")
	return f.Err()
}

func validKey(k string) bool { return k != "" && valid.Max(k, 128) }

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

// held returns the reservation of key (zero when missing).
func (it Item) held(key string) Reservation {
	if i := slices.IndexFunc(it.Reservations, func(r Reservation) bool { return r.Key == key }); i >= 0 {
		return it.Reservations[i]
	}
	return Reservation{}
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
func (s *Service) Reserve(ctx context.Context, id string, in ReserveInput) (Reserved, error) {
	if err := in.Validate(); err != nil {
		return Reserved{}, err
	}
	return retry(func() (Reserved, error) { return s.reserve(ctx, id, in) })
}

func (s *Service) reserve(ctx context.Context, id string, in ReserveInput) (Reserved, error) {
	it, err := s.loadLive(ctx, id)
	if err != nil {
		return Reserved{}, err
	}
	if !it.IsConsumable() {
		return Reserved{}, errNotConsumable
	}
	rest, old := it.without(in.Key), it.held(in.Key)
	held := min(in.Quantity, round(max(*it.Quantity-total(rest), 0)))
	if held < in.Quantity && !in.Partial {
		return Reserved{}, errInsufficient
	}
	out := Reserved{Item: it, Key: in.Key, Requested: in.Quantity, Held: held, Short: round(in.Quantity - held)}
	if held == old.Quantity {
		return out, nil
	}
	if held > 0 {
		if len(rest) >= MaxReservations {
			return Reserved{}, errTooMany
		}
		r := Reservation{Key: in.Key, Quantity: held, Reason: in.Reason, CreatedAt: old.CreatedAt, UpdatedAt: s.Clock.Now()}
		if old.Key == "" {
			r.CreatedAt = r.UpdatedAt
		}
		rest = append(rest, r)
	}
	out.Item.setReservations(rest)
	data := StockReservedData{ItemID: it.ID, SiteID: it.SiteID, Key: in.Key, Requested: in.Quantity, Held: held,
		Reserved: total(rest), Unit: it.Unit}
	err = s.save(ctx, &out.Item, "inventory.stock.reserve", eventstore.Change{Type: EventStockReserved, Data: data})
	return out, err
}

// Release ends the reservation of key without a movement; releasing a missing one is a no-op.
func (s *Service) Release(ctx context.Context, id string, in KeyInput) (Item, error) {
	if err := in.Validate(); err != nil {
		return Item{}, err
	}
	return retry(func() (Item, error) {
		it, err := s.loadLive(ctx, id)
		held := it.held(in.Key).Quantity
		if err != nil || held == 0 {
			return it, err
		}
		it.setReservations(it.without(in.Key))
		data := StockReleasedData{ItemID: it.ID, SiteID: it.SiteID, Key: in.Key, Released: held, Reserved: total(it.Reservations), Unit: it.Unit}
		err = s.save(ctx, &it, "inventory.stock.release", eventstore.Change{Type: EventStockReleased, Data: data})
		return it, err
	})
}

// Consume turns the reservation of key into a stock out of the held quantity.
func (s *Service) Consume(ctx context.Context, id string, in KeyInput) (Moved, error) {
	if err := in.Validate(); err != nil {
		return Moved{}, err
	}
	return retry(func() (Moved, error) {
		it, err := s.loadLive(ctx, id)
		if err != nil {
			return Moved{}, err
		}
		held := it.held(in.Key).Quantity
		if held == 0 {
			return Moved{}, errNoReservation
		}
		out, err := s.move(ctx, it, Movement{Type: MoveOut, Quantity: held, Reason: in.Reason, Reference: in.Key}, in.Key)
		if errors.Is(err, errInsufficient) {
			err = problem.Conflict("insufficient_stock", "the stock no longer covers the reservation")
		}
		return out, err
	})
}
