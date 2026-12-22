// Package job manages device jobs: label print routing, generic agent jobs, manual job logs and the
// agent long-poll protocol.
package job

import (
	"context"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/stock"
	"github.com/Atelier-Epita/intranet/services/devices/internal/store"
)

// Service runs job commands and queries.
type Service struct {
	Store  *store.Store
	Poster *stock.Poster
	// AckTimeout requeues delivered jobs not acknowledged in time; MaxAttempts bounds deliveries.
	AckTimeout  time.Duration
	MaxAttempts int
	// RunTimeout fails running jobs without result for that long.
	RunTimeout time.Duration
	// OfflineAfter is the presence timeout of devices (label routing).
	OfflineAfter time.Duration
	Clock        clock.Func

	agents waiters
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
	j, found, err := mongox.Get[model.Job](ctx, s.Store.Jobs, mongox.ByID(id))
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
	js, err := mongox.PageDesc[model.Job](ctx, s.Store.Jobs, q, before, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return js, nil
}

// effects are the event (when not empty) and the audit record (when action is not empty) of a write on j.
func (s *Service) effects(ctx context.Context, j model.Job, event, action string) docstore.Effects {
	var eff docstore.Effects
	if event != "" {
		eff.Events = []docstore.Event{{Type: event, Subject: j.ID, Site: j.SiteID, Data: model.JobEvent(j)}}
	}
	if action != "" {
		eff.Audit = []audit.Record{s.Store.Record(ctx, action, j.ARN().String())}
	}
	return eff
}

// insert stores a new job with its event and audit record.
func (s *Service) insert(ctx context.Context, j model.Job, event string) error {
	eff := s.effects(ctx, j, event, "devices.job.create")
	eff.Audit[0] = eff.Audit[0].WithRef("type", j.Type)
	if j.DeviceID != "" {
		eff.Audit[0] = eff.Audit[0].WithRef("device", model.DeviceARN(j.SiteID, j.DeviceID).String())
	}
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		_, err := s.Store.Jobs.InsertOne(ctx, j)
		return eff, err
	})
	if err != nil {
		return unavailable(err)
	}
	s.wake(j)
	return nil
}

// transition applies set to j when it is in one of the from statuses (errState otherwise) and returns
// the new job; see effects for event and action.
func (s *Service) transition(ctx context.Context, j model.Job, from []string, set bson.D, event, action string) (model.Job, error) {
	set = append(set, bson.E{Key: "updated_at", Value: s.Clock.Now()})
	filter := bson.D{{Key: "_id", Value: j.ID}, {Key: "status", Value: bson.D{{Key: "$in", Value: from}}}}
	var next model.Job
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		next = model.Job{}
		err := s.Store.Jobs.FindOneAndUpdate(ctx, filter, bson.D{{Key: "$set", Value: set}},
			options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&next)
		return s.effects(ctx, next, event, action), err
	})
	switch {
	case mongox.IsNotFound(err):
		return j, errState
	case err != nil:
		return j, unavailable(err)
	}
	s.wake(next)
	return next, nil
}

// wake wakes the agents that may take j.
func (s *Service) wake(j model.Job) {
	switch {
	case j.Status != model.JobQueued:
	case j.DeviceID != "":
		s.agents.wake(j.DeviceID)
	case j.Type == model.JobLabel:
		s.agents.wake(labelKey(j.SiteID))
	}
}

func labelKey(site string) string { return "labels:" + site }

// waiters wakes the long-polling agents of this replica (the others poll the store periodically).
type waiters struct {
	mu    sync.Mutex
	byKey map[string]chan struct{}
}

// wait returns a channel closed at the next wake of key.
func (w *waiters) wait(key string) <-chan struct{} {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.byKey == nil {
		w.byKey = map[string]chan struct{}{}
	}
	ch, ok := w.byKey[key]
	if !ok {
		ch = make(chan struct{})
		w.byKey[key] = ch
	}
	return ch
}

func (w *waiters) wake(key string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if ch, ok := w.byKey[key]; ok {
		close(ch)
		delete(w.byKey, key)
	}
}
