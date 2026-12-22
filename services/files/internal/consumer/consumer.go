// Package consumer handles the Kafka events consumed by files: member erasure.
package consumer

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
)

// Topics consumed by files.
var Topics = []string{"members.member.v1"}

// MemberErased is the member erasure event type.
const MemberErased = "members.member.erased"

// Owners deletes the files of an owner.
type Owners interface {
	DeleteByOwner(ctx context.Context, owner string) (int, error)
}

// Handler deletes the files attached to erased members.
func Handler(files Owners, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		if ev.Type != MemberErased {
			return nil
		}
		var d struct {
			ID string `json:"id"`
		}
		_ = ev.Decode(&d)
		if d.ID == "" {
			d.ID = ev.Subject
		}
		if d.ID == "" {
			log.ErrorContext(ctx, "dropping erasure without id", "id", ev.ID)
			return nil
		}
		n, err := files.DeleteByOwner(ctx, arn.New("members", arn.Wildcard, "member", d.ID).String())
		if err != nil {
			return fmt.Errorf("delete files of erased member: %w", err)
		}
		if n > 0 {
			log.InfoContext(ctx, "files of erased member deleted", "event_id", ev.ID, "count", n)
		}
		return nil
	}
}
