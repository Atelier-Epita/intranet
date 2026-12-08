package order

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
	"github.com/Atelier-Epita/intranet/services/projects/internal/text"
)

func byProject(p project.Project) bson.D { return bson.D{{Key: "project_id", Value: p.ID}} }

func scoped(p project.Project, id string) bson.D {
	return bson.D{{Key: "_id", Value: id}, {Key: "project_id", Value: p.ID}}
}

func with(d bson.D, key, value string) bson.D {
	if value == "" {
		return d
	}
	return append(d, bson.E{Key: key, Value: value})
}

// ItemFilter narrows an item list.
type ItemFilter struct {
	ArticleID string
	Status    string
	Query     string
}

// Items returns a page of the items of p.
func (s *Service) Items(ctx context.Context, p project.Project, f ItemFilter, after string, limit int) ([]Item, error) {
	d := with(with(byProject(p), "article_id", f.ArticleID), "status", f.Status)
	if m := text.Match(f.Query); m != nil {
		d = append(d, bson.E{Key: "search_terms", Value: m})
	}
	out, err := store.Page[Item](ctx, s.Store.OrderItems, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

// TaskFilter narrows a task list. Open keeps the tasks that are not done.
type TaskFilter struct {
	OperationID string
	Status      string
	AssigneeID  string
	Open        bool
}

// Tasks returns a page of the tasks of p.
func (s *Service) Tasks(ctx context.Context, p project.Project, f TaskFilter, after string, limit int) ([]Task, error) {
	d := with(with(byProject(p), "operation_id", f.OperationID), "assignee_id", f.AssigneeID)
	switch {
	case f.Status != "":
		d = with(d, "status", f.Status)
	case f.Open:
		d = append(d, bson.E{Key: "status", Value: bson.D{{Key: "$ne", Value: TaskDone}}})
	}
	out, err := store.Page[Task](ctx, s.Store.OrderTasks, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

// Counts sums the tasks of an operation or of an order.
type Counts struct {
	Todo    int `bson:"todo" json:"todo"`
	Claimed int `bson:"claimed" json:"claimed"`
	Done    int `bson:"done" json:"done"`
	Failed  int `bson:"failed" json:"failed"`
	// Mine counts the open tasks claimed by the caller.
	Mine int `bson:"mine" json:"mine"`
	// Unprepared counts the open personalised tasks still without their machine file.
	Unprepared       int `bson:"unprepared" json:"unprepared"`
	RemainingMinutes int `bson:"remaining_minutes" json:"remaining_minutes"`
}

func (c *Counts) add(o Counts) {
	c.Todo += o.Todo
	c.Claimed += o.Claimed
	c.Done += o.Done
	c.Failed += o.Failed
	c.Mine += o.Mine
	c.Unprepared += o.Unprepared
	c.RemainingMinutes += o.RemainingMinutes
}

// OperationProgress is the progress of one operation of an order.
type OperationProgress struct {
	ProjectID   string `bson:"project_id" json:"project_id"`
	ArticleID   string `bson:"article_id" json:"article_id"`
	OperationID string `bson:"_id" json:"operation_id"`
	Counts      `bson:",inline"`
}

func sumIf(cond any, value any) bson.D {
	return bson.D{{Key: "$sum", Value: bson.D{{Key: "$cond", Value: bson.A{cond, value, 0}}}}}
}

// progress groups the tasks matching match by operation.
func (s *Service) progress(ctx context.Context, match bson.D, userID string, extra ...bson.D) ([]OperationProgress, error) {
	is := func(status string) bson.D { return bson.D{{Key: "$eq", Value: bson.A{"$status", status}}} }
	mine := bson.D{{Key: "$and", Value: bson.A{is(TaskClaimed), bson.D{{Key: "$eq", Value: bson.A{"$assignee_id", userID}}}}}}
	open := bson.D{{Key: "$ne", Value: bson.A{"$status", TaskDone}}}
	filled := func(field string) bson.D { return bson.D{{Key: "$gt", Value: bson.A{field, ""}}} }
	unprepared := bson.D{{Key: "$and", Value: bson.A{open, filled("$text"),
		bson.D{{Key: "$not", Value: bson.A{filled("$file_id")}}}}}}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$operation_id"},
			{Key: "project_id", Value: bson.D{{Key: "$first", Value: "$project_id"}}},
			{Key: "article_id", Value: bson.D{{Key: "$first", Value: "$article_id"}}},
			{Key: TaskTodo, Value: sumIf(is(TaskTodo), 1)},
			{Key: TaskClaimed, Value: sumIf(is(TaskClaimed), 1)},
			{Key: TaskDone, Value: sumIf(is(TaskDone), 1)},
			{Key: TaskFailed, Value: sumIf(is(TaskFailed), 1)},
			{Key: "mine", Value: sumIf(mine, 1)},
			{Key: "unprepared", Value: sumIf(unprepared, 1)},
			{Key: "remaining_minutes", Value: sumIf(open, "$minutes")},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "_id", Value: 1}}}},
	}
	pipeline = append(pipeline, extra...)
	cur, err := s.Store.OrderTasks.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, unavailable(err)
	}
	out := []OperationProgress{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

// Summary is the progress of one order.
type Summary struct {
	Articles   []Article           `json:"articles"`
	Operations []OperationProgress `json:"operations"`
	Total      Counts              `json:"total"`
	// Items counts the garments by status.
	Items map[string]int `json:"items"`
}

// Summary returns the progress of p as seen by userID.
func (s *Service) Summary(ctx context.Context, p project.Project, userID string) (Summary, error) {
	out := Summary{Items: map[string]int{}}
	var err error
	if out.Articles, err = s.Articles(ctx, p); err != nil {
		return out, err
	}
	if out.Operations, err = s.progress(ctx, byProject(p), userID); err != nil {
		return out, err
	}
	for _, o := range out.Operations {
		out.Total.add(o.Counts)
	}
	cur, err := s.Store.OrderItems.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: byProject(p)}},
		{{Key: "$group", Value: bson.D{{Key: "_id", Value: "$status"}, {Key: "n", Value: bson.D{{Key: "$sum", Value: 1}}}}}},
	})
	if err != nil {
		return out, unavailable(err)
	}
	var rows []struct {
		Status string `bson:"_id"`
		N      int    `bson:"n"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return out, unavailable(err)
	}
	for _, r := range rows {
		out.Items[r.Status] = r.N
	}
	return out, nil
}

// TodoGroup is the open work of one operation: one machine setup.
type TodoGroup struct {
	OperationProgress
	ProjectName string    `json:"project_name"`
	Article     string    `json:"article"`
	Color       string    `json:"color,omitempty"`
	Operation   Operation `json:"operation"`
}

// Todo returns the operations with open tasks among the given projects, after an operation ID.
func (s *Service) Todo(ctx context.Context, projects map[string]project.Project, userID, after string, limit int) ([]TodoGroup, error) {
	match := bson.D{
		{Key: "project_id", Value: bson.D{{Key: "$in", Value: keys(projects)}}},
		{Key: "status", Value: bson.D{{Key: "$ne", Value: TaskDone}}},
	}
	if after != "" {
		match = append(match, bson.E{Key: "operation_id", Value: bson.D{{Key: "$gt", Value: after}}})
	}
	rows, err := s.progress(ctx, match, userID, bson.D{{Key: "$limit", Value: limit}})
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.ArticleID
	}
	articles, err := store.Find[Article](ctx, s.Store.OrderArticles, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: ids}}}})
	if err != nil {
		return nil, unavailable(err)
	}
	byID := map[string]Article{}
	for _, a := range articles {
		byID[a.ID] = a
	}
	out := make([]TodoGroup, len(rows))
	for i, r := range rows {
		a := byID[r.ArticleID]
		op, _ := a.Operation(r.OperationID)
		out[i] = TodoGroup{OperationProgress: r, ProjectName: projects[r.ProjectID].Name,
			Article: a.Label, Color: a.Color, Operation: op}
	}
	return out, nil
}

// OrderRow is one order of the overview.
type OrderRow struct {
	ProjectID string `json:"project_id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Counts
}

