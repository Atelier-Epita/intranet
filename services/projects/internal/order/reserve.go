package order

import (
	"context"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// pending reports whether a task still waits for somebody: failed ones need a new reservation.
func pending(t Task) bool { return t.Status == TaskTodo || t.Status == TaskClaimed }

// setTasks moves the tasks of an item in one of the from statuses to status, held by userID.
func (s *Service) setTasks(ctx context.Context, p project.Project, itemID, status, userID string, from ...string) error {
	now := s.now()
	set := bson.D{{Key: "status", Value: status}, {Key: "updated_at", Value: now}}
	update := bson.D{}
	if userID == "" {
		update = append(update, bson.E{Key: "$unset", Value: bson.D{{Key: "assignee_id", Value: ""}, {Key: "claimed_at", Value: ""}}})
	} else {
		set = append(set, bson.E{Key: "assignee_id", Value: userID}, bson.E{Key: "claimed_at", Value: now})
		update = append(update, bson.E{Key: "$unset", Value: bson.D{{Key: "reason", Value: ""}}})
	}
	filter := append(byProject(p), bson.E{Key: "item_id", Value: itemID},
		bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: from}}})
	_, err := s.Store.OrderTasks.UpdateMany(ctx, filter, append(update, bson.E{Key: "$set", Value: set}))
	return err
}

// Reserve gives a garment to userID, who may only hold one at a time.
func (s *Service) Reserve(ctx context.Context, p project.Project, itemID, userID string) (Item, error) {
	it, err := get[Item](ctx, s.Store.OrderItems, TypeItem, p, itemID)
	if err != nil {
		return it, err
	}
	if p.Status != project.StatusOngoing {
		return it, errNotRunning()
	}
	recs := []audit.Record{record(ctx, TypeItem, "reserve", p, itemID)}
	err = s.Store.Tx(ctx, recs, func(ctx context.Context) error {
		if it, err = get[Item](ctx, s.Store.OrderItems, TypeItem, p, itemID); err != nil {
			return err
		}
		tasks, err := s.itemTasks(ctx, p, itemID)
		if err != nil {
			return err
		}
		switch {
		case it.ReservedBy != "" && it.ReservedBy != userID:
			return problem.Conflict("item_reserved", "someone else reserved this garment")
		case it.ReservedBy == userID:
			return problem.Conflict("already_reserving", "you already hold a garment")
		case it.GivenAt != nil || !slices.ContainsFunc(tasks, func(t Task) bool { return t.Status != TaskDone }):
			return problem.Conflict("item_finished", "nothing is left to do on this garment")
		}
		if err := s.setTasks(ctx, p, itemID, TaskClaimed, userID, TaskTodo, TaskFailed, TaskClaimed); err != nil {
			return err
		}
		now := s.now()
		it.ReservedBy, it.ReservedAt, it.StepAt, it.UpdatedAt = userID, &now, &now, now
		if err := s.refreshStatus(ctx, p, &it); err != nil {
			return err
		}
		// The unique index on reserved_by refuses a second garment.
		if _, err := s.Store.OrderItems.ReplaceOne(ctx, scoped(p, itemID), it); err != nil {
			return err
		}
		return s.logItem(ctx, p, it, EventReserve, userID)
	})
	if mongo.IsDuplicateKeyError(err) {
		return it, problem.Conflict("already_reserving", "you already hold a garment")
	}
	return it, fail(err)
}

// Release puts a reserved garment back; only its holder or a manager may.
func (s *Service) Release(ctx context.Context, p project.Project, itemID string, who Actor) error {
	recs := []audit.Record{record(ctx, TypeItem, "release", p, itemID)}
	return s.tx(ctx, recs, func(ctx context.Context) error {
		it, err := get[Item](ctx, s.Store.OrderItems, TypeItem, p, itemID)
		if err != nil {
			return err
		}
		switch {
		case it.ReservedBy == "":
			return problem.Conflict("not_reserved", "this garment is not reserved")
		case it.ReservedBy != who.UserID && !who.Manager:
			return problem.Conflict("item_reserved", "someone else reserved this garment")
		}
		if err := s.setTasks(ctx, p, itemID, TaskTodo, "", TaskClaimed); err != nil {
			return err
		}
		holder := it.ReservedBy
		it.free()
		it.UpdatedAt = s.now()
		if err := s.refreshStatus(ctx, p, &it); err != nil {
			return err
		}
		if _, err := s.Store.OrderItems.ReplaceOne(ctx, scoped(p, itemID), it); err != nil {
			return err
		}
		return s.logItem(ctx, p, it, EventRelease, holder)
	})
}

func (it *Item) free() { it.ReservedBy, it.ReservedAt, it.StepAt = "", nil, nil }

// refreshStatus recomputes the status of it from its stored tasks and ends the reservation once
// nothing is left to do.
func (s *Service) refreshStatus(ctx context.Context, p project.Project, it *Item) error {
	tasks, err := s.itemTasks(ctx, p, it.ID)
	if err != nil {
		return err
	}
	it.Status = itemStatus(it.GivenAt != nil, tasks)
	if !slices.ContainsFunc(tasks, pending) {
		it.free()
	}
	return nil
}

// Reserved returns the garment held by userID; found is false when there is none.
func (s *Service) Reserved(ctx context.Context, userID string) (Item, bool, error) {
	it, found, err := store.Get[Item](ctx, s.Store.OrderItems, bson.D{{Key: "reserved_by", Value: userID}})
	if err != nil {
		return it, false, unavailable(err)
	}
	return it, found, nil
}

func errNotRunning() error {
	return problem.Conflict("order_not_in_progress", "the order is not in production")
}
