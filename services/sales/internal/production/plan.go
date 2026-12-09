package production

import (
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

// Existing is what an order already has in production, so that a sync only adds what is missing.
type Existing struct {
	// Units counts the live unit items of each line (replacements excluded).
	Units map[string]int
	// OrderTasks holds the keys (see OrderTaskKey) of the order-level tasks.
	OrderTasks map[string]bool
	// Total is the number of items of the order, groups included.
	Total int
}

// OrderTaskKey identifies an order-level task: the template of a product, done once per order.
func OrderTaskKey(productID, name string) string { return productID + "|" + strings.ToLower(name) }

// Plan is what to create for an order: items, tasks, and the surplus units of lines whose
// quantity went down.
type Plan struct {
	Items []Item
	Tasks []Task
	// Surplus counts, per line, the live units above the line quantity.
	Surplus map[string]int
}

// Producible reports whether a line gives production items: a catalogue product that is a good
// or has task templates, and that is not a bundle header (its components are produced).
func Producible(o order.Order, l order.Line, p catalog.Product, known bool) bool {
	if l.ProductID == "" || !known {
		return false
	}
	if slices.ContainsFunc(o.Lines, func(c order.Line) bool { return c.ParentLineID == l.ID }) {
		return false
	}
	return p.Kind == catalog.KindGood || len(p.Tasks) > 0
}

// Build plans the items and tasks missing for o. products holds the catalogue products of the
// order lines; newID and newCode generate identifiers. A line whose quantity exceeds
// MaxUnitsPerLine or an order exceeding MaxItemsPerOrder is refused.
func Build(o order.Order, projectID string, products map[string]catalog.Product, have Existing,
	newID, newCode func() string, actor string, now time.Time) (Plan, error) {
	plan := Plan{Surplus: map[string]int{}}
	seen := map[string]bool{}
	total := have.Total
	for _, l := range o.Lines {
		p, known := products[l.ProductID]
		if !Producible(o, l, p, known) {
			continue
		}
		if l.Quantity > MaxUnitsPerLine {
			return plan, problem.Validation(map[string]string{"lines": "too_many_units"})
		}
		want, got := int(l.Quantity), have.Units[l.ID]
		if got > want {
			plan.Surplus[l.ID] = got - want
		}
		for n := got + 1; n <= want; n++ {
			it := Item{ID: newID(), Version: 1, OrderID: o.ID, SiteID: o.SiteID, ProjectID: projectID, LineID: l.ID,
				ProductID: p.ID, SKU: l.SKU, Kind: KindUnit, Name: l.Description, Code: newCode(), Index: n, Count: want,
				Attributes: cloneAttrs(l.Attributes), Status: ItemTodo, CreatedBy: actor, CreatedAt: now, UpdatedAt: now}
			plan.Items = append(plan.Items, it)
			total++
			for pos, t := range p.Tasks {
				if t.Mode == catalog.TaskPerUnit {
					plan.Tasks = append(plan.Tasks, newTask(o, projectID, it.ID, l, t, pos, newID(), now))
				}
			}
		}
		for pos, t := range p.Tasks {
			key := OrderTaskKey(p.ID, t.Name)
			if t.Mode != catalog.TaskPerOrder || have.OrderTasks[key] || seen[key] {
				continue
			}
			seen[key] = true
			plan.Tasks = append(plan.Tasks, newTask(o, projectID, "", l, t, pos, newID(), now))
		}
	}
	if total > MaxItemsPerOrder {
		return plan, problem.Validation(map[string]string{"lines": "too_many_items"})
	}
	return plan, nil
}

func newTask(o order.Order, projectID, itemID string, l order.Line, t catalog.TaskTemplate, pos int, id string, now time.Time) Task {
	return Task{ID: id, Version: 1, OrderID: o.ID, SiteID: o.SiteID, ProjectID: projectID, ItemID: itemID, LineID: l.ID,
		ProductID: l.ProductID, Name: t.Name, Mode: t.Mode, Position: pos, Status: TaskTodo, Text: t.Description,
		AssetIDs: []string{}, CreatedAt: now, UpdatedAt: now}
}

func cloneAttrs(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
