package job

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/store"
)

// MaxWait bounds the long poll of agents; pollEvery is the store polling period while waiting.
const (
	MaxWait   = 30 * time.Second
	pollEvery = 2 * time.Second
)

// Poll returns the pending jobs of d, waiting up to wait for one; returned jobs are marked delivered.
func (s *Service) Poll(ctx context.Context, d model.Device, wait time.Duration, limit int) ([]model.Job, error) {
	wait = min(max(wait, 0), MaxWait)
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	tick := time.NewTicker(pollEvery)
	defer tick.Stop()
	for {
		if ctx.Err() != nil {
			return []model.Job{}, nil
		}
		var woke, labels <-chan struct{}
		if s.Notify != nil {
			woke = s.Notify.Wait(d.ID)
			if d.Kind == model.KindLabelPrinter {
				labels = s.Notify.Wait(labelKey(d.SiteID))
			}
		}
		js, err := s.deliver(ctx, d, limit)
		if err != nil || len(js) > 0 || wait == 0 {
			return js, err
		}
		select {
		case <-ctx.Done():
			return []model.Job{}, nil
		case <-deadline.C:
			return []model.Job{}, nil
		case <-woke:
		case <-labels:
		case <-tick.C:
		}
	}
}

// deliver claims unassigned label jobs (label printers), then marks the queued jobs of d delivered.
func (s *Service) deliver(ctx context.Context, d model.Device, limit int) ([]model.Job, error) {
	if d.Kind == model.KindLabelPrinter {
		if err := s.claim(ctx, d, limit); err != nil {
			return nil, err
		}
	}
	queued, err := store.Find[model.Job](ctx, s.Store.Jobs, bson.D{{Key: "device_id", Value: d.ID}, {Key: "status", Value: model.JobQueued}},
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, unavailable(err)
	}
	out := []model.Job{}
	for _, j := range queued {
		now := s.now()
		res, err := s.Store.Jobs.UpdateOne(ctx, bson.D{{Key: "_id", Value: j.ID}, {Key: "status", Value: model.JobQueued}, {Key: "device_id", Value: d.ID}},
			bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: model.JobDelivered}, {Key: "delivered_at", Value: now}, {Key: "updated_at", Value: now}}},
				{Key: "$inc", Value: bson.D{{Key: "attempts", Value: 1}}}})
		if err != nil {
			return out, unavailable(err)
		}
		if res.ModifiedCount == 1 {
			j.Status, j.DeliveredAt, j.UpdatedAt, j.Attempts = model.JobDelivered, &now, now, j.Attempts+1
			out = append(out, j)
		}
	}
	return out, nil
}

// Own returns a job of device d; other devices' jobs are not found.
func (s *Service) Own(ctx context.Context, d model.Device, id string) (model.Job, error) {
	j, err := s.Get(ctx, id)
	if err == nil && j.DeviceID != d.ID {
		return j, ErrNotFound
	}
	return j, err
}

// Ack marks a delivered job running.
func (s *Service) Ack(ctx context.Context, j model.Job) (model.Job, error) {
	now := s.now()
	err := s.transition(ctx, &j, []string{model.JobDelivered}, bson.D{{Key: "status", Value: model.JobRunning}, {Key: "started_at", Value: now}},
		"", "devices.job.start")
	return j, err
}

// Done completes a delivered or running job with an optional result (max 16 KiB).
func (s *Service) Done(ctx context.Context, j model.Job, result map[string]any) (model.Job, error) {
	if size(result) > maxPayload {
		return j, problem.Validation(map[string]string{"result": "max"})
	}
	set := bson.D{{Key: "status", Value: model.JobDone}, {Key: "finished_at", Value: s.now()}}
	if result != nil {
		set = append(set, bson.E{Key: "result", Value: result})
	}
	err := s.transition(ctx, &j, []string{model.JobDelivered, model.JobRunning}, set, model.EventJobDone, "devices.job.complete")
	return j, err
}

// Fail fails a delivered or running job with an error message (max 500 characters).
func (s *Service) Fail(ctx context.Context, j model.Job, msg string) (model.Job, error) {
	msg = strings.TrimSpace(msg)
	if utf8.RuneCountInString(msg) > 500 {
		return j, problem.Validation(map[string]string{"error": "max"})
	}
	if msg == "" {
		msg = "agent_error"
	}
	set := bson.D{{Key: "status", Value: model.JobFailed}, {Key: "error", Value: msg}, {Key: "finished_at", Value: s.now()}}
	err := s.transition(ctx, &j, []string{model.JobDelivered, model.JobRunning}, set, model.EventJobFailed, "devices.job.fail")
	return j, err
}

func size(v map[string]any) int {
	if v == nil {
		return 0
	}
	raw, err := bson.MarshalExtJSON(v, false, false)
	if err != nil {
		return maxPayload + 1
	}
	return len(raw)
}
