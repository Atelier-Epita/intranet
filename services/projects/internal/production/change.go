package production

import (
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// change holds the items and tasks one transaction works on. Items are loaded by family: a unit with
// all the options applied to it. commit derives the statuses and writes what changed.
type change struct {
	s     *Service
	state State
	now   time.Time
	actor string

	items map[string]*Item
	hosts map[string][]string // the options of each item, in ID order
	tasks map[string][]*Task  // the tasks of each item ("" for the ones of the order)

	fresh, dirty           []*Item
	freshTasks, dirtyTasks []*Task
	seen                   map[string]bool // IDs in the lists above
	groups                 map[string]bool // groups to recompute
	dropped                []string        // groups to delete
	droppedTasks           []string
	events                 []Event
	moved                  bool // items took the place of others
	// publish sends the summary even when nothing changed.
	publish bool
}

func (s *Service) newChange(ctx context.Context, st State) *change {
	return &change{s: s, state: st, now: s.Clock.Now(), actor: principal.FromContext(ctx).ID, items: map[string]*Item{},
		hosts: map[string][]string{}, tasks: map[string][]*Task{}, seen: map[string]bool{}, groups: map[string]bool{}}
}

func (c *change) log(itemID, taskID, action string, detail map[string]string) {
	c.events = append(c.events, Event{ID: ids.New(), ProjectID: c.state.ID, OrderID: c.state.OrderID, ItemID: itemID, TaskID: taskID,
		Actor: c.actor, Action: action, Detail: detail, At: c.now})
}

// keep adds loaded or new documents to the working set.
func (c *change) keep(items []Item, tasks []Task) {
	for i := range items {
		it := &items[i]
		c.items[it.ID] = it
		if it.HostID != "" {
			c.hosts[it.HostID] = append(c.hosts[it.HostID], it.ID)
		}
	}
	for i := range tasks {
		c.tasks[tasks[i].ItemID] = append(c.tasks[tasks[i].ItemID], &tasks[i])
	}
}

func byID() *options.FindOptionsBuilder { return options.Find().SetSort(store.By("_id", 1)) }

func (c *change) inProject(filter bson.E) bson.D {
	return bson.D{{Key: "project_id", Value: c.state.ID}, filter}
}

// loadAll loads the whole production of the project.
func (c *change) loadAll(ctx context.Context) error {
	mine := store.By("project_id", c.state.ID)
	items, err := store.Find[Item](ctx, c.s.Store.Items, mine, byID())
	if err != nil {
		return err
	}
	tasks, err := store.Find[Task](ctx, c.s.Store.Tasks, mine, byID())
	c.keep(items, tasks)
	return err
}

// load loads the families of the given items with their tasks; unknown IDs are ignored.
func (c *change) load(ctx context.Context, list ...string) error {
	list = slices.DeleteFunc(slices.Clone(list), func(id string) bool { return c.items[id] != nil })
	if len(list) == 0 {
		return nil
	}
	named, err := store.Find[Item](ctx, c.s.Store.Items, c.inProject(bson.E{Key: "_id", Value: store.In(list)}),
		options.Find().SetProjection(store.By("unit_id", 1)))
	if err != nil {
		return err
	}
	var roots []string
	for _, it := range named {
		root := it.ID
		if it.UnitID != "" {
			root = it.UnitID
		}
		if c.items[root] == nil && !slices.Contains(roots, root) {
			roots = append(roots, root)
		}
	}
	return c.family(ctx, bson.E{Key: "$or", Value: bson.A{store.By("_id", store.In(roots)), store.By("unit_id", store.In(roots))}})
}

func (c *change) family(ctx context.Context, filter bson.E) error {
	items, err := store.Find[Item](ctx, c.s.Store.Items, c.inProject(filter), byID())
	if err != nil {
		return err
	}
	list := make([]string, len(items))
	for i, it := range items {
		list[i] = it.ID
	}
	tasks, err := store.Find[Task](ctx, c.s.Store.Tasks, store.By("item_id", store.In(list)), byID())
	c.keep(items, tasks)
	return err
}

// members loads the units of a group, with their options, and returns them.
func (c *change) members(ctx context.Context, group string) ([]*Item, error) {
	kids, err := store.Find[Item](ctx, c.s.Store.Items, c.inProject(bson.E{Key: "parent_id", Value: group}),
		byID().SetProjection(store.By("_id", 1)))
	if err != nil {
		return nil, err
	}
	list := make([]string, len(kids))
	for i, k := range kids {
		list[i] = k.ID
	}
	if err := c.load(ctx, list...); err != nil {
		return nil, err
	}
	out := make([]*Item, len(list))
	for i, id := range list {
		out[i] = c.items[id]
	}
	return out, nil
}

// item loads an item with its family.
func (c *change) item(ctx context.Context, id string) (*Item, error) {
	if err := c.load(ctx, id); err != nil {
		return nil, err
	}
	if c.items[id] == nil {
		return nil, itemNotFound()
	}
	return c.items[id], nil
}

// options returns the options applied to it, failed and cancelled ones included.
func (c *change) options(it *Item) []*Item {
	out := make([]*Item, len(c.hosts[it.ID]))
	for i, id := range c.hosts[it.ID] {
		out[i] = c.items[id]
	}
	return out
}

// touch marks an item as changed.
func (c *change) touch(it *Item) {
	if c.seen[it.ID] {
		return
	}
	c.seen[it.ID] = true
	it.Version++
	it.UpdatedAt = c.now
	c.dirty = append(c.dirty, it)
	if it.ParentID != "" {
		c.groups[it.ParentID] = true
	}
}

// touchTask marks a task as changed, whose item then has its status derived again.
func (c *change) touchTask(t *Task) {
	if c.seen[t.ID] {
		return
	}
	c.seen[t.ID] = true
	t.Version++
	t.UpdatedAt = c.now
	c.dirtyTasks = append(c.dirtyTasks, t)
}

// add creates an item with its tasks.
func (c *change) add(it Item, tasks []Task) *Item {
	it.Version, it.CreatedBy, it.CreatedAt, it.UpdatedAt = 1, c.actor, c.now, c.now
	it.SiteID, it.ProjectID, it.OrderID = c.state.SiteID, c.state.ID, c.state.OrderID
	if it.Attributes == nil {
		it.Attributes = map[string]string{}
	}
	items := []Item{it}
	c.keep(items, nil)
	c.seen[it.ID] = true
	c.fresh = append(c.fresh, &items[0])
	if it.ParentID != "" {
		c.groups[it.ParentID] = true
	}
	for _, t := range tasks {
		t.ItemID, t.LineID, t.ProductID = it.ID, it.LineID, it.ProductID
		c.addTask(t)
	}
	return &items[0]
}

func (c *change) addTask(t Task) *Task {
	t.Version, t.CreatedAt, t.UpdatedAt, t.Status = 1, c.now, c.now, TaskTodo
	t.SiteID, t.ProjectID, t.OrderID = c.state.SiteID, c.state.ID, c.state.OrderID
	if t.ID == "" {
		t.ID = ids.New()
	}
	if t.AssetIDs == nil {
		t.AssetIDs = []string{}
	}
	tasks := []Task{t}
	c.keep(nil, tasks)
	c.seen[t.ID] = true
	c.freshTasks = append(c.freshTasks, &tasks[0])
	return &tasks[0]
}

// moveTask sets the status of a task; it reports whether it changed.
func (c *change) moveTask(t *Task, status string) bool {
	if t.Status == status {
		return false
	}
	prev := t.Status
	t.Status, t.DoneAt = status, nil
	if status != TaskTodo && t.StartedAt == nil {
		t.StartedAt = &c.now
	}
	if status == TaskDone {
		t.DoneAt = &c.now
	}
	c.touchTask(t)
	if it := c.items[t.ItemID]; it != nil && it.Status == ItemWaiting && (status == TaskInProgress || status == TaskDone) {
		c.setStatus(it, ItemTodo) // work started again: the status is derived from now on
	}
	c.log(t.ItemID, t.ID, ActTaskStatus, map[string]string{"name": t.Name, "from": prev, "to": status})
	return true
}

// setStatus sets the own status of an item, without history.
func (c *change) setStatus(it *Item, status string) {
	it.Status, it.WaitingReason, it.WaitingNote = status, "", ""
	c.touch(it)
}

// close ends the tasks of an item that will not be finished.
func (c *change) close(it *Item, status string) {
	c.setStatus(it, status)
	for _, t := range c.tasks[it.ID] {
		if !t.Closed {
			t.Closed = true
			c.touchTask(t)
		}
	}
}

// move gives an item another place in its line.
func (c *change) move(it *Item, slot string, rank int) {
	it.Slot, it.Index = slot, rank
	c.touch(it)
	c.moved = true
}

// cancel gives up an item and the options applied to it, whose places can be taken again; it returns
// how many items it cancelled.
func (c *change) cancel(it *Item, reason string) int {
	n := 1 + c.cancelOptions(it, reason)
	it.Slot = ""
	c.close(it, ItemCancelled)
	c.log(it.ID, "", ActCancelled, map[string]string{"reason": reason})
	return n
}

// cancelOptions cancels the options applied to it; the failed ones stay so, without a place.
func (c *change) cancelOptions(it *Item, reason string) int {
	n := 0
	for _, o := range c.options(it) {
		if o.Live() {
			n += c.cancel(o, reason)
		} else if o.Slot != "" {
			o.Slot = ""
			c.touch(o)
		}
	}
	return n
}

// started reports whether somebody worked on an item or on one of its options.
func (c *change) started(it *Item) bool {
	if it.Status != ItemTodo && it.Status != ItemWaiting && it.Status != ItemCancelled {
		return true
	}
	return slices.ContainsFunc(c.tasks[it.ID], func(t *Task) bool { return t.Status != TaskTodo }) ||
		slices.ContainsFunc(c.options(it), c.started)
}

// derive refreshes both statuses of an item, its options first, and returns the overall one.
func (c *change) derive(it *Item) string {
	var tasks []Task
	for _, t := range c.tasks[it.ID] {
		tasks = append(tasks, *t)
	}
	own := Derive(it.Status, tasks)
	all := []string{own}
	for _, o := range c.options(it) {
		if s := c.derive(o); live(s) {
			all = append(all, s)
		}
	}
	overall := own
	if live(own) {
		overall = Combine(all)
	}
	c.settle(it, own, overall)
	return overall
}

func (c *change) settle(it *Item, own, overall string) {
	if own != it.Status {
		c.setStatus(it, own)
	}
	if overall != it.Overall {
		it.Overall = overall
		c.touch(it)
	}
	if terms := text.Terms(append([]string{it.Name, it.Code, it.SKU, it.Notes}, texts(*it)...)...); !slices.Equal(terms, it.SearchTerms) {
		it.SearchTerms = terms
	}
}

func texts(it Item) []string {
	var out []string
	for _, p := range it.Personalization {
		out = append(out, p.Text)
	}
	return append(out, it.values()...)
}

// deriveGroup refreshes a group from its own tasks and its live members.
func (c *change) deriveGroup(ctx context.Context, id string) error {
	g, err := c.item(ctx, id)
	if err != nil {
		return err
	}
	stored, err := store.Find[Item](ctx, c.s.Store.Items, c.inProject(bson.E{Key: "parent_id", Value: id}),
		options.Find().SetProjection(bson.D{{Key: "status", Value: 1}, {Key: "overall", Value: 1}, {Key: "parent_id", Value: 1}}))
	if err != nil {
		return err
	}
	members := map[string]Item{}
	for _, k := range stored {
		members[k.ID] = k
	}
	for _, it := range c.items {
		delete(members, it.ID)
		if it.ParentID == id {
			members[it.ID] = *it
		}
	}
	var own, overall []string
	for _, t := range c.tasks[id] {
		own = append(own, t.Status)
	}
	overall = slices.Clone(own)
	for _, k := range members {
		if k.Live() {
			own, overall = append(own, k.Status), append(overall, k.Overall)
		}
	}
	if len(own) == 0 {
		c.settle(g, g.Status, g.Status)
		return nil
	}
	c.settle(g, Combine(own), Combine(overall))
	return nil
}

// commit derives the statuses and writes the change; it reports whether the summary has to be published.
func (c *change) commit(ctx context.Context) (bool, error) {
	if len(c.fresh)+len(c.dirty)+len(c.freshTasks)+len(c.dirtyTasks)+len(c.dropped)+len(c.droppedTasks) == 0 {
		return c.publish, store.Insert(ctx, c.s.Store.ItemEvents, c.events...)
	}
	for id := range c.seen { // a changed task changes the status of its group
		if it := c.items[id]; it != nil && it.Kind == KindGroup {
			c.groups[id] = true
		}
	}
	for _, t := range slices.Concat(c.dirtyTasks, c.freshTasks) {
		if it := c.items[t.ItemID]; it != nil && it.Kind == KindGroup {
			c.groups[it.ID] = true
		}
	}
	// The map does not change while it is read: deriving only touches loaded items.
	for _, it := range c.items {
		if it.HostID == "" && it.Kind != KindGroup {
			c.derive(it)
		}
	}
	for id := range c.groups {
		if slices.Contains(c.dropped, id) {
			continue
		}
		if err := c.deriveGroup(ctx, id); err != nil {
			return false, err
		}
	}
	return true, c.flush(ctx)
}

// flush writes the working set: updates first, as they free the places new items take.
func (c *change) flush(ctx context.Context) error {
	st := c.s.Store
	if len(c.dropped) > 0 {
		if _, err := st.Items.DeleteMany(ctx, store.By("_id", store.In(c.dropped))); err != nil {
			return store.Unavailable(err)
		}
	}
	if len(c.droppedTasks) > 0 {
		if _, err := st.Tasks.DeleteMany(ctx, store.By("_id", store.In(c.droppedTasks))); err != nil {
			return store.Unavailable(err)
		}
	}
	if c.moved { // places are unique: they are all freed before they are given again
		list := make([]string, len(c.dirty))
		for i, it := range c.dirty {
			list[i] = it.ID
		}
		if _, err := st.Items.UpdateMany(ctx, store.By("_id", store.In(list)), store.By("$unset", store.By("slot", ""))); err != nil {
			return store.Unavailable(err)
		}
	}
	if err := replace(ctx, st.Items, c.dirty, func(it *Item) (string, int64) { return it.ID, it.Version }); err != nil {
		return err
	}
	if err := replace(ctx, st.Tasks, c.dirtyTasks, func(t *Task) (string, int64) { return t.ID, t.Version }); err != nil {
		return err
	}
	if err := store.Insert(ctx, st.Items, c.fresh...); err != nil {
		return err
	}
	if err := store.Insert(ctx, st.Tasks, c.freshTasks...); err != nil {
		return err
	}
	return store.Insert(ctx, st.ItemEvents, c.events...)
}

// replace writes changed documents, whose stored version must be the previous one.
func replace[T any](ctx context.Context, coll *mongo.Collection, docs []T, key func(T) (string, int64)) error {
	if len(docs) == 0 {
		return nil
	}
	models := make([]mongo.WriteModel, len(docs))
	for i, d := range docs {
		id, version := key(d)
		models[i] = mongo.NewReplaceOneModel().SetFilter(bson.D{{Key: "_id", Value: id}, {Key: "version", Value: version - 1}}).SetReplacement(d)
	}
	res, err := coll.BulkWrite(ctx, models)
	if err == nil && res.MatchedCount != int64(len(docs)) {
		return store.ErrConflict
	}
	return store.WriteErr("replace", coll, err)
}
