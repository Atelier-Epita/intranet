package gcal

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
)

// Mapping links an event to its Google event and the event version last pushed.
type Mapping struct {
	EventID  string    `bson:"_id"`
	GoogleID string    `bson:"google_id"`
	Version  int64     `bson:"version"`
	SyncedAt time.Time `bson:"synced_at"`
}

// Syncer reconciles the Google calendar with the event states.
type Syncer struct {
	Store    *store.Store
	Calendar Calendar
}

// Sync pushes or removes one event according to its current state.
func (s *Syncer) Sync(ctx context.Context, id string) error {
	e, found, err := mongox.Get[event.Event](ctx, s.Store.Calendar, mongox.ByID(id))
	if err != nil {
		return err
	}
	m, mapped, err := mongox.Get[Mapping](ctx, s.Store.Google, mongox.ByID(id))
	if err != nil {
		return err
	}
	want := found && e.DeletedAt == nil && e.Visibility == event.Public
	switch {
	case want && mapped && m.Version >= e.Version:
		return nil
	case want:
		gid := GoogleID(id)
		if err := s.Calendar.Put(ctx, gid, FromEvent(e)); err != nil {
			return err
		}
		next := Mapping{EventID: id, GoogleID: gid, Version: e.Version, SyncedAt: time.Now().UTC()}
		rec := s.Store.Record(ctx, "events.google.push", e.ARN().String())
		err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
			_, err := s.Store.Google.ReplaceOne(ctx,
				bson.D{{Key: "_id", Value: id}, {Key: "version", Value: bson.D{{Key: "$lt", Value: e.Version}}}},
				next, options.Replace().SetUpsert(true))
			return err
		})
		if mongox.IsDuplicate(err) {
			return nil // a newer version was pushed concurrently
		}
		return err
	case mapped:
		if err := s.Calendar.Delete(ctx, m.GoogleID); err != nil {
			return err
		}
		site := e.SiteID
		if !found {
			site = arn.Wildcard
		}
		rec := s.Store.Record(ctx, "events.google.remove", arn.New("events", site, "event", id).String())
		return s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
			_, err := s.Store.Google.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "version", Value: m.Version}})
			return err
		})
	}
	return nil
}

type idDoc struct {
	ID string `bson:"_id"`
}

// SyncAll reconciles every public event and every mapped event; it returns the number of
// events checked and the errors joined (one failure does not stop the others).
func (s *Syncer) SyncAll(ctx context.Context) (int, error) {
	proj := options.Find().SetProjection(bson.D{{Key: "_id", Value: 1}})
	public, err := mongox.Find[idDoc](ctx, s.Store.Calendar,
		mongox.NotDeleted(bson.D{{Key: "visibility", Value: event.Public}}), proj)
	if err != nil {
		return 0, err
	}
	mapped, err := mongox.Find[idDoc](ctx, s.Store.Google, bson.D{}, proj)
	if err != nil {
		return 0, err
	}
	seen := map[string]bool{}
	var errs []error
	for _, d := range append(public, mapped...) {
		if seen[d.ID] || ctx.Err() != nil {
			continue
		}
		seen[d.ID] = true
		if err := s.Sync(ctx, d.ID); err != nil {
			errs = append(errs, err)
		}
	}
	return len(seen), errors.Join(errs...)
}

// Handle syncs the event of an events.event.v1 message. Errors are retried by the consumer (then
// sent to the dead letter topic; the periodic SyncAll repairs what is left).
func (s *Syncer) Handle(ctx context.Context, ev cloudevent.Event) error {
	return s.Sync(ctx, ev.Subject)
}
