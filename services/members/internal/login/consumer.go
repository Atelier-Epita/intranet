// Package login creates the member profile of users as soon as they log in.
package login

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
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
func Handler(members Members, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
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
		ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: store.Service, Kind: principal.KindService})
		return members.EnsureFromLogin(ctx, d.UserID)
	}
}
