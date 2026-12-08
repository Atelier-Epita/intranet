package order

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
	"github.com/Atelier-Epita/intranet/services/projects/internal/text"
)

// ItemInput describes the garments of one recipient.
type ItemInput struct {
	ArticleID string            `json:"article_id"`
	Recipient string            `json:"recipient"`
	Size      string            `json:"size"`
	Texts     map[string]string `json:"texts"`
	// Quantity creates that many identical items (creation only, default 1).
	Quantity int `json:"quantity"`
}

// build validates in against its article and returns the item fields; errors are added to f.
func (in ItemInput) build(a Article, prefix string, f map[string]string) Item {
	it := Item{ArticleID: a.ID, Recipient: strings.TrimSpace(in.Recipient),
		Size: strings.ToUpper(strings.TrimSpace(in.Size)), Texts: map[string]string{}}
	if it.Recipient == "" || len([]rune(it.Recipient)) > MaxLabel {
		f[prefix+"recipient"] = "required"
	}
	if !slices.Contains(a.Sizes, it.Size) {
		f[prefix+"size"] = "oneof"
	}
	for opID, v := range in.Texts {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		op, known := a.Operation(opID)
		switch {
		case !known || !op.Personalised:
			f[prefix+"texts"] = "invalid"
		case len([]rune(v)) > MaxText:
			f[prefix+"texts"] = "max"
		default:
			it.Texts[opID] = v
		}
	}
	it.SearchTerms = text.Terms(it.Recipient)
	for _, v := range it.Texts {
		it.SearchTerms = append(it.SearchTerms, text.Terms(v)...)
	}
	return it
}

// tasksFor returns the tasks wanted for it, keeping the state of existing ones.
func tasksFor(p project.Project, a Article, it Item, existing []Task, now time.Time) []Task {
	byOp := map[string]Task{}
	for _, t := range existing {
		byOp[t.OperationID] = t
	}
	var out []Task
	for _, op := range a.Operations {
		txt := it.Texts[op.ID]
		t, found := byOp[op.ID]
		if op.Personalised && txt == "" && (!found || t.Status == TaskTodo) {
			continue
		}
		if !found {
			t = Task{ID: ids.New(), ProjectID: p.ID, ArticleID: a.ID, OperationID: op.ID, ItemID: it.ID, Status: TaskTodo}
		}
		// A file made for another text no longer fits.
		if t.Text != txt {
			t.FileID = ""
		}
		t.Recipient, t.Size, t.Text, t.Minutes, t.UpdatedAt = it.Recipient, it.Size, txt, op.Minutes, now
		out = append(out, t)
	}
	return out
}

func (s *Service) itemTasks(ctx context.Context, p project.Project, itemID string) ([]Task, error) {
	return store.Find[Task](ctx, s.Store.OrderTasks, append(byProject(p), bson.E{Key: "item_id", Value: itemID}))
}

// saveTasks replaces the tasks of it with the wanted ones and refreshes its status. It must run
// inside a transaction.
func (s *Service) saveTasks(ctx context.Context, p project.Project, a Article, it *Item) error {
	existing, err := s.itemTasks(ctx, p, it.ID)
	if err != nil {
		return err
	}
	tasks := tasksFor(p, a, *it, existing, s.now())
	if _, err := s.Store.OrderTasks.DeleteMany(ctx, append(byProject(p), bson.E{Key: "item_id", Value: it.ID})); err != nil {
		return err
	}
	if len(tasks) > 0 {
		if _, err := s.Store.OrderTasks.InsertMany(ctx, tasks); err != nil {
			return err
		}
	}
	it.Status = itemStatus(it.GivenAt != nil, tasks)
	if !slices.ContainsFunc(tasks, pending) {
		it.free()
	}
	return nil
}

// syncArticle realigns every item of a after its operations changed.
func (s *Service) syncArticle(ctx context.Context, p project.Project, a Article) error {
	items, err := store.Find[Item](ctx, s.Store.OrderItems, append(byProject(p), bson.E{Key: "article_id", Value: a.ID}))
	if err != nil {
		return err
	}
	for _, it := range items {
		if err := s.saveTasks(ctx, p, a, &it); err != nil {
			return err
		}
		if _, err := s.Store.OrderItems.ReplaceOne(ctx, scoped(p, it.ID), it); err != nil {
			return err
		}
	}
	return nil
}

