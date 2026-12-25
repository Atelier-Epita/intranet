package production

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

const (
	importMarker = "production-import"
	importPage   = 200
)

// importStages are the collections read from sales, in order: events and tasks refer to items.
var importStages = []string{"items", "tasks", "events", "designs"}

// LegacySales gives the production documents sales used to own, and the plans of their orders.
type LegacySales interface {
	Sales
	Legacy(ctx context.Context, collection, after string, limit int) ([]json.RawMessage, string, error)
}

// Projects reads projects and shows them a module.
type Projects interface {
	Load(ctx context.Context, id string) (project.Project, error)
	EnsureModule(ctx context.Context, id, module string) error
}

// Importer copies once the production documents of sales, keeping their IDs and codes. It can stop
// anywhere and start again.
type Importer struct {
	Production *Service
	Sales      LegacySales
	Projects   Projects
}

// marker is the progress of the import. Projects older than First may have documents to import.
type marker struct {
	First string `bson:"first"`
	Stage int    `bson:"stage"`
	After string `bson:"after"`
	Done  bool   `bson:"done"`
}

// Prepare records that the import has to run. Until it is done, the production of the projects that
// already exist cannot change: a sync would make again the items about to be imported.
func (i *Importer) Prepare(ctx context.Context) error {
	_, err := i.Production.Store.Markers.UpdateOne(ctx, mongox.ByID(importMarker),
		store.By("$setOnInsert", marker{First: ids.New()}), options.UpdateOne().SetUpsert(true))
	if mongox.IsDuplicate(err) {
		return nil // another replica
	}
	return store.Unavailable(err)
}

func (s *Service) marker(ctx context.Context) (marker, error) {
	m, found, err := mongox.Get[marker](ctx, s.Store.Markers, mongox.ByID(importMarker))
	if err == nil && (!found || m.Done) {
		m.Done = true
		if found {
			s.imported.Store(true)
		}
	}
	return m, store.Unavailable(err)
}

// importPending refuses the changes of a project whose items may not be imported yet.
func (s *Service) importPending(ctx context.Context, projectID string) error {
	if s.imported.Load() {
		return nil
	}
	m, err := s.marker(ctx)
	if err != nil || m.Done || projectID > m.First {
		return err
	}
	return problem.Unavailable("the production of the project is being imported from sales, retry later").WithCode("production_importing")
}

func (i *Importer) save(ctx context.Context, m marker) error {
	_, err := i.Production.Store.Markers.UpdateOne(ctx, mongox.ByID(importMarker), store.By("$set", m))
	return store.Unavailable(err)
}

// Run imports what is left and returns the number of documents read. It does nothing once done.
func (i *Importer) Run(ctx context.Context) (int, error) {
	if i.Production.imported.Load() {
		return 0, nil
	}
	m, err := i.Production.marker(ctx)
	if err != nil || m.Done {
		return 0, err
	}
	n := 0
	for m.Stage < len(importStages) {
		docs, next, err := i.Sales.Legacy(ctx, importStages[m.Stage], m.After, importPage)
		if err != nil {
			return n, fmt.Errorf("read the production of sales: %w", err)
		}
		if err := i.store(ctx, importStages[m.Stage], docs); err != nil {
			return n, err
		}
		n += len(docs)
		if m.After = next; next == "" {
			m.Stage++
		}
		if err := i.save(ctx, m); err != nil {
			return n, err
		}
	}
	if err := i.finish(ctx); err != nil {
		return n, err
	}
	m.Done = true
	if err := i.save(ctx, m); err != nil {
		return n, err
	}
	i.Production.imported.Store(true)
	return n, nil
}

// store inserts the documents not imported yet, leaving the others as they are now.
func (i *Importer) store(ctx context.Context, stage string, docs []json.RawMessage) error {
	st := i.Production.Store
	switch stage {
	case "items":
		return insertMissing(ctx, st.Items, docs, func(it *Item) string {
			it.Importing, it.Overall, it.SearchTerms = true, it.Status, []string{}
			if it.Attributes == nil {
				it.Attributes = map[string]string{}
			}
			return it.ID
		})
	case "tasks":
		return insertMissing(ctx, st.Tasks, docs, func(t *Task) string {
			t.Importing, t.AssetIDs = true, append([]string{}, t.AssetIDs...)
			return t.ID
		})
	case "events":
		projects, err := i.projectsOf(ctx, docs)
		if err != nil {
			return err
		}
		return insertMissing(ctx, st.ItemEvents, docs, func(e *Event) string {
			e.ProjectID = projects[e.OrderID]
			return e.ID
		})
	}
	return insertMissing(ctx, st.Designs, docs, func(d *Design) string { return d.ID })
}

