package production

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Line kinds in a plan.
const lineOption = "option"

// TaskTemplate is a step to do for each unit of a line, or once for the order.
type TaskTemplate struct {
	Name        string `bson:"name" json:"name"`
	Mode        string `bson:"mode" json:"mode"`
	Description string `bson:"description,omitempty" json:"description,omitempty"`
}

// Line is one order line as planned by sales. Options come after their parent line, and their
// PerParent is the quantity for one unit of it.
type Line struct {
	LineID          string            `bson:"line_id" json:"line_id"`
	ParentLineID    string            `bson:"parent_line_id,omitempty" json:"parent_line_id,omitempty"`
	Kind            string            `bson:"kind" json:"kind"`
	ProductID       string            `bson:"product_id,omitempty" json:"product_id,omitempty"`
	SKU             string            `bson:"sku,omitempty" json:"sku,omitempty"`
	Name            string            `bson:"name" json:"name"`
	Details         string            `bson:"details,omitempty" json:"details,omitempty"`
	Quantity        int64             `bson:"quantity" json:"quantity"`
	PerParent       int64             `bson:"per_parent,omitempty" json:"per_parent,omitempty"`
	Sourcing        string            `bson:"sourcing,omitempty" json:"sourcing,omitempty"`
	Attributes      map[string]string `bson:"attributes" json:"attributes"`
	Personalization []Personalization `bson:"personalization" json:"personalization"`
	FileIDs         []string          `bson:"file_ids" json:"file_ids"`
	Tasks           []TaskTemplate    `bson:"tasks" json:"tasks"`
	Producible      bool              `bson:"producible" json:"producible"`
}

// Plan is what an order asks to produce.
type Plan struct {
	OrderID      string `json:"order_id"`
	Number       string `json:"number"`
	Status       string `json:"status"`
	SiteID       string `json:"site_id"`
	Revision     int    `json:"revision"`
	DeliveryDate string `json:"delivery_date"`
	Lines        []Line `json:"lines"`
}

// Order returns what is kept of the order itself.
func (p Plan) Order() Order {
	return Order{ID: p.OrderID, Number: p.Number, Status: p.Status, Revision: p.Revision, DeliveryDate: p.DeliveryDate}
}

// normalize replaces the missing lists, always present in the answers.
func (l Line) normalize() Line {
	if l.Attributes == nil {
		l.Attributes = map[string]string{}
	}
	if l.Personalization == nil {
		l.Personalization = []Personalization{}
	}
	if l.FileIDs == nil {
		l.FileIDs = []string{}
	}
	if l.Tasks == nil {
		l.Tasks = []TaskTemplate{}
	}
	return l
}

// Synced is the outcome of a sync.
type Synced struct {
	Created   int `json:"created"`
	Tasks     int `json:"tasks"`
	Cancelled int `json:"cancelled"`
	// Updated counts the items not done yet whose line changed.
	Updated int `json:"updated"`
	// Kept counts the items that differ from the order but stay as they are, as work was done on them.
	Kept int `json:"kept"`
}

func slotOf(host, line string, rank int) string {
	return host + "|" + line + "|" + strconv.Itoa(rank)
}

// orderTaskKey identifies an order-level task: the template of a product, done once per order.
func orderTaskKey(productID, name string) string { return productID + "|" + strings.ToLower(name) }

func tooMany(code string) error { return problem.Validation(map[string]string{"lines": code}) }

// syncer aligns the production loaded in c with the lines of an order.
type syncer struct {
	c       *change
	res     Synced
	held    map[string][]*Item // the items holding a place, by host (or project) and line
	placed  map[string]bool    // the items the order still asks for
	options map[string][]Line  // the options of each line
	designs []Design
	total   int
}

func newSyncer(c *change, designs []Design) *syncer {
	y := &syncer{c: c, held: map[string][]*Item{}, placed: map[string]bool{}, options: map[string][]Line{}, designs: designs}
	for _, it := range c.items {
		if it.Slot != "" {
			key := heldKey(cmp.Or(it.HostID, c.state.ID), it.LineID)
			y.held[key] = append(y.held[key], it)
			y.total++
		}
	}
	return y
}

// run places every line, then gives up what the order no longer asks for.
func (y *syncer) run(lines []Line) error {
	producible := map[string]bool{}
	for _, l := range lines {
		producible[l.LineID] = l.Producible
		if l.Kind == lineOption && l.Producible {
			y.options[l.ParentLineID] = append(y.options[l.ParentLineID], l)
		}
	}
	for _, l := range lines {
		if !l.Producible || l.Kind == lineOption && producible[l.ParentLineID] {
			continue
		}
		if err := y.place(l, nil, l.Quantity); err != nil {
			return err
		}
	}
	y.orderTasks(lines)
	y.surplus()
	return nil
}