// Prepare validates a batch of inputs and returns one item per garment. Field errors are keyed
// "items[i].field" so a spreadsheet import can report them per row.
func (s *Service) Prepare(ctx context.Context, p project.Project, in []ItemInput) ([]Item, map[string]Article, error) {
	articles, err := s.Articles(ctx, p)
	if err != nil {
		return nil, nil, err
	}
	byID := map[string]Article{}
	for _, a := range articles {
		byID[a.ID] = a
	}
	f := map[string]string{}
	var out []Item
	now := s.now()
	for i, v := range in {
		prefix := "items[" + strconv.Itoa(i) + "]."
		a, known := byID[v.ArticleID]
		if !known {
			f[prefix+"article_id"] = "invalid"
			continue
		}
		quantity := max(v.Quantity, 1)
		if quantity > MaxQuantity {
			f[prefix+"quantity"] = "max"
			continue
		}
		it := v.build(a, prefix, f)
		it.ProjectID, it.Status, it.CreatedAt, it.UpdatedAt = p.ID, ItemNotStarted, now, now
		for range quantity {
			it.ID = ids.New()
			out = append(out, it)
		}
		if len(out) > MaxBatch {
			return nil, nil, problem.Validation(map[string]string{"items": "max"})
		}
	}
	if len(in) == 0 {
		f["items"] = "required"
	}
	if len(f) > 0 {
		return nil, nil, problem.Validation(f)
	}
	return out, byID, nil
}

// CreateItems adds garments to p, all or nothing.
func (s *Service) CreateItems(ctx context.Context, p project.Project, in []ItemInput) ([]Item, error) {
	items, articles, err := s.Prepare(ctx, p, in)
	if err != nil {
		return nil, err
	}
	recs := make([]audit.Record, len(items))
	for i, it := range items {
		recs[i] = record(ctx, TypeItem, "create", p, it.ID)
	}
	return items, s.tx(ctx, recs, func(ctx context.Context) error { return s.insert(ctx, p, articles, items) })
}

// insert stores items and their tasks inside a transaction.
func (s *Service) insert(ctx context.Context, p project.Project, articles map[string]Article, items []Item) error {
	for i := range items {
		if err := s.saveTasks(ctx, p, articles[items[i].ArticleID], &items[i]); err != nil {
			return err
		}
		if _, err := s.Store.OrderItems.InsertOne(ctx, items[i]); err != nil {
			return err
		}
	}
	return nil
}

// untouched fails when production started on the item.
func (s *Service) untouched(ctx context.Context, p project.Project, it Item) error {
	tasks, err := s.itemTasks(ctx, p, it.ID)
	if err != nil {
		return err
	}
	if it.GivenAt != nil || it.ReservedBy != "" || slices.ContainsFunc(tasks, func(t Task) bool { return t.Status != TaskTodo }) {
		return problem.Conflict("item_started", "production already started on this item")
	}
	return nil
}

// UpdateItem replaces the choices of an item not yet in production.
func (s *Service) UpdateItem(ctx context.Context, p project.Project, id string, in ItemInput) (Item, error) {
	cur, err := get[Item](ctx, s.Store.OrderItems, TypeItem, p, id)
	if err != nil {
		return cur, err
	}
	a, err := get[Article](ctx, s.Store.OrderArticles, TypeArticle, p, in.ArticleID)
	if err != nil {
		return cur, err
	}
	f := map[string]string{}
	it := in.build(a, "", f)
	if len(f) > 0 {
		return cur, problem.Validation(f)
	}
	it.ID, it.ProjectID, it.CreatedAt, it.UpdatedAt = cur.ID, p.ID, cur.CreatedAt, s.now()
	it.Source = cur.Source
	recs := []audit.Record{record(ctx, TypeItem, "update", p, id)}
	return it, s.tx(ctx, recs, func(ctx context.Context) error {
		if err := s.untouched(ctx, p, cur); err != nil {
			return err
		}
		if err := s.saveTasks(ctx, p, a, &it); err != nil {
			return err
		}
		_, err := s.Store.OrderItems.ReplaceOne(ctx, scoped(p, id), it)
		return err
	})
}

// DeleteItem removes an item not yet in production.
func (s *Service) DeleteItem(ctx context.Context, p project.Project, id string) error {
	cur, err := get[Item](ctx, s.Store.OrderItems, TypeItem, p, id)
	if err != nil {
		return err
	}
	recs := []audit.Record{record(ctx, TypeItem, "delete", p, id)}
	return s.tx(ctx, recs, func(ctx context.Context) error {
		if err := s.untouched(ctx, p, cur); err != nil {
			return err
		}
		if _, err := s.Store.OrderTasks.DeleteMany(ctx, append(byProject(p), bson.E{Key: "item_id", Value: id})); err != nil {
			return err
		}
		_, err := s.Store.OrderItems.DeleteOne(ctx, scoped(p, id))
		return err
	})
}

// Handover marks an item as given to its recipient, or reverts it.
func (s *Service) Handover(ctx context.Context, p project.Project, id string, given bool) (Item, error) {
	it, err := get[Item](ctx, s.Store.OrderItems, TypeItem, p, id)
	if err != nil {
		return it, err
	}
	now := s.now()
	it.UpdatedAt, it.GivenAt = now, nil
	if given {
		it.GivenAt = &now
	}
	recs := []audit.Record{record(ctx, TypeItem, "handover", p, id)}
	return it, s.tx(ctx, recs, func(ctx context.Context) error {
		tasks, err := s.itemTasks(ctx, p, id)
		if err != nil {
			return err
		}
		it.Status = itemStatus(given, tasks)
		_, err = s.Store.OrderItems.ReplaceOne(ctx, scoped(p, id), it)
		return err
	})
}