// projectsOf returns the project of the orders of some events, which do not name it.
func (i *Importer) projectsOf(ctx context.Context, docs []json.RawMessage) (map[string]string, error) {
	events, err := decode[Event](docs)
	if err != nil {
		return nil, err
	}
	orders := map[string]bool{}
	for _, e := range events {
		orders[e.OrderID] = true
	}
	out := map[string]string{}
	for _, c := range []*mongo.Collection{i.Production.Store.Items, i.Production.Store.Tasks} {
		rows, err := store.Aggregate[struct {
			Order   string `bson:"_id"`
			Project string `bson:"project"`
		}](ctx, c, bson.A{
			store.By("$match", store.By("order_id", store.In(slices.Collect(maps.Keys(orders))))),
			store.By("$group", bson.D{{Key: "_id", Value: "$order_id"}, {Key: "project", Value: store.By("$first", "$project_id")}}),
		})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			out[r.Order] = r.Project
		}
	}
	return out, nil
}

// decode reads raw documents of sales, whose ID is _id and whose dates may be extended JSON.
func decode[T any](docs []json.RawMessage) ([]T, error) {
	out := make([]T, len(docs))
	for i, raw := range docs {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, problem.BadGateway("sales sent an invalid production document").Wrap(err)
		}
		if id, ok := m["_id"]; ok {
			m["id"] = id
		}
		for k, v := range m {
			if date, ok := v.(map[string]any); ok && len(date) == 1 && date["$date"] != nil {
				m[k] = date["$date"]
			}
		}
		b, err := json.Marshal(m)
		if err == nil {
			err = json.Unmarshal(b, &out[i])
		}
		if err != nil {
			return nil, problem.BadGateway("sales sent an invalid production document").Wrap(err)
		}
	}
	return out, nil
}

func insertMissing[T any](ctx context.Context, c *mongo.Collection, raw []json.RawMessage, prepare func(*T) string) error {
	docs, err := decode[T](raw)
	if err != nil || len(docs) == 0 {
		return err
	}
	models := make([]mongo.WriteModel, len(docs))
	for i := range docs {
		id := prepare(&docs[i])
		if !ids.Valid(id) {
			return problem.BadGateway("sales sent a production document without ID")
		}
		models[i] = mongo.NewUpdateOneModel().SetFilter(mongox.ByID(id)).SetUpdate(store.By("$setOnInsert", docs[i])).SetUpsert(true)
	}
	_, err = c.BulkWrite(ctx, models)
	return store.Unavailable(err)
}

// finish turns the imported documents of each project into its production.
func (i *Importer) finish(ctx context.Context) error {
	st := i.Production.Store
	pending := map[string]bool{}
	for _, c := range []*mongo.Collection{st.Items, st.Tasks} {
		var list []string
		if err := c.Distinct(ctx, "project_id", store.By("importing", true)).Decode(&list); err != nil {
			return store.Unavailable(err)
		}
		for _, id := range list {
			pending[id] = true
		}
	}
	for _, id := range slices.Sorted(maps.Keys(pending)) {
		p, err := i.Projects.Load(ctx, id)
		if isNotFound(err) {
			err = i.abandon(ctx, id)
		} else if err == nil {
			err = i.adopt(ctx, p)
		}
		if err != nil {
			return fmt.Errorf("import the production of project %s: %w", id, err)
		}
	}
	return nil
}

func isNotFound(err error) bool {
	var p *problem.Problem
	return errors.As(err, &p) && p.Status == 404
}

// abandon keeps as they are the documents of a deleted project; they are purged with it.
func (i *Importer) abandon(ctx context.Context, projectID string) error {
	for _, c := range []*mongo.Collection{i.Production.Store.Items, i.Production.Store.Tasks} {
		if _, err := c.UpdateMany(ctx, store.By("project_id", projectID), store.By("$unset", store.By("importing", ""))); err != nil {
			return store.Unavailable(err)
		}
	}
	return nil
}