// place fills the n places of a line, on host when it is an option applied to an item.
func (y *syncer) place(l Line, host *Item, n int64) error {
	if n > MaxUnitsPerLine {
		return tooMany("too_many_units")
	}
	base := y.c.state.ID
	if host != nil {
		base = host.ID
	}
	for i, it := range y.assign(l, base, int(max(n, 0))) {
		if it == nil {
			if y.total++; y.total > MaxItemsPerOrder {
				return tooMany("too_many_items")
			}
			it = y.create(l, host, slotOf(base, l.LineID, i+1), i+1)
		} else {
			y.update(it, l)
		}
		y.placed[it.ID] = true
		if !it.Live() {
			continue // failed without replacement: nothing more is made at this place
		}
		if it.Count != int(n) {
			it.Count = int(n)
			y.c.touch(it)
		}
		for _, o := range y.options[l.LineID] {
			if err := y.place(o, it, max(o.PerParent, 1)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (y *syncer) create(l Line, host *Item, slot string, rank int) *Item {
	it := Item{ID: ids.New(), LineID: l.LineID, Kind: KindUnit, Code: y.c.s.newCode(), Slot: slot, Index: rank, Status: ItemTodo}
	if l.Kind == lineOption {
		it.Kind = KindOption
	}
	if host != nil {
		it.HostID, it.UnitID = host.ID, host.ID
		if host.UnitID != "" {
			it.UnitID = host.UnitID
		}
	}
	describe(&it, l)
	it.ProjectID, it.OrderID = y.c.state.ID, y.c.state.OrderID
	for _, d := range y.designs {
		if d.Scope != ScopeItems && d.Match(it) && !slices.Contains(it.AssetIDs, d.AssetID) {
			it.AssetIDs = append(it.AssetIDs, d.AssetID)
		}
	}
	var tasks []Task
	for pos, t := range l.Tasks {
		if t.Mode == TaskPerUnit {
			tasks = append(tasks, Task{Name: t.Name, Mode: t.Mode, Position: pos, Text: t.Description})
		}
	}
	y.res.Created++
	y.res.Tasks += len(tasks)
	out := y.c.add(it, tasks)
	y.c.log(out.ID, "", ActCreated, map[string]string{"code": out.Code})
	return out
}

// describe copies on an item what the line says about it.
func describe(it *Item, l Line) {
	it.Name, it.SKU, it.ProductID, it.Sourcing = l.Name, l.SKU, l.ProductID, l.Sourcing
	it.Attributes, it.Personalization = maps.Clone(l.Attributes), slices.Clone(l.Personalization)
	if it.Attributes == nil {
		it.Attributes = map[string]string{}
	}
	if it.Kind == KindOption {
		it.OptionName = l.Name
	}
}

// update applies a changed line to an item that is not done. The product is the same (see assign), or
// was not known.
func (y *syncer) update(it *Item, l Line) {
	if it.ProductID != l.ProductID {
		it.ProductID = l.ProductID
		y.c.touch(it)
	}
	if !it.Live() || it.Name == l.Name && it.SKU == l.SKU && it.Sourcing == l.Sourcing &&
		maps.Equal(it.Attributes, l.Attributes) && samePersonalization(it.Personalization, l.Personalization) {
		return
	}
	if it.Status == ItemDone {
		y.res.Kept++
		return
	}
	describe(it, l)
	y.c.touch(it)
	y.c.log(it.ID, "", ActUpdated, nil)
	y.res.Updated++
}

// orderTasks adds the missing tasks of the whole order and removes those nobody started that it no
// longer asks for.
func (y *syncer) orderTasks(lines []Line) {
	have := map[string]*Task{}
	for _, t := range y.c.tasks[""] {
		have[orderTaskKey(t.ProductID, t.Name)] = t
	}
	want := map[string]bool{}
	for _, l := range lines {
		for pos, t := range l.Tasks {
			key := orderTaskKey(l.ProductID, t.Name)
			if !l.Producible || t.Mode != TaskPerOrder || want[key] {
				continue
			}
			want[key] = true
			if have[key] == nil {
				y.c.addTask(Task{LineID: l.LineID, ProductID: l.ProductID, Name: t.Name, Mode: t.Mode, Position: pos, Text: t.Description})
				y.res.Tasks++
			}
		}
	}
	for key, t := range have {
		if !want[key] && t.Status == TaskTodo {
			y.c.droppedTasks = append(y.c.droppedTasks, t.ID)
			y.c.log("", t.ID, ActCancelled, map[string]string{"reason": "order", "name": t.Name})
		}
	}
}
