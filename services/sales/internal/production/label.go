package production

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/label"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// maxPrintedItems bounds the items printed at once.
const maxPrintedItems = 200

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
	return label.Content{Template: template, Code: it.Code, Name: name, Site: it.SiteID, URL: s.QRURL(it.Code),
		Category: orderNumber, Model: strings.Join(it.values(), " · ")}
}

// Label renders the sticker of an item as SVG .
func (s *Service) Label(ctx context.Context, it Item, template string) ([]byte, error) {
	t, err := label.Resolve(cmp.Or(template, label.DefaultTemplate))
	if err != nil {
		return nil, labelError(err)
	}
	o, err := s.Orders.Load(ctx, it.OrderID)
	if err != nil {
		return nil, err
	}
	svg, err := label.SVG(s.labelContent(it, o.Number, t.ID))
	return svg, labelError(err)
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
	t, err := label.Resolve(cmp.Or(in.Template, label.DefaultTemplate))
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
	if err := problem.Invalid(f); err != nil {
		return 0, err
	}
	filter := bson.D{{Key: "order_id", Value: orderID}, {Key: "status", Value: store.By("$ne", ItemCancelled)}}
	if len(in.ItemIDs) > 0 {
		filter = append(filter, bson.E{Key: "_id", Value: store.In(in.ItemIDs)})
	} else {
		filter = append(filter, unset("parent_id"))
	}
	items, err := store.Find[Item](ctx, s.Store.Items, filter, options.Find().SetSort(store.By("_id", 1)))
	if err != nil {
		return 0, err
	}
	switch {
	case len(items) == 0 || len(in.ItemIDs) > 0 && len(items) != len(in.ItemIDs):
		return 0, itemNotFound()
	case len(items) > maxPrintedItems:
		return 0, problem.Validation(map[string]string{"item_ids": "max"})
	}
	var eff docstore.Effects
	for _, it := range items {
		eff.Add(s.Store.Effect(ctx, docstore.Event{Type: "sales.label.print_requested", Subject: it.ID, Site: it.SiteID,
			Data: PrintData{Template: t.ID, ItemID: it.ID, SiteID: it.SiteID, ShortCode: it.Code, QRURL: s.QRURL(it.Code),
				Copies: max(in.Copies, 1), PrinterID: in.PrinterID}}, "sales.item.print_label", it.ARN().String()))
	}
	err = s.Store.Write(ctx, "item", func(context.Context) (docstore.Effects, error) { return eff, nil })
	return len(items), err
}
