// Package consumer handles the Kafka events consumed by files: owner erasure.
package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/services/files/internal/file"
)

// Topics consumed by files.
var Topics = []string{"members.member.v1"}

// MemberErased is the member erasure event type.
const MemberErased = "members.member.erased"

// Owners deletes the files of an owner.
type Owners interface {
	DeleteByOwner(ctx context.Context, owner string) (int, error)
}

// owners maps an erasure event type to the owner ARN of the erased resource.
// Add entries here as other services publish *.erased / *.deleted events.
var owners = map[string]func(id string) arn.ARN{
	MemberErased: func(id string) arn.ARN { return arn.New("members", arn.Wildcard, "member", id) },
}

type idData struct {
	ID string `json:"id"`
}

// Handler returns the Kafka handler. Malformed events are logged and skipped.
func Handler(files Owners, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.ErrorContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset, "err", err)
			return nil
		}
		ownerOf, ok := owners[ev.Type]
		if !ok {
			return nil
		}
		var d idData
		_ = ev.Decode(&d)
		id := d.ID
		if id == "" {
			id = ev.Subject
		}
		if id == "" {
			log.ErrorContext(ctx, "dropping erasure without id", "id", ev.ID)
			return nil
		}
		ctx = file.ServiceContext(ev.Context(ctx))
		n, err := files.DeleteByOwner(ctx, ownerOf(id).String())
		if err != nil {
			return fmt.Errorf("delete files of erased owner: %w", err)
		}
		if n > 0 {
			log.InfoContext(ctx, "files of erased owner deleted", "event_id", ev.ID, "count", n)
		}
		return nil
	}
}
