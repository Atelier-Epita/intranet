package order

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// KindItem is the kind of the root lines in a plan.
const KindItem = "item"

// Plan is what an order asks to produce, read by the project producing it.
type Plan struct {
	OrderID      string     `json:"order_id"`
	Number       string     `json:"number"`
	Status       string     `json:"status"`
	SiteID       string     `json:"site_id"`
	CustomerID   string     `json:"customer_id"`
	Subject      string     `json:"subject"`
	Revision     int        `json:"revision"`
	DeliveryDate string     `json:"delivery_date"`
	Lines        []PlanLine `json:"lines"`
}

// PlanLine is a line of a plan, in the order of the lines of the order.
type PlanLine struct {
	LineID          string                        `json:"line_id"`
	ParentLineID    string                        `json:"parent_line_id"`
	Kind            string                        `json:"kind"`
	ProductID       string                        `json:"product_id"`
	SKU             string                        `json:"sku"`
	Name            string                        `json:"name"`
	Details         string                        `json:"details"`
	Quantity        int64                         `json:"quantity"`
	PerParent       int64                         `json:"per_parent"`
	Sourcing        string                        `json:"sourcing"`
	Attributes      map[string]string             `json:"attributes"`
	Personalization catalog.List[Personalization] `json:"personalization"`
	FileIDs         catalog.List[string]          `json:"file_ids"`
	Tasks           []PlanTask                    `json:"tasks"`
	// Producible tells whether the line gives production items.
	Producible bool `json:"producible"`
}

// PlanTask is a task template of the product of a line.
type PlanTask struct {
	Name        string `json:"name"`
	Mode        string `json:"mode"`
	Description string `json:"description"`
}

// products loads the catalogue products of the lines of o, deleted ones included.
func (s *Service) products(ctx context.Context, o Order) (map[string]catalog.Product, error) {
	var list []string
	for _, l := range o.Lines {
		if l.ProductID != "" {
			list = append(list, l.ProductID)
		}
	}
	out := map[string]catalog.Product{}
	if len(list) == 0 {
		return out, nil
	}
	ps, err := store.Find[catalog.Product](ctx, mongox.Primary(s.Store.Products), store.By("_id", store.In(list)))
	for _, p := range ps {
		out[p.ID] = p
	}
	return out, err
}

// producible reports whether l gives production items: an option, or a catalogue product that is a
// good or has tasks and is not a bundle header (its components are produced instead).
func (o Order) producible(l Line, p catalog.Product, known bool) bool {
	if l.Option() {
		return true
	}
	header := slices.ContainsFunc(o.Lines, func(c Line) bool { return c.ParentLineID == l.ID && c.Component() })
	return known && !header && (p.Kind == catalog.KindGood || len(p.Tasks) > 0)
}

// pieceUnits are the units, folded, of what is counted in pieces.
var pieceUnits = []string{"", "piece", "pieces", "pce", "pces", "pc", "pcs", "u", "u.", "unite", "unites", "unit", "units", "exemplaire",
	"exemplaires", "ex", "ex.", "article", "articles", "paire", "paires", "lot", "lots", "kit", "kits"}

// measured returns the options made as one item per unit of their parent, with their number of
// items: those sold in a measured unit (cm, g, stitches...) and what is below them.
func (o Order) measured() map[string]int64 {
	out, items := map[string]int64{}, map[string]int64{}
	for _, l := range o.Lines {
		_, below := out[l.ParentLineID]
		items[l.ID] = l.Quantity
		if below || l.Option() && !slices.Contains(pieceUnits, text.Fold(strings.TrimSpace(l.Unit))) {
			items[l.ID] = items[l.ParentLineID]
			out[l.ID] = items[l.ID]
		}
	}
	return out
}

// quantity writes the quantity of l in each of its n items ("500 cm").
func quantity(l Line, n int64) string {
	return strings.TrimSpace(strconv.FormatInt(l.Quantity/max(n, 1), 10) + " " + l.Unit)
}

// Plan returns what o asks to produce.
func (s *Service) Plan(ctx context.Context, o Order) (Plan, error) {
	products, err := s.products(ctx, o)
	if err != nil {
		return Plan{}, err
	}
	out := Plan{OrderID: o.ID, Number: o.Number, Status: o.Status, SiteID: o.SiteID, CustomerID: o.CustomerID, Subject: o.Subject,
		Revision: o.Revision, DeliveryDate: o.DeliveryDate, Lines: []PlanLine{}}
	made := o.measured()
	for _, l := range o.Lines {
		p, known := products[l.ProductID]
		if n, ok := made[l.ID]; ok {
			l.Description, l.PerParent, l.Quantity = l.Description+" ("+quantity(l, n)+")", 1, n
		}
		pl := PlanLine{LineID: l.ID, ParentLineID: l.ParentLineID, Kind: KindItem, ProductID: l.ProductID, SKU: l.SKU, Name: l.Description,
			Details: l.Details, Quantity: l.Quantity, PerParent: l.PerParent, Sourcing: l.Sourcing, Attributes: l.Attributes,
			Personalization: l.Personalization, FileIDs: l.FileIDs, Tasks: []PlanTask{}, Producible: o.producible(l, p, known)}
		switch {
		case l.Component():
			pl.Kind = KindComponent
		case l.Option():
			pl.Kind = KindOption
		}
		if pl.Attributes == nil {
			pl.Attributes = map[string]string{}
		}
		for _, t := range p.Tasks {
			pl.Tasks = append(pl.Tasks, PlanTask{Name: t.Name, Mode: t.Mode, Description: t.Description})
		}
		out.Lines = append(out.Lines, pl)
	}
	return out, nil
}
