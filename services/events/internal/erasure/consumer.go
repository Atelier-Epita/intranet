// Package erasure consumes member departures. The calendar token of a deleted member is suspended until
// they are restored; an erased member loses it and is removed from the invitations. Creators stay as opaque Keycloak IDs (no PII is stored).
package erasure

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/token"
)

// Topic and events consumed from members.
const (
	Topic         = "members.member.v1"
	EventDeleted  = "members.member.deleted"
	EventRestored = "members.member.restored"
	EventErased   = "members.member.erased"
	// Group is the consumer group of the erasure consumer.
	Group = "events-erasure"
)

// Handler applies the deletion, restoration and erasure of members (subject = member ID, or data.id). It is idempotent.
// Malformed and other events are skipped; store errors are returned so the consumer retries.
func Handler(tokens *token.Service, events *event.Service, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		switch ev.Type {
		case EventDeleted, EventRestored, EventErased:
		default:
			return nil
		}
		id := ev.Subject
		if id == "" {
			var d struct {
				ID string `json:"id"`
			}
			_ = ev.Decode(&d)
			id = d.ID
		}
		id = strings.ToLower(strings.TrimSpace(id))
		if !event.ValidUserID(id) {
			log.WarnContext(ctx, "dropping member event without member", "event", ev.ID)
			return nil
		}
		switch ev.Type {
		case EventDeleted:
			return tokens.Suspend(ctx, id)
		case EventRestored:
			return tokens.Resume(ctx, id)
		}
		if err := tokens.Erase(ctx, id); err != nil {
			return fmt.Errorf("revoke calendar token: %w", err)
		}
		n, err := events.RemoveInvitee(ctx, id)
		if err != nil {
			return fmt.Errorf("remove invitee: %w", err)
		}
		log.InfoContext(ctx, "member erased from events", "event", ev.ID, "invitations", n)
		return nil
	}
}
