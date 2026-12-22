// Package login creates the member profile of users as soon as they log in.
package login

import (
	"context"
	"log/slog"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
)

const (
	// SessionTopic carries session events from the gateway.
	SessionTopic = "gateway.session.v1"
	// Group is separate from the role history group so a Keycloak outage does not delay it.
	Group = "members-login"

	sessionCreated = "gateway.session.created"
)

// Members creates missing profiles.
type Members interface {
	EnsureFromLogin(ctx context.Context, id string) error
}

// Handler ensures a member exists for each opened session. Unknown or malformed events are
// skipped; other errors are retried.
func Handler(members Members, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		if ev.Type != sessionCreated {
			return nil
		}
		var d struct {
			UserID string `json:"user_id"`
		}
		if err := ev.Decode(&d); err != nil || d.UserID == "" {
			log.WarnContext(ctx, "dropping malformed session event", "event", ev.ID)
			return nil
		}
		return members.EnsureFromLogin(ctx, d.UserID)
	}
}