func (i *Importer) adopt(ctx context.Context, p project.Project) error {
	s := i.Production
	if p.OrderID == "" { // older projects do not name their order
		it, _, err := mongox.Get[Item](ctx, s.Store.Items, store.By("project_id", p.ID))
		if err != nil {
			return store.Unavailable(err)
		}
		p.OrderID = it.OrderID
	}
	before, plan, err := s.plan(ctx, p, i.Sales)
	known := err == nil
	if code := problem.From(err).Code; !known && code != "order_mismatch" && !isNotFound(err) {
		return err
	}
	if !known { // the items imported are kept without their order
		if before, err = s.ensureState(ctx, p); err != nil {
			return err
		}
	}
	err = s.transactNow(ctx, p.ID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		if err := c.loadAll(ctx); err != nil {
			return docstore.Effects{}, err
		}
		c.adopt(plan.Lines)
		c.publish = true
		if !known {
			plan = Plan{OrderID: p.OrderID, Lines: c.linesOfItems()}
		}
		rec := s.Store.Record(ctx, "projects.production.import", p.ARN().String())
		// Sales let an order be amended without aligning its items: such a project still has to be synced.
		follows := !known || plan.Order().locked() || c.follows(plan.Lines)
		return docstore.Effects{Audit: []audit.Record{rec}}, s.saveOrder(ctx, c, before, plan, follows)
	})
	if err != nil {
		return err
	}
	return i.Projects.EnsureModule(ctx, p.ID, project.ModuleProduction)
}

// adopt gives the imported items their place in the order and closes the tasks nobody has to do.
func (c *change) adopt(lines []Line) {
	sourcing := map[string]string{}
	for _, l := range lines {
		sourcing[l.LineID] = l.Sourcing
	}
	replaced, taken, units := map[string]bool{}, map[string]bool{}, []*Item{}
	for _, it := range c.items {
		if it.Slot != "" {
			taken[it.Slot] = true
		}
		replaced[it.ReplacesID] = true
		if !it.Importing {
			continue
		}
		updated := it.UpdatedAt
		c.touch(it)
		it.UpdatedAt, it.Importing, it.Sourcing = updated, false, cmp.Or(it.Sourcing, sourcing[it.LineID])
		units = append(units, it)
	}
	for _, tasks := range c.tasks {
		for _, t := range tasks {
			if !t.Importing {
				continue
			}
			updated := t.UpdatedAt
			c.touchTask(t)
			t.UpdatedAt, t.Importing = updated, false
			it := c.items[t.ItemID]
			t.Closed = it != nil && !it.Live()
		}
	}
	slices.SortFunc(units, func(a, b *Item) int { return cmp.Or(cmp.Compare(a.Index, b.Index), cmp.Compare(a.ID, b.ID)) })
	var moved []*Item
	place := func(it *Item) bool {
		slot := slotOf(c.state.ID, it.LineID, it.Index)
		if it.Index < 1 || taken[slot] {
			return false
		}
		taken[slot], it.Slot = true, slot
		return true
	}
	for _, it := range units {
		if it.Kind == KindUnit && it.LineID != "" && it.Status != ItemCancelled && !replaced[it.ID] && !place(it) {
			moved = append(moved, it)
		}
	}
	for _, it := range moved { // amended orders could give the same rank twice
		for it.Index = 1; !place(it); it.Index++ {
		}
	}
}

// follows reports whether the imported items, which have no options, are what lines ask for.
func (c *change) follows(lines []Line) bool {
	want, have := map[string]int64{}, map[string]int64{}
	attributes, products := map[string]map[string]string{}, map[string]string{}
	for _, l := range lines {
		if l.Producible && l.Quantity > 0 {
			want[l.LineID], attributes[l.LineID], products[l.LineID] = l.Quantity, l.Attributes, l.ProductID
		}
	}
	for _, it := range c.items {
		if it.Slot == "" {
			continue
		}
		have[it.LineID]++
		if it.ProductID != "" && it.ProductID != products[it.LineID] {
			return false
		}
		if it.Live() && it.Status != ItemDone && !maps.Equal(it.Attributes, attributes[it.LineID]) {
			return false
		}
	}
	return maps.Equal(want, have)
}

// linesOfItems describes the lines of an order that cannot be read any more from its items.
func (c *change) linesOfItems() []Line {
	out := []Line{}
	for _, id := range slices.Sorted(maps.Keys(c.items)) {
		it := c.items[id]
		if it.Slot == "" {
			continue
		}
		i := slices.IndexFunc(out, func(l Line) bool { return l.LineID == it.LineID })
		if i < 0 {
			i = len(out)
			out = append(out, Line{LineID: it.LineID, Kind: ItemType, ProductID: it.ProductID, SKU: it.SKU, Name: it.Name,
				Sourcing: it.Sourcing, Attributes: it.Attributes, Producible: true}.normalize())
		}
		out[i].Quantity++
	}
	return out
}
