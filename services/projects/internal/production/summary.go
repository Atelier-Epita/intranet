package production

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// EventUpdated is published after each change of the production of a project.
const EventUpdated = "projects.production.updated"

// LineSummary is the progress of one order line.
type LineSummary struct {
	Items int `json:"items"`
	Done  int `json:"done"`
}

// Summary is the payload of projects.production.updated. Items are the units and options neither
// failed nor cancelled. Sequence grows with each change: a consumer drops the lower ones.
type Summary struct {
	ProjectID  string `json:"project_id"`
	OrderID    string `json:"order_id,omitempty"`
	SiteID     string `json:"site_id"`
	Items      int    `json:"items"`
	Done       int    `json:"done"`
	Percent    int    `json:"percent"`
	Waiting    int    `json:"waiting"`
	InProgress int    `json:"in_progress"`
	Failed     int    `json:"failed"`
	// Blocked counts the failed items that nothing replaces, OpenTasks the unfinished tasks of the whole
	// order and of the groups. Everything is made when Percent is 100 and both are 0.
	Blocked   int                    `json:"blocked"`
	OpenTasks int                    `json:"open_tasks"`
	Lines     map[string]LineSummary `json:"lines"`
	Sequence  int64                  `json:"sequence"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// tally counts the items of a line sharing the same situation.
type tally struct {
	Key struct {
		Line    string `bson:"line"`
		Status  string `bson:"status"`
		Unit    bool   `bson:"unit"`
		Overall bool   `bson:"overall"`
		// Blocked is a failed item that nothing replaces.
		Blocked bool `bson:"blocked"`
	} `bson:"_id"`
	N int `bson:"n"`
}

func isSet(field string) bson.D {
	return bson.D{{Key: "$ne", Value: bson.A{store.By("$ifNull", bson.A{field, ""}), ""}}}
}

func equal(a, b any) bson.D { return store.By("$eq", bson.A{a, b}) }

// tallies counts the units and options of a project.
func (s *Service) tallies(ctx context.Context, projectID string) ([]tally, error) {
	return store.Aggregate[tally](ctx, s.Store.Items, bson.A{
		store.By("$match", bson.D{{Key: "project_id", Value: projectID}, {Key: "kind", Value: store.By("$ne", KindGroup)}}),
		store.By("$group", bson.D{{Key: "_id", Value: bson.D{
			{Key: "line", Value: store.By("$ifNull", bson.A{"$line_id", ""})}, {Key: "status", Value: "$status"},
			{Key: "unit", Value: equal("$kind", KindUnit)}, {Key: "overall", Value: equal("$overall", ItemDone)},
			{Key: "blocked", Value: store.By("$and", bson.A{equal("$status", ItemFailed), isSet("$slot")})},
		}}, {Key: "n", Value: store.By("$sum", 1)}}),
	})
}

func percent(done, total int) int {
	if total == 0 {
		return 0
	}
	return done * 100 / total
}

// summary computes the progress of a project, within the transaction in ctx.
func (s *Service) summary(ctx context.Context, st State) (Summary, error) {
	out := Summary{ProjectID: st.ID, OrderID: st.OrderID, SiteID: st.SiteID, Lines: map[string]LineSummary{},
		Sequence: st.Sequence, UpdatedAt: st.UpdatedAt}
	ts, err := s.tallies(ctx, st.ID)
	for _, t := range ts {
		switch t.Key.Status {
		case ItemCancelled:
			continue
		case ItemFailed:
			out.Failed += t.N
			if t.Key.Blocked {
				out.Blocked += t.N
			}
			continue
		case ItemWaiting:
			out.Waiting += t.N
		case ItemInProgress:
			out.InProgress += t.N
		}
		l := out.Lines[t.Key.Line]
		l.Items += t.N
		out.Items += t.N
		if t.Key.Status == ItemDone {
			l.Done += t.N
			out.Done += t.N
		}
		out.Lines[t.Key.Line] = l
	}
	out.Percent = percent(out.Done, out.Items)
	if err != nil {
		return out, err
	}
	out.OpenTasks, err = s.openTasks(ctx, st.ID)
	return out, err
}

// openTasks counts the unfinished tasks no unit or option shows in its status: the ones of the whole
// order and of the groups.
func (s *Service) openTasks(ctx context.Context, projectID string) (int, error) {
	groups, err := store.Find[Item](ctx, s.Store.Items, store.Where("project_id", projectID, "kind", KindGroup),
		options.Find().SetProjection(store.By("_id", 1)))
	if err != nil {
		return 0, err
	}
	holders := bson.A{nil} // null also matches the tasks without item
	for _, g := range groups {
		holders = append(holders, g.ID)
	}
	n, err := s.Store.Tasks.CountDocuments(ctx, bson.D{{Key: "project_id", Value: projectID},
		{Key: "item_id", Value: store.By("$in", holders)}, {Key: "closed", Value: store.By("$ne", true)},
		{Key: "status", Value: store.By("$nin", bson.A{TaskDone, TaskSkipped})}})
	return int(n), store.Unavailable(err)
}
