package item

import (
	"context"
	"math"
	"net/http"
	"strconv"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Receipt is a received purchase line (finance.purchase.received).
type Receipt struct {
	PurchaseID string
	LineID     string
	ProjectID  string
	// Quantity is in item units; UnitCost (euros, excluding VAT) is optional.
	Quantity float64
	UnitCost *float64
	// Seq is the receipt sequence of the purchase (partial receipts); 0 for events published
	// before partial receipts existed.
	Seq int
}

// ReceiptReference is the stock movement reference of a purchase line and receipt (idempotency
// key): "purchase:<id>:<line>:<seq>", or the legacy "purchase:<id>:<line>" when seq is 0 so
// that redelivered legacy events are still recognised.
func ReceiptReference(purchaseID, lineID string, seq int) string {
	ref := "purchase:" + purchaseID + ":" + lineID
	if seq > 0 {
		ref += ":" + strconv.Itoa(seq)
	}
	return ref
}

// averageCost returns the weighted average unit cost after receiving qty at cost (rounded to
// 1/10000 euro); the received cost is used when the previous stock or cost is unknown.
func averageCost(stock float64, old *float64, qty, cost float64) float64 {
	if old == nil || stock <= 0 {
		return cost
	}
	return math.Round((stock**old+qty*cost)/(stock+qty)*1e4) / 1e4
}

// received reports whether the movement of reference ref was already applied to the item.
func (s *Service) received(ctx context.Context, id, ref string) (bool, error) {
	n, err := mongox.Primary(s.Store.EventLog).CountDocuments(ctx, bson.D{
		{Key: "aggregate_id", Value: id}, {Key: "type", Value: EventStockMoved}, {Key: "data.reference", Value: ref}})
	if err != nil {
		return false, unavailable(err)
	}
	return n > 0, nil
}

// Receive adds received stock to a consumable once per purchase line and receipt, and updates its unit
// cost (weighted average). It returns false when nothing was applied: already received, unknown,
// deleted or non-consumable item (the receipt is then ignored).
func (s *Service) Receive(ctx context.Context, id string, r Receipt) (bool, error) {
	if r.Quantity <= 0 || math.IsInf(r.Quantity, 0) || math.IsNaN(r.Quantity) || r.UnitCost != nil && *r.UnitCost < 0 {
		return false, nil
	}
	ref := ReceiptReference(r.PurchaseID, r.LineID, r.Seq)
	return retry(func() (bool, error) {
		it, err := s.loadLive(ctx, id)
		if err != nil || !it.IsConsumable() {
			if err != nil && problem.From(err).Status >= http.StatusInternalServerError {
				return false, err
			}
			return false, nil
		}
		if done, err := s.received(ctx, id, ref); err != nil || done {
			return false, err
		}
		stock := *it.Quantity
		var changes []eventstore.Change
		if r.UnitCost != nil {
			cost := averageCost(stock, it.UnitCost, r.Quantity, *r.UnitCost)
			if it.UnitCost == nil || *it.UnitCost != cost {
				it.UnitCost = &cost
				changes = append(changes, eventstore.Change{Type: EventUpdated, Data: UpdatedData{Changed: []string{"unit_cost"}, Fields: it.Fields}})
			}
		}
		it.setQuantity(round(stock + r.Quantity))
		data := StockMovedData{ItemID: it.ID, SiteID: it.SiteID, Type: MoveIn, Quantity: r.Quantity, Delta: r.Quantity,
			Balance: *it.Quantity, Unit: it.Unit, UnitCost: it.UnitCost, ProjectID: r.ProjectID, Reference: ref, Reason: "Réception achat"}
		changes = append([]eventstore.Change{{Type: EventStockMoved, Data: data}}, changes...)
		err = s.save(ctx, &it, "inventory.stock.in", changes...)
		return err == nil, err
	})
}