// Overview returns the progress of the given projects, in the same order.
func (s *Service) Overview(ctx context.Context, projects []project.Project, userID string) ([]OrderRow, error) {
	ids := make([]string, len(projects))
	for i, p := range projects {
		ids[i] = p.ID
	}
	rows, err := s.progress(ctx, bson.D{{Key: "project_id", Value: bson.D{{Key: "$in", Value: ids}}}}, userID)
	if err != nil {
		return nil, err
	}
	totals := map[string]*Counts{}
	for _, r := range rows {
		if totals[r.ProjectID] == nil {
			totals[r.ProjectID] = &Counts{}
		}
		totals[r.ProjectID].add(r.Counts)
	}
	out := make([]OrderRow, len(projects))
	for i, p := range projects {
		out[i] = OrderRow{ProjectID: p.ID, Name: p.Name, Status: p.Status}
		if c := totals[p.ID]; c != nil {
			out[i].Counts = *c
		}
	}
	return out, nil
}

// OrderIDs returns the IDs of the projects having at least one article.
func (s *Service) OrderIDs(ctx context.Context) ([]string, error) {
	var out []string
	if err := s.Store.OrderArticles.Distinct(ctx, "project_id", bson.D{}).Decode(&out); err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

func keys(m map[string]project.Project) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
