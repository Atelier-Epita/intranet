// Package consumer turns label print requests into print jobs and applies member erasures.
package consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"regexp"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/store"
)

// Group is the consumer group of the devices service.
const Group = "devices"

// Topics consumed by devices.
var Topics = []string{"inventory.label.v1", "sales.label.v1", "members.member.v1"}

// Event types handled.
const (
	LabelRequested = "inventory.label.print_requested"
	// SalesLabelRequested asks for the label of a production item.
	SalesLabelRequested = "sales.label.print_requested"
	MemberErased        = "members.member.erased"
)

// Labels creates label print jobs.
type Labels interface {
	LabelRequested(ctx context.Context, eventID string, r job.LabelRequest) (model.Job, error)
}

// Eraser removes erased members.
type Eraser interface {
	EraseUser(ctx context.Context, uid string) (int, error)
}

var (
	memberRe = regexp.MustCompile(`^[0-9a-f-]{36}$`)
	siteRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
)

// Handler dispatches records. Malformed and unrelated events are skipped; store errors are retried
// by the consumer.
func Handler(labels Labels, eraser Eraser, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
		ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: store.Service, Kind: principal.KindService, RequestID: ev.ID})
		switch ev.Type {
		case LabelRequested, SalesLabelRequested:
			var r job.LabelRequest
			if err := ev.Decode(&r); err != nil || !ids.Valid(r.ItemID) || !siteRe.MatchString(r.SiteID) || ev.ID == "" {
				log.WarnContext(ctx, "dropping malformed label request", "event", ev.ID)
				return nil
			}
			if ev.Type == SalesLabelRequested {
				r.Source = "sales"
			}
			_, err := labels.LabelRequested(ctx, ev.ID, r)
			return err
		case MemberErased:
			if !memberRe.MatchString(ev.Subject) {
				log.WarnContext(ctx, "dropping erasure without member", "event", ev.ID)
				return nil
			}
			_, err := eraser.EraseUser(ctx, ev.Subject)
			return err
		}
		return nil
	}
}
