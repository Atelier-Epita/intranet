package webhooks

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
)

// Update applies p to w and returns the new view (with the new secret when rotated).
func (s *Service) Update(ctx context.Context, w model.Webhook, p Patch) (View, error) {
	fields := map[string]string{}
	url, secret := "", ""
	if p.Name != nil {
		if !validName(*p.Name) {
			fields["name"] = "invalid"
		}
		w.Name = *p.Name
	}
	if p.URL != nil {
		hint, ok := checkURL(w.Kind, *p.URL, s.AllowHTTP)
		if !ok {
			fields["url"] = "invalid"
		}
		url, w.URLHint = *p.URL, hint
	}
	if p.Types != nil {
		if !checkTypes(*p.Types) || (w.Scope == model.ScopeUser && len(*p.Types) > 0) {
			fields["types"] = "invalid"
		}
		w.Types = uniq(*p.Types)
	}
	if p.Locale != nil {
		if *p.Locale == "" || !validLocale(*p.Locale) {
			fields["locale"] = "invalid"
		}
		w.Locale = *p.Locale
	}
	if p.Active != nil {
		w.Active = *p.Active
		if w.Active {
			w.FailureCount = 0
		}
	}
	if p.RotateSecret {
		if w.Kind != model.KindWebhook {
			fields["rotate_secret"] = "invalid"
		}
		secret = newSecret()
	}
	if len(fields) > 0 {
		return View{}, problem.Validation(fields)
	}
	if err := s.seal(ctx, &w, url, secret); err != nil {
		return View{}, err
	}
	expected := w.Version
	w.Version++
	w.UpdatedAt = s.Now()
	err := s.Store.Tx(ctx, []audit.Record{record(ctx, "update", w)}, func(ctx context.Context) error {
		res, err := s.Store.Webhooks.ReplaceOne(ctx, bson.D{{Key: "_id", Value: w.ID}, {Key: "version", Value: expected}}, w)
		if err == nil && res.MatchedCount == 0 {
			return problem.Conflict("version_conflict", "the webhook was changed concurrently")
		}
		return err
	})
	v := ViewOf(w)
	v.Secret = secret
	return v, err
}

// Delete removes w, its pending deliveries and shreds its key.
func (s *Service) Delete(ctx context.Context, w model.Webhook) error {
	err := s.Store.Tx(ctx, []audit.Record{record(ctx, "delete", w)}, func(ctx context.Context) error {
		return s.remove(ctx, w.ID)
	})
	if err != nil {
		return err
	}
	return s.Keys.Shred(ctx, w.ID)
}

func (s *Service) remove(ctx context.Context, id string) error {
	if _, err := s.Store.Webhooks.DeleteOne(ctx, store.ByID(id)); err != nil {
		return err
	}
	_, err := s.Store.Deliveries.DeleteMany(ctx, bson.D{{Key: "webhook_id", Value: id}, {Key: "status", Value: model.StatusPending}})
	return err
}

// RecordAttempt stores the outcome of a delivery attempt on the webhook (status is a short class
// such as "http_200").
func (s *Service) RecordAttempt(ctx context.Context, id, status string, ok bool) error {
	now := s.Now()
	upd := bson.D{{Key: "$set", Value: bson.D{{Key: "last_status", Value: status}, {Key: "last_attempt_at", Value: now}}}}
	if ok {
		upd[0].Value = append(upd[0].Value.(bson.D), bson.E{Key: "failure_count", Value: 0})
	} else {
		upd = append(upd, bson.E{Key: "$inc", Value: bson.D{{Key: "failure_count", Value: 1}}})
	}
	_, err := s.Store.Webhooks.UpdateOne(ctx, store.ByID(id), upd)
	return err
}

// EraseOwner deletes every webhook of a user and shreds their keys.
func (s *Service) EraseOwner(ctx context.Context, userID string) (int, error) {
	ws, err := store.Find[model.Webhook](ctx, s.Store.Webhooks, bson.D{{Key: "scope", Value: model.ScopeUser}, {Key: "owner_id", Value: userID}})
	if err != nil {
		return 0, err
	}
	for _, w := range ws {
		if err := s.remove(ctx, w.ID); err != nil {
			return 0, err
		}
		if err := s.Keys.Shred(ctx, w.ID); err != nil {
			return 0, err
		}
	}
	return len(ws), nil
}
