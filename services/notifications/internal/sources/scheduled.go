package sources

import (
	"context"
	"strconv"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/dispatch"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
)

// Alert is one alert of an Alertmanager webhook (version 4); unknown fields are ignored.
type Alert struct {
	Status      string            `json:"status"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	StartsAt    time.Time         `json:"startsAt"`
	EndsAt      time.Time         `json:"endsAt"`
	Fingerprint string            `json:"fingerprint"`
}

// AlertBatch is the body Alertmanager posts to webhook receivers.
type AlertBatch struct {
	Version string  `json:"version"`
	Status  string  `json:"status"`
	Alerts  []Alert `json:"alerts" binding:"max=500"`
}

// Alerts dispatches monitoring alerts to the holders of notifications.broadcast.send and to the
// alert mailing list.
type Alerts struct {
	Dispatcher Dispatcher
	Holders    HolderResolver
	Clock      clock.Func
}

// Handle dispatches every alert of b and returns how many were processed.
func (a *Alerts) Handle(ctx context.Context, b AlertBatch) (int, error) {
	users, err := a.Holders.Of(ctx, "notifications.broadcast.send", model.BroadcastARN(arn.Wildcard))
	if err != nil {
		return 0, err
	}
	n := 0
	for _, al := range b.Alerts {
		status := "firing"
		if al.Status == "resolved" {
			status = "resolved"
		}
		key := al.Fingerprint
		if key == "" {
			key = al.Labels["alertname"] + "/" + al.Labels["instance"]
		}
		id := "alert:" + clip(key, 200) + ":" + status + ":" + strconv.FormatInt(al.StartsAt.Unix(), 10)
		summary := al.Annotations["summary"]
		if summary == "" {
			summary = al.Annotations["description"]
		}
		params := map[string]string{"alertname": clip(al.Labels["alertname"], 200), "status": status,
			"severity": clip(al.Labels["severity"], 50), "summary": clip(summary, 1000), "instance": clip(al.Labels["instance"], 200)}
		at := al.StartsAt
		if status == "resolved" && !al.EndsAt.IsZero() {
			at = al.EndsAt
		}
		if at.IsZero() {
			at = a.Clock.Now()
		}
		m := model.Message{EventID: id, Type: catalog.MonitoringAlert, Params: params, OccurredAt: at}
		if _, err := a.Dispatcher.Dispatch(ctx, dispatch.Request{Message: m, Users: users, AlertList: true}); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// TrainingSource lists expiring trainings.
type TrainingSource interface {
	ExpiringTrainings(ctx context.Context, within time.Duration, maxItems int) ([]clients.Expiring, error)
}

// Trainings notifies members whose training validation expires within Within (polled: members
// publishes no expiry event). Each validation and expiry date is notified once.
type Trainings struct {
	Members    TrainingSource
	Dispatcher Dispatcher
	Within     time.Duration
}

// Run notifies the expiring trainings and returns how many were dispatched.
func (t *Trainings) Run(ctx context.Context) (int, error) {
	vs, err := t.Members.ExpiringTrainings(ctx, t.Within, 10000)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, v := range vs {
		if !v.Active || v.MemberID == "" || v.ExpiresAt.IsZero() {
			continue
		}
		m := model.Message{EventID: "training:" + v.ID + ":" + strconv.FormatInt(v.ExpiresAt.Unix(), 10),
			Type: catalog.MembersTrainingExpiry, Link: "/app/profile#trainings", OccurredAt: v.ExpiresAt,
			Params: map[string]string{"training": clip(v.TrainingName, 200), "expires_at": rfc3339(v.ExpiresAt)}}
		res, err := t.Dispatcher.Dispatch(ctx, dispatch.Request{Message: m, Users: []string{v.MemberID}})
		if err != nil {
			return n, err
		}
		if res.Notifications+res.Deliveries > 0 {
			n++
		}
	}
	return n, nil
}
