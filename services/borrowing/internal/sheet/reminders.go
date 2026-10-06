package sheet

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

const reminderBatch = 500

// ReminderOffsets are the offsets of the reminder job.
type ReminderOffsets struct {
	// DueSoon is how long before the due date the due soon reminder is sent.
	DueSoon time.Duration
	// OverdueAfter is how long after the due date the overdue reminder is sent.
	OverdueAfter time.Duration
}

// SendReminders emits due soon and overdue reminders once per sheet. Sheets whose borrower
// has no usable contact are marked as handled without event.
func (s *Service) SendReminders(ctx context.Context, r ReminderOffsets) (int, error) {
	now := s.now()
	active := bson.D{{Key: "$in", Value: bson.A{StatusOngoing, StatusPartial}}}
	soon, err1 := s.remind(ctx, bson.D{{Key: "status", Value: active}, {Key: "reminders.due_soon_at", Value: nil},
		{Key: "due_at", Value: bson.D{{Key: "$gt", Value: now}, {Key: "$lte", Value: now.Add(r.DueSoon)}}}}, EventDueSoon)
	late, err2 := s.remind(ctx, bson.D{{Key: "status", Value: active}, {Key: "reminders.overdue_at", Value: nil},
		{Key: "due_at", Value: bson.D{{Key: "$lte", Value: now.Add(-r.OverdueAfter)}}}}, EventOverdue)
	return soon + late, errors.Join(err1, err2)
}

func (s *Service) remind(ctx context.Context, filter bson.D, event string) (int, error) {
	cur, err := mongox.Primary(s.Store.Sheets).Find(ctx, filter, options.Find().SetLimit(reminderBatch))
	if err != nil {
		return 0, unavailable(err)
	}
	var shs []Sheet
	if err := cur.All(ctx, &shs); err != nil {
		return 0, unavailable(err)
	}
	n, errs := 0, []error{}
	for _, sh := range shs {
		sent, err := s.remindOne(ctx, sh, event)
		if err != nil {
			errs = append(errs, err)
		}
		if sent {
			n++
		}
	}
	return n, errors.Join(errs...)
}

func (s *Service) channels(ctx context.Context, b Borrower) ([]string, error) {
	if b.Kind == KindMember {
		if b.Erased {
			return []string{}, nil
		}
		return []string{"in_app"}, nil
	}
	p, err := s.Persons.Load(ctx, b.PersonID)
	if err != nil {
		return nil, err
	}
	return p.Channels, nil
}

func (s *Service) remindOne(ctx context.Context, sh Sheet, event string) (bool, error) {
	chans, err := s.channels(ctx, sh.Borrower)
	if err != nil {
		return false, err
	}
	now, expected := s.now(), sh.Version
	if event == EventDueSoon {
		sh.Reminders.DueSoonAt = &now
	} else {
		sh.Reminders.OverdueAt = &now
	}
	var changes []eventstore.Change
	if len(chans) > 0 {
		changes = append(changes, eventstore.Change{Type: event, Data: ReminderData{
			SheetID: sh.ID, SiteID: sh.SiteID, BorrowerKind: sh.Borrower.Kind, MemberID: sh.Borrower.MemberID,
			PersonID: sh.Borrower.PersonID, Channels: chans, DueAt: sh.DueAt, ItemIDs: sh.OpenItemIDs(),
		}})
	}
	if err := s.save(ctx, &sh, expected, "remind", changes...); err != nil {
		return false, err
	}
	return len(changes) > 0, nil
}
