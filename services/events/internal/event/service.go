package event

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
)

// Event types published on events.event.v1.
const (
	EventCreated = "events.event.created"
	EventUpdated = "events.event.updated"
	EventDeleted = "events.event.deleted"
	// Topic carries the event aggregate events.
	Topic = "events.event.v1"
)

// CreatedData is the payload of events.event.created.
type CreatedData struct {
	Details   `bson:",inline"`
	CreatedBy string `bson:"created_by" json:"created_by"`
}

// UpdatedData is the payload of events.event.updated; Fields lists the patched fields.
type UpdatedData struct {
	Fields  []string `bson:"fields" json:"fields"`
	Details `bson:",inline"`
}

// DeletedData is the payload of events.event.deleted.
type DeletedData struct {
	Visibility string    `bson:"visibility" json:"visibility"`
	PurgeAt    time.Time `bson:"purge_at" json:"purge_at"`
}

// Service handles event commands and queries.
type Service struct {
	Store      *store.Store
	DefaultTZ  string
	PurgeDelay time.Duration
	Clock      clock.Func
}

// ErrNotFound is returned for missing, deleted and hidden events.
var ErrNotFound = problem.NotFound("event_not_found", "event not found")

func unavailable(err error) error { return problem.Unavailable("event store unavailable").Wrap(err) }

// ErrVersionConflict is returned when the expected version of a write is stale.
var ErrVersionConflict = problem.Conflict("version_conflict", "event was modified since it was loaded, reload it")

// CheckVersion fails with ErrVersionConflict when expected is set and differs from the event version.
func CheckVersion(e Event, expected *int64) error {
	if expected != nil && *expected != e.Version {
		return ErrVersionConflict
	}
	return nil
}

// Load returns a live event or a not found problem.
func (s *Service) Load(ctx context.Context, id string) (Event, error) {
	e, found, err := mongox.Get[Event](ctx, s.Store.Calendar, mongox.ByID(id))
	switch {
	case err != nil:
		return e, unavailable(err)
	case !found || e.DeletedAt != nil:
		return e, ErrNotFound
	}
	return e, nil
}

// Prepare validates d and returns a new, unsaved event owned by the principal in ctx.
func (s *Service) Prepare(ctx context.Context, d Details) (Event, error) {
	e := Event{ID: eventstore.NewID(), Details: d}
	if e.InviteReadPrivateHolders == nil {
		e.InviteReadPrivateHolders = new(bool)
	}
	if err := s.derive(&e); err != nil {
		return e, err
	}
	p := principal.FromContext(ctx)
	e.CreatedBy = p.UserID() //nolint:forbidigo // attribution
	if e.CreatedBy == "" {
		e.CreatedBy = p.ID
	}
	e.CreatedAt = s.Clock.Now()
	return e, nil
}

// derive normalises the details and computes the occurrence bounds.
func (s *Service) derive(e *Event) error {
	series, err := normalize(&e.Details, s.DefaultTZ)
	if err != nil {
		return err
	}
	e.FirstStart, e.LastEnd = e.StartsAt, nil
	end, finite, err := series.LastEnd()
	if err != nil {
		return problem.Validation(map[string]string{"recurrence": "invalid_rrule"})
	}
	if finite {
		e.LastEnd = &end
	}
	return nil
}

// Create saves a prepared event.
func (s *Service) Create(ctx context.Context, e Event) (Event, error) {
	err := s.save(ctx, &e, 0, "create", eventstore.Change{Type: EventCreated,
		Data: CreatedData{Details: e.Details, CreatedBy: e.CreatedBy}})
	return e, err
}

// Apply returns the event patched with p (unsaved) and the patched fields.
//
// Events created before invitations keep inviting read_private holders. A stale p.Version
// fails with ErrVersionConflict.
func (s *Service) Apply(e Event, p Patch) (Event, []string, error) {
	if err := CheckVersion(e, p.Version); err != nil {
		return e, nil, err
	}
	if e.InviteReadPrivateHolders == nil {
		e.InviteReadPrivateHolders = new(true)
	}
	d, fields := p.Apply(e.Details)
	next := e
	next.Details = d
	if err := s.derive(&next); err != nil {
		return e, nil, err
	}
	return next, fields, nil
}

// Update saves next, the patched version of the loaded event.
func (s *Service) Update(ctx context.Context, next Event, fields []string) (Event, error) {
	if len(fields) == 0 {
		return next, nil
	}
	err := s.save(ctx, &next, next.Version, "update", eventstore.Change{Type: EventUpdated,
		Data: UpdatedData{Fields: fields, Details: next.Details}})
	return next, err
}

// Delete soft-deletes e; the state is purged after the purge delay.
func (s *Service) Delete(ctx context.Context, e Event) error {
	now := s.Clock.Now()
	purge := now.Add(s.PurgeDelay)
	e.DeletedAt, e.PurgeAt = &now, &purge
	return s.save(ctx, &e, e.Version, "delete", eventstore.Change{Type: EventDeleted,
		Data: DeletedData{Visibility: e.Visibility, PurgeAt: purge}})
}

func (s *Service) save(ctx context.Context, e *Event, expected int64, action string, ch eventstore.Change) error {
	e.UpdatedAt = s.Clock.Now()
	if e.ItemIDs == nil {
		e.ItemIDs = []string{}
	}
	rec := s.Store.Record(ctx, "events.event."+action, e.ARN().String())
	if e.ProjectID != "" {
		rec = rec.WithRef("project", e.ProjectID)
	}
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: "event", AggregateID: e.ID, Site: e.SiteID, ExpectedVersion: expected,
		Changes: []eventstore.Change{ch}, State: e, StateColl: s.Store.Calendar, Audit: []audit.Record{rec},
	})
	if errors.Is(err, eventstore.ErrConcurrency) {
		return problem.Conflict("concurrent_modification", "event was modified concurrently, retry")
	}
	if err != nil {
		return unavailable(err)
	}
	e.Version = v
	return nil
}

// PurgeDue removes the state of events deleted before their purge date; the event log is kept.
func (s *Service) PurgeDue(ctx context.Context) (int, error) {
	due, err := mongox.Find[Event](ctx, s.Store.Calendar,
		bson.D{{Key: "purge_at", Value: bson.D{{Key: "$lte", Value: s.Clock.Now()}}}})
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range due {
		rec := s.Store.Record(ctx, "events.event.purge", e.ARN().String())
		err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
			_, err := s.Store.Calendar.DeleteOne(ctx, bson.D{{Key: "_id", Value: e.ID}, {Key: "version", Value: e.Version}})
			return err
		})
		if err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
