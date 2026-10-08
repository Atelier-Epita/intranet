package job

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/store"
)

// Redeliver queues again the delivered jobs not acknowledged within AckTimeout (failing them after
// MaxAttempts deliveries) and fails the running jobs older than RunTimeout. It returns the number of
// jobs changed.
func (s *Service) Redeliver(ctx context.Context) (int, error) {
	now := s.now()
	stale, err := store.Find[model.Job](ctx, s.Store.Jobs, bson.D{{Key: "$or", Value: bson.A{
		bson.D{{Key: "status", Value: model.JobDelivered}, {Key: "delivered_at", Value: bson.D{{Key: "$lt", Value: now.Add(-s.AckTimeout)}}}},
		bson.D{{Key: "status", Value: model.JobRunning}, {Key: "started_at", Value: bson.D{{Key: "$lt", Value: now.Add(-s.RunTimeout)}}}},
	}}})
	if err != nil {
		return 0, unavailable(err)
	}
	n := 0
	for _, j := range stale {
		var set bson.D
		event := model.EventJobFailed
		switch {
		case j.Status == model.JobRunning:
			set = bson.D{{Key: "status", Value: model.JobFailed}, {Key: "error", Value: "timeout"}, {Key: "finished_at", Value: now}}
		case j.Attempts >= s.MaxAttempts:
			set = bson.D{{Key: "status", Value: model.JobFailed}, {Key: "error", Value: "not_acknowledged"}, {Key: "finished_at", Value: now}}
		default:
			set, event = bson.D{{Key: "status", Value: model.JobQueued}, {Key: "delivered_at", Value: nil}}, ""
		}
		if err := s.transition(ctx, &j, []string{j.Status}, set, event, ""); err != nil && !errors.Is(err, errState) {
			return n, err
		}
		n++
	}
	return n, nil
}

// RetryStock posts the pending stock lines of manual jobs with the service principal (the
// references are checked first). It returns the number of jobs retried.
func (s *Service) RetryStock(ctx context.Context) (int, error) {
	js, err := store.Find[model.Job](ctx, s.Store.Jobs, bson.D{{Key: "consumables.status", Value: model.StockPending}})
	if err != nil {
		return 0, unavailable(err)
	}
	for _, j := range js {
		if _, err := s.post(ctx, j, "", true, true); err != nil {
			return 0, err
		}
	}
	return len(js), nil
}
