package order

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// Progress log event types; the task ones are named after their action.
const (
	EventReserve = "reserve"
	EventRelease = "release"
)

// Event is one entry of the progress log. It names no recipient: the garment is referenced by ID.
type Event struct {
	ID          string `bson:"_id" json:"id"`
	ProjectID   string `bson:"project_id" json:"project_id"`
	ArticleID   string `bson:"article_id" json:"article_id"`
	ItemID      string `bson:"item_id" json:"item_id"`
	TaskID      string `bson:"task_id,omitempty" json:"task_id,omitempty"`
	OperationID string `bson:"operation_id,omitempty" json:"operation_id,omitempty"`
	Technique   string `bson:"technique,omitempty" json:"technique,omitempty"`
	Zone        string `bson:"zone,omitempty" json:"zone,omitempty"`
	UserID      string `bson:"user_id" json:"user_id"`
	Type        string `bson:"type" json:"type"`
	// Minutes is the time spent, meaningful when Timed; Planned is the estimate of the operation.
	Minutes int  `bson:"minutes" json:"minutes"`
	Timed   bool `bson:"timed" json:"timed"`
	Planned int  `bson:"planned" json:"planned"`
	// Comment is the note of a done task or the reason of a failure.
	Comment string `bson:"comment,omitempty" json:"comment,omitempty"`
	// Void marks a done event cancelled by a reopening: it no longer counts.
	Void bool      `bson:"void,omitempty" json:"void,omitempty"`
	At   time.Time `bson:"at" json:"at"`
}

func (s *Service) event(p project.Project, it Item, typ, userID string) Event {
	return Event{ID: ids.New(), ProjectID: p.ID, ArticleID: it.ArticleID, ItemID: it.ID,
		UserID: userID, Type: typ, At: s.now()}
}

func (s *Service) logItem(ctx context.Context, p project.Project, it Item, typ, userID string) error {
	_, err := s.Store.OrderEvents.InsertOne(ctx, s.event(p, it, typ, userID))
	return err
}

// measured returns the whole minutes since the current step of a reserved garment started. Under a
// minute or beyond the limit, the figure says nothing about the work and is dropped.
func measured(it Item, who Actor, now time.Time) (int, bool) {
	if it.StepAt == nil || it.ReservedBy != who.UserID {
		return 0, false
	}
	m := int(now.Sub(*it.StepAt).Round(time.Minute) / time.Minute)
	if m < 1 || m > MaxMinutes {
		return 0, false
	}
	return m, true
}

// logTask records a task action and starts the next step of the garment.
func (s *Service) logTask(ctx context.Context, p project.Project, it *Item, t Task, a Action, who Actor) error {
	if a.Action == ActionReopen {
		_, err := s.Store.OrderEvents.UpdateMany(ctx,
			bson.D{{Key: "item_id", Value: it.ID}, {Key: "task_id", Value: t.ID}, {Key: "type", Value: ActionDone}},
			bson.D{{Key: "$set", Value: bson.D{{Key: "void", Value: true}}}})
		if err != nil {
			return err
		}
	}
	e := s.event(p, *it, a.Action, who.UserID)
	e.TaskID, e.OperationID, e.Planned, e.Comment = t.ID, t.OperationID, t.Minutes, a.Comment
	if a.Action == ActionFail {
		e.Comment = a.Reason
	}
	art, found, err := store.Get[Article](ctx, s.Store.OrderArticles, scoped(p, it.ArticleID))
	if err != nil {
		return err
	}
	if op, ok := art.Operation(t.OperationID); found && ok {
		e.Technique, e.Zone = op.Technique, op.Zone
	}
	if a.Action != ActionReopen {
		if a.Minutes > 0 {
			e.Minutes, e.Timed = a.Minutes, true
		} else {
			e.Minutes, e.Timed = measured(*it, who, e.At)
		}
		if it.StepAt != nil {
			it.StepAt = &e.At
		}
	}
	_, err = s.Store.OrderEvents.InsertOne(ctx, e)
	return err
}

func newestFirst(limit int) *options.FindOptionsBuilder {
	return options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(int64(limit))
}

// Log returns a page of the progress log of p, newest first, before the given event ID.
func (s *Service) Log(ctx context.Context, p project.Project, before string, limit int) ([]Event, error) {
	filter := byProject(p)
	if before != "" {
		filter = append(filter, bson.E{Key: "_id", Value: bson.D{{Key: "$lt", Value: before}}})
	}
	out, err := store.Find[Event](ctx, s.Store.OrderEvents, filter, newestFirst(limit))
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
