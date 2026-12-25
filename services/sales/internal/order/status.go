package order

import (
	"context"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// next maps each status to the statuses it may move to (cancellation apart).
var next = map[string]string{
	StatusDraft:        StatusConfirmed,
	StatusConfirmed:    StatusInProduction,
	StatusInProduction: StatusReady,
	StatusReady:        StatusDelivered,
	StatusDelivered:    StatusClosed,
}

// Transition permissions: confirming and cancelling have their own permission, the other
// moves need the update permission.
const (
	PermRead    = "sales.order.read"
	PermCreate  = "sales.order.create"
	PermUpdate  = "sales.order.update"
	PermDelete  = "sales.order.delete"
	PermConfirm = "sales.order.confirm"
	PermCancel  = "sales.order.cancel"
)

// TransitionPermission returns the permission needed to move an order to status to.
func TransitionPermission(to string) string {
	switch to {
	case StatusConfirmed:
		return PermConfirm
	case StatusCancelled:
		return PermCancel
	}
	return PermUpdate
}

// Next returns the next status of the workflow, "" when there is none.
func (o Order) Next() string {
	if o.DeletedAt != nil {
		return ""
	}
	return next[o.Status]
}

// CanMove reports whether o may move to status to. A delivered order can no longer be cancelled.
func (o Order) CanMove(to string) bool {
	if to == StatusCancelled {
		return o.Editable() && o.Status != StatusDelivered
	}
	return to != "" && o.Next() == to
}

// ChangeStatus moves o to status to. Confirming needs a customer, at least one line, and the
// required options and personalisations.
func (s *Service) ChangeStatus(ctx context.Context, o Order, to string) (Order, error) {
	if !slices.Contains(Statuses, to) {
		return o, problem.Validation(map[string]string{"status": "oneof"})
	}
	if !o.CanMove(to) {
		return o, problem.Conflict("invalid_transition", "the order cannot move from "+o.Status+" to "+to)
	}
	if to == StatusConfirmed {
		f := map[string]string{}
		if o.CustomerID == "" {
			f["customer_id"] = "required"
		}
		if len(o.Lines) == 0 {
			f["lines"] = "count"
		}
		if err := s.checkComplete(ctx, o, Order{}, f); err != nil {
			return o, err
		}
		if err := problem.Invalid(f); err != nil {
			return o, err
		}
		o.ConfirmedAt = new(s.Clock.Now())
	}
	if to == StatusCancelled && slices.ContainsFunc(o.Documents, func(d Document) bool { return d.Status == DocPending }) {
		return o, problem.Conflict("document_pending", "a document is being generated, retry in a moment")
	}
	o.Status = to
	o.Version++
	action, event := "status", "status_changed"
	switch to {
	case StatusConfirmed:
		action, event = "confirm", "confirmed"
	case StatusCancelled:
		action, event = "cancel", "cancelled"
	}
	return o, s.put(ctx, &o, write{action: action, event: event})
}

// ReceiptInput records what the customer brought for a customer-supplied line.
type ReceiptInput struct {
	ReceivedQuantity int64    `json:"received_quantity"`
	Notes            string   `json:"notes"`
	FileIDs          []string `json:"file_ids"`
}

// Receive records the receipt of the goods of a customer-supplied line.
func (s *Service) Receive(ctx context.Context, o Order, lineID string, in ReceiptInput) (Order, error) {
	i := slices.IndexFunc(o.Lines, func(l Line) bool { return l.ID == lineID })
	switch {
	case i < 0:
		return o, problem.NotFound("line_not_found", "order line not found")
	case !o.Editable():
		return o, problem.Conflict("order_locked", "closed or cancelled orders cannot change")
	case o.Lines[i].Sourcing != SourcingCustomerSupplied:
		return o, problem.Conflict("line_not_customer_supplied", "only customer-supplied lines are received")
	}
	in.Notes = strings.TrimSpace(in.Notes)
	f := map[string]string{}
	if in.ReceivedQuantity < 0 || in.ReceivedQuantity > o.Lines[i].Quantity {
		f["received_quantity"] = "range"
	}
	if len([]rune(in.Notes)) > MaxText {
		f["notes"] = "max"
	}
	if len(in.FileIDs) > MaxFiles || slices.ContainsFunc(in.FileIDs, func(id string) bool { return !ids.Valid(id) }) {
		f["file_ids"] = "invalid"
	}
	if err := newFileCheck(s.Files, o.Lines).readable(ctx, in.FileIDs, "file_ids", f); err != nil {
		return o, err
	}
	if err := problem.Invalid(f); err != nil {
		return o, err
	}
	l := &o.Lines[i]
	l.ReceivedQuantity, l.ReceiptNotes, l.ReceiptFileIDs = in.ReceivedQuantity, in.Notes, in.FileIDs
	o.Version++
	return o, s.put(ctx, &o, write{action: "receive", event: "received"})
}

// CanProduce reports whether the project of o can be created.
func (o Order) CanProduce() bool {
	return o.DeletedAt == nil && (o.Status == StatusConfirmed || o.Status == StatusInProduction || o.Status == StatusReady)
}
