package production

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/label"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Label print limits.
const (
	MaxCopies      = 50
	MaxPrintedItem = 200
)

// QRURL returns the URL encoded in the QR code of a label (the intranet resolves the code).
func (s *Service) QRURL(code string) string {
	return strings.TrimRight(s.PublicURL, "/") + "/q/" + code
}

// labelContent builds what the sticker shows: the code, the name with its rank in the line, the
// order and the attribute values.
func (s *Service) labelContent(it Item, orderNumber, template string) label.Content {
	name := it.Name
	if it.Kind == KindUnit && it.Count > 1 {
		name = fmt.Sprintf("%s %d/%d", it.Name, it.Index, it.Count)
	}
	keys := make([]string, 0, len(it.Attributes))
	for k := range it.Attributes {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	values := make([]string, 0, len(keys))
	for _, k := range keys {
		values = append(values, it.Attributes[k])
	}
	return label.Content{Template: template, Code: it.Code, Name: name, Site: it.SiteID, URL: s.QRURL(it.Code),
		Category: orderNumber, Model: strings.Join(values, " · ")}
}

// Label renders the sticker of an item as SVG and returns the template used.
func (s *Service) Label(ctx context.Context, it Item, template string) ([]byte, string, error) {
	t, err := label.Resolve(templateOrDefault(template))
	if err != nil {
		return nil, "", labelError(err)
	}
	o, err := s.Orders.Load(ctx, it.OrderID)
	if err != nil {
		return nil, t.ID, err
	}
	svg, err := label.SVG(s.labelContent(it, o.Number, t.ID))
	return svg, t.ID, labelError(err)
}

func templateOrDefault(id string) string {
	if id == "" {
		return label.DefaultTemplate
	}
	return id
}

func labelError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, label.ErrTemplate):
		return problem.Validation(map[string]string{"template": "oneof"})
	case errors.Is(err, label.ErrQRTooDense):
		return problem.Validation(map[string]string{"template": "qr_too_dense"}).WithCode("label_too_small")
	}
	return problem.Internal(err)
}

// PrintData is the payload of sales.label.print_requested (same shape as the inventory labels,
// consumed by the devices service).
type PrintData struct {
	Template  string `json:"template"`
	ItemID    string `json:"item_id"`
	SiteID    string `json:"site_id"`
	ShortCode string `json:"short_code"`
	QRURL     string `json:"qr_url"`
	Copies    int    `json:"copies"`
	PrinterID string `json:"printer_id,omitempty"`
}

// PrintInput requests labels for items of an order; without ItemIDs, the labelled items are the
// units that are in no group and the groups (one barcode per batch).
type PrintInput struct {
	ItemIDs   []string `json:"item_ids" binding:"max=200"`
	Template  string   `json:"template" binding:"max=16"`
	Copies    int      `json:"copies" binding:"min=0,max=50"`
	PrinterID string   `json:"printer_id" binding:"max=26"`
}

// Print queues the label print jobs of items of an order and returns how many were requested.
func (s *Service) Print(ctx context.Context, orderID string, in PrintInput) (int, error) {
	t, err := label.Resolve(templateOrDefault(in.Template))
	if err != nil {
		return 0, labelError(err)
	}
	f := map[string]string{}
	if slices.ContainsFunc(in.ItemIDs, func(id string) bool { return !ids.Valid(id) }) {
		f["item_ids"] = "invalid"
	}
	if in.PrinterID != "" && !ids.Valid(in.PrinterID) {
		f["printer_id"] = "invalid"
	}
	if len(f) > 0 {
		return 0, problem.Validation(f)
	}
	copies := max(in.Copies, 1)
	filter := bson.D{{Key: "order_id", Value: orderID}, {Key: "status", Value: bson.D{{Key: "$ne", Value: ItemCancelled}}}}
	if len(in.ItemIDs) > 0 {
		filter = append(filter, bson.E{Key: "_id", Value: bson.D{{Key: "$in", Value: in.ItemIDs}}})
	} else {
		filter = append(filter, bson.E{Key: "parent_id", Value: bson.D{{Key: "$exists", Value: false}}})
	}
	items, err := store.Find[Item](ctx, s.Store.Items, filter)
	if err != nil {
		return 0, store.Unavailable(err)
	}
	switch {
	case len(items) == 0 || len(in.ItemIDs) > 0 && len(items) != len(in.ItemIDs):
		return 0, itemNotFound()
	case len(items) > MaxPrintedItem:
		return 0, problem.Validation(map[string]string{"item_ids": "max"})
	}
	slices.SortFunc(items, func(a, b Item) int { return strings.Compare(a.ID, b.ID) })
	effects := store.Effects{}
	for _, it := range items {
		effects.Events = append(effects.Events, store.Event{Type: "sales.label.print_requested", Subject: it.ID, Site: it.SiteID,
			Data: PrintData{Template: t.ID, ItemID: it.ID, SiteID: it.SiteID, ShortCode: it.Code, QRURL: s.QRURL(it.Code),
				Copies: copies, PrinterID: in.PrinterID}})
		effects.Audit = append(effects.Audit, store.Record(ctx, "sales.item.print_label", it.ARN().String()))
	}
	err = s.write(ctx, "item", func(context.Context) (store.Effects, error) { return effects, nil })
	return len(items), err
}
