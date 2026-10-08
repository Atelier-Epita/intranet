// Package job manages device jobs: label print routing, generic agent jobs, manual job logs and the
// agent long-poll protocol.
package job

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/stock"
	"github.com/Atelier-Epita/intranet/services/devices/internal/store"
)

// Service runs job commands and queries.
type Service struct {
	Store  *store.Store
	Poster *stock.Poster
	Notify *Notifier
	// AckTimeout requeues delivered jobs not acknowledged in time; MaxAttempts bounds deliveries.
	AckTimeout  time.Duration
	MaxAttempts int
	// RunTimeout fails running jobs without result for that long.
	RunTimeout time.Duration
	// OfflineAfter is the presence timeout of devices (label routing).
	OfflineAfter time.Duration
	Log          *slog.Logger
	Now          func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

var (
	// ErrNotFound is the answer for unknown or unreadable jobs.
	ErrNotFound = problem.NotFound("job_not_found", "job not found")
	errState    = problem.Conflict("invalid_job_status", "the job status does not allow this action")
)

func unavailable(err error) error { return problem.Unavailable("job store unavailable").Wrap(err) }

// Get returns a job.
func (s *Service) Get(ctx context.Context, id string) (model.Job, error) {
	if !ids.Valid(id) {
		return model.Job{}, ErrNotFound
	}
	j, found, err := store.Get[model.Job](ctx, s.Store.Jobs, store.ByID(id))
	switch {
	case err != nil:
		return j, unavailable(err)
	case !found:
		return j, ErrNotFound
	}
	return j, nil
}

// Filter selects jobs in a list.
type Filter struct {
	// All, Sites and DeviceIDs come from the read scope of the caller.
	All       bool
	Sites     []string
	DeviceIDs []string
	Site      string
	Device    string
	Type      string
	Statuses  []string
}

// List returns a page of jobs matching f, newest first.
func (s *Service) List(ctx context.Context, f Filter, before string, limit int) ([]model.Job, error) {
	q := bson.D{}
	if !f.All {
		q = append(q, bson.E{Key: "$or", Value: bson.A{
			bson.D{{Key: "site_id", Value: bson.D{{Key: "$in", Value: append([]string{}, f.Sites...)}}}},
			bson.D{{Key: "device_id", Value: bson.D{{Key: "$in", Value: append([]string{}, f.DeviceIDs...)}}}},
		}})
	}
	for k, v := range map[string]string{"site_id": f.Site, "device_id": f.Device, "type": f.Type} {
		if v != "" {
			q = append(q, bson.E{Key: k, Value: v})
		}
	}
	if len(f.Statuses) > 0 {
		q = append(q, bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: f.Statuses}}})
	}
	js, err := store.PageDesc[model.Job](ctx, s.Store.Jobs, q, before, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return js, nil
}

// insert stores a new job with its event and audit record.
func (s *Service) insert(ctx context.Context, j model.Job, event string) error {
	rec := store.Record(ctx, "devices.job.create", j.ARN().String()).WithRef("type", j.Type)
	if j.DeviceID != "" {
		rec = rec.WithRef("device", model.DeviceARN(j.SiteID, j.DeviceID).String())
	}
	err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		if _, err := s.Store.Jobs.InsertOne(ctx, j); err != nil {
			return err
		}
		return s.Store.Publish(ctx, event, j.ID, j.SiteID, model.JobEvent(j))
	})
	if err != nil {
		return unavailable(err)
	}
	s.wake(j)
	return nil
}

// transition moves j from one of the from statuses with set; it publishes event (when not empty) and
// audits action. errState is returned when the job is no longer in a from status.
func (s *Service) transition(ctx context.Context, j *model.Job, from []string, set bson.D, event, action string) error {
	set = append(set, bson.E{Key: "updated_at", Value: s.now()})
	var recs []audit.Record
	if action != "" {
		recs = append(recs, store.Record(ctx, action, j.ARN().String()))
	}
	err := s.Store.Tx(ctx, recs, func(ctx context.Context) error {
		res, err := s.Store.Jobs.UpdateOne(ctx, bson.D{{Key: "_id", Value: j.ID}, {Key: "status", Value: bson.D{{Key: "$in", Value: from}}}},
			bson.D{{Key: "$set", Value: set}})
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return errState
		}
		if err := mongoDecode(set, j); err != nil {
			return err
		}
		if event == "" {
			return nil
		}
		return s.Store.Publish(ctx, event, j.ID, j.SiteID, model.JobEvent(*j))
	})
	switch {
	case errors.Is(err, errState):
		return errState
	case err != nil:
		return unavailable(err)
	}
	s.wake(*j)
	return nil
}

// mongoDecode applies a $set document to j (so events carry the new state).
func mongoDecode(set bson.D, j *model.Job) error {
	raw, err := bson.Marshal(j)
	if err != nil {
		return err
	}
	var m bson.M
	if err := bson.Unmarshal(raw, &m); err != nil {
		return err
	}
	for _, e := range set {
		m[e.Key] = e.Value
	}
	raw, err = bson.Marshal(m)
	if err != nil {
		return err
	}
	*j = model.Job{}
	return bson.Unmarshal(raw, j)
}

// wake notifies the agents that may take j.
func (s *Service) wake(j model.Job) {
	if s.Notify == nil || j.Status != model.JobQueued {
		return
	}
	if j.DeviceID != "" {
		s.Notify.Notify(j.DeviceID)
	} else if j.Type == model.JobLabel {
		s.Notify.Notify(labelKey(j.SiteID))
	}
}

func labelKey(site string) string { return "labels:" + site }

// Notifier wakes long-polling agents of this replica (other replicas poll the store periodically).
type Notifier struct {
	mu      sync.Mutex
	waiters map[string]chan struct{}
}

// Wait returns a channel closed at the next notification of key.
func (n *Notifier) Wait(key string) <-chan struct{} {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.waiters == nil {
		n.waiters = map[string]chan struct{}{}
	}
	ch, ok := n.waiters[key]
	if !ok {
		ch = make(chan struct{})
		n.waiters[key] = ch
	}
	return ch
}

// Notify wakes the waiters of key.
func (n *Notifier) Notify(key string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if ch, ok := n.waiters[key]; ok {
		close(ch)
		delete(n.waiters, key)
	}
}
