// Package consumer turns label print requests into print jobs and applies member erasures.
package consumer

import (
	"context"
	"log/slog"
	"regexp"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// Group is the consumer group of the devices service.
const Group = "devices"

// Topics consumed by devices.
var Topics = []string{"inventory.label.v1", "projects.label.v1", "members.member.v1"}

// Event types handled.
const (
	LabelRequested = "inventory.label.print_requested"
	// ProductionLabelRequested asks for the label of a production item.
	ProductionLabelRequested = "projects.label.print_requested"
	MemberErased             = "members.member.erased"
)

// Labels creates label print jobs.
type Labels interface {
	LabelRequested(ctx context.Context, eventID string, r job.LabelRequest) (model.Job, error)
}

// Eraser removes erased members.
type Eraser interface {
	EraseUser(ctx context.Context, uid string) (int, error)
}

var memberRe = regexp.MustCompile(`^[0-9a-f-]{36}$`)

// Handler dispatches events. Malformed and unrelated ones are skipped; store errors are retried by
// the consumer.
func Handler(labels Labels, eraser Eraser, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		switch ev.Type {
		case LabelRequested, ProductionLabelRequested:
			var r job.LabelRequest
			if err := ev.Decode(&r); err != nil || !ids.Valid(r.ItemID) || !arn.ValidSlug(r.SiteID) || ev.ID == "" {
				log.WarnContext(ctx, "dropping malformed label request", "event", ev.ID)
				return nil
			}
			if ev.Type == ProductionLabelRequested {
				r.Source = job.SourceProjects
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
