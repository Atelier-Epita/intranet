package order

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
	"github.com/Atelier-Epita/intranet/services/projects/internal/text"
)

// historySize bounds the log entries shown with a garment.
const historySize = 20

// Marking is one task of a garment with the instructions of its operation.
type Marking struct {
	Task
	Operation Operation `json:"operation"`
}

// Garment is everything needed to work on one item.
type Garment struct {
	Item
	ProjectName   string    `json:"project_name"`
	ProjectStatus string    `json:"project_status"`
	Article       string    `json:"article"`
	Color         string    `json:"color,omitempty"`
	SheetFileID   string    `json:"sheet_file_id,omitempty"`
	MockupFileIDs []string  `json:"mockup_file_ids"`
	Markings      []Marking `json:"markings"`
	// History holds the latest log entries, for the detail view only.
	History []Event `json:"history,omitempty"`
}

// garments joins items with their article and tasks, in the order of the article operations.
func (s *Service) garments(ctx context.Context, projects map[string]project.Project, items []Item) ([]Garment, error) {
	itemIDs, articleIDs := make([]string, len(items)), make([]string, len(items))
	for i, it := range items {
		itemIDs[i], articleIDs[i] = it.ID, it.ArticleID
	}
	among := func(key string, values []string) bson.D {
		return bson.D{{Key: key, Value: bson.D{{Key: "$in", Value: values}}}}
	}
	articles, err := store.Find[Article](ctx, s.Store.OrderArticles, among("_id", articleIDs))
	if err != nil {
		return nil, unavailable(err)
	}
	projectIDs := make([]string, 0, len(projects))
	for id := range projects {
		projectIDs = append(projectIDs, id)
	}
	tasks, err := store.Find[Task](ctx, s.Store.OrderTasks,
		append(among("project_id", projectIDs), among("item_id", itemIDs)...))
	if err != nil {
		return nil, unavailable(err)
	}
	byArticle := map[string]Article{}
	for _, a := range articles {
		byArticle[a.ID] = a
	}
	byItem := map[[2]string]Task{}
	for _, t := range tasks {
		byItem[[2]string{t.ItemID, t.OperationID}] = t
	}
	out := make([]Garment, len(items))
	for i, it := range items {
		a, p := byArticle[it.ArticleID], projects[it.ProjectID]
		g := Garment{Item: it, ProjectName: p.Name, ProjectStatus: p.Status, Article: a.Label, Color: a.Color,
			SheetFileID: a.SheetFileID, MockupFileIDs: append([]string{}, a.MockupFileIDs...), Markings: []Marking{}}
		for _, o := range a.Operations {
			if t, ok := byItem[[2]string{it.ID, o.ID}]; ok {
				g.Markings = append(g.Markings, Marking{Task: t, Operation: o})
			}
		}
		out[i] = g
	}
	return out, nil
}

// Garment returns one item of p with its instructions and history.
func (s *Service) Garment(ctx context.Context, p project.Project, itemID string) (Garment, error) {
	it, err := get[Item](ctx, s.Store.OrderItems, TypeItem, p, itemID)
	if err != nil {
		return Garment{}, err
	}
	out, err := s.garments(ctx, map[string]project.Project{p.ID: p}, []Item{it})
	if err != nil {
		return Garment{}, err
	}
	out[0].History, err = store.Find[Event](ctx, s.Store.OrderEvents,
		bson.D{{Key: "item_id", Value: itemID}, {Key: "project_id", Value: p.ID}}, newestFirst(historySize))
	if err != nil {
		return Garment{}, unavailable(err)
	}
	return out[0], nil
}

// GarmentFilter narrows the garments left to pick.
type GarmentFilter struct {
	// Technique keeps the garments with such a marking still to do.
	Technique string
	Query     string
}

// Available returns a page of the garments of the given projects that have work left and that
// nobody reserved.
func (s *Service) Available(ctx context.Context, projects map[string]project.Project, f GarmentFilter, after string, limit int) ([]Garment, error) {
	among := bson.E{Key: "project_id", Value: bson.D{{Key: "$in", Value: keys(projects)}}}
	open := bson.D{among, {Key: "status", Value: bson.D{{Key: "$ne", Value: TaskDone}}}}
	if f.Technique != "" {
		articles, err := store.Find[Article](ctx, s.Store.OrderArticles, bson.D{among})
		if err != nil {
			return nil, unavailable(err)
		}
		ops := []string{}
		for _, a := range articles {
			for _, o := range a.Operations {
				if o.Technique == f.Technique {
					ops = append(ops, o.ID)
				}
			}
		}
		open = append(open, bson.E{Key: "operation_id", Value: bson.D{{Key: "$in", Value: ops}}})
	}
	var itemIDs []string
	if err := s.Store.OrderTasks.Distinct(ctx, "item_id", open).Decode(&itemIDs); err != nil {
		return nil, unavailable(err)
	}
	filter := bson.D{
		{Key: "_id", Value: bson.D{{Key: "$in", Value: append([]string{}, itemIDs...)}}},
		{Key: "reserved_by", Value: bson.D{{Key: "$exists", Value: false}}},
		{Key: "given_at", Value: bson.D{{Key: "$exists", Value: false}}},
	}
	if m := text.Match(f.Query); m != nil {
		filter = append(filter, bson.E{Key: "search_terms", Value: m})
	}
	if after != "" {
		filter = bson.D{{Key: "$and", Value: bson.A{filter, bson.D{{Key: "_id", Value: bson.D{{Key: "$gt", Value: after}}}}}}}
	}
	items, err := store.Page[Item](ctx, s.Store.OrderItems, filter, "", limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return s.garments(ctx, projects, items)
}
