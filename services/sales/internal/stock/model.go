// Package stock reserves the stock of the resold inventory items of confirmed orders so the same
// units are not promised twice. Inventory holds the reservations (atomically with the stock);
// sales keeps one record per order line to reconcile them: it reserves on confirmation, follows
// amendments, releases on cancellation and consumes on delivery. What the stock cannot cover
// becomes a purchase need of the order's project.
package stock

import (
	"fmt"
	"time"

	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

// Type is the resource type of the reservation records (ARN segment, event and audit names).
const Type = "stock_reservation"

// Statuses of a reservation record.
const (
	// Reserved: the whole quantity is held.
	Reserved = "reserved"
	// Short: only part of it is held, the rest is a purchase need.
	Short = "short"
	// Consumed: the held stock was taken out on delivery.
	Consumed = "consumed"
	// Released: the reservation ended without consuming (cancellation, line removed).
	Released = "released"
	// Failed: inventory could not be reached or refused; Error says why and a sync retries.
	Failed = "failed"
)

// Reservation is the stock held for one order line.
type Reservation struct {
	ID      string `bson:"_id" json:"id"`
	Version int64  `bson:"version" json:"version"`
	OrderID string `bson:"order_id" json:"order_id"`
	SiteID  string `bson:"site_id" json:"site_id"`
	LineID  string `bson:"line_id" json:"line_id"`
	// ItemID is the inventory item (a consumable).
	ItemID string `bson:"item_id" json:"item_id"`
	// Quantity is what the line needs, Held what inventory holds and Missing the rest.
	Quantity int64   `bson:"quantity" json:"quantity"`
	Held     float64 `bson:"held" json:"held"`
	Missing  float64 `bson:"missing" json:"missing"`
	Status   string  `bson:"status" json:"status"`
	// NeedID is the project need opened for the missing quantity, once the project exists.
	NeedID    string    `bson:"need_id,omitempty" json:"need_id,omitempty"`
	Error     string    `bson:"error,omitempty" json:"error,omitempty"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// Open reports whether the record still has an effect in inventory (or may have).
func (r Reservation) Open() bool {
	return r.Status == Reserved || r.Status == Short || r.Status == Failed
}

// Key is the reservation key of a line in inventory.
func Key(orderID, lineID string) string {
	return fmt.Sprintf("sales:order/%s/line/%s", orderID, lineID)
}

// Want is the stock an order line needs.
type Want struct {
	LineID      string
	ItemID      string
	Quantity    int64
	Description string
}

// Wanted lists what an order needs from the stock: its resold lines linked to an inventory item.
func Wanted(o order.Order) []Want {
	var ws []Want
	for _, l := range o.Lines {
		if l.Sourcing == order.SourcingResold && l.InventoryItemID != "" && l.Quantity > 0 {
			ws = append(ws, Want{LineID: l.ID, ItemID: l.InventoryItemID, Quantity: l.Quantity, Description: l.Description})
		}
	}
	return ws
}

// Summary totals the reservations of an order.
type Summary struct {
	Lines   int     `json:"lines"`
	Held    float64 `json:"held"`
	Missing float64 `json:"missing"`
	Failed  int     `json:"failed"`
}

// Summarize totals the open and consumed records.
func Summarize(rs []Reservation) Summary {
	var s Summary
	for _, r := range rs {
		if r.Status == Released {
			continue
		}
		s.Lines++
		s.Held += r.Held
		s.Missing += r.Missing
		if r.Status == Failed {
			s.Failed++
		}
	}
	return s
}
