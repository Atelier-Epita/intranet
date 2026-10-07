// Package erasure consumes member erasures: the erased member loses their calendar token and
// is removed from the invitations. Creators stay as opaque Keycloak IDs (no PII is stored).
package erasure

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
)

// Topic and event consumed from members.
const (
	Topic       = "members.member.v1"
	EventErased = "members.member.erased"
	// Group is the consumer group of the erasure consumer.
	Group = "events-erasure"
)

// memberRe matches member (Keycloak user) IDs.
var memberRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Tokens revokes calendar tokens.
type Tokens interface {
	Erase(ctx context.Context, userID string) error
}

// Events removes invitees.
type Events interface {
	RemoveInvitee(ctx context.Context, userID string) (int, error)
}

// Eraser removes what events holds about an erased member.
type Eraser struct {
	Tokens Tokens
	Events Events
}

// EraseMember revokes the calendar token of memberID and removes it from every invitation.
// It is idempotent.
func (e Eraser) EraseMember(ctx context.Context, memberID string) (int, error) {
	if err := e.Tokens.Erase(ctx, memberID); err != nil {
		return 0, fmt.Errorf("revoke calendar token: %w", err)
	}
	n, err := e.Events.RemoveInvitee(ctx, memberID)
	if err != nil {
		return n, fmt.Errorf("remove invitee: %w", err)
	}
	return n, nil
}

// memberData is the part of the erasure payload read here; other fields are ignored.
type memberData struct {
	ID string `json:"id"`
}

// Handler applies members.member.erased events (subject = member ID, or data.id). Malformed
// and other events are skipped; store errors are returned so the consumer retries.
func Handler(e Eraser, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
		if ev.Type != EventErased {
			return nil
		}
		id := ev.Subject
		if id == "" {
			var d memberData
			_ = ev.Decode(&d)
			id = d.ID
		}
		id = strings.ToLower(strings.TrimSpace(id))
		if !memberRe.MatchString(id) {
			log.WarnContext(ctx, "dropping erasure without member", "event", ev.ID)
			return nil
		}
		ctx = principal.WithContext(ev.Context(ctx),
			principal.Principal{ID: store.Service, Kind: principal.KindService, RequestID: ev.ID})
		n, err := e.EraseMember(ctx, id)
		if err != nil {
			return err
		}
		log.InfoContext(ctx, "member erased from events", "event", ev.ID, "invitations", n)
		return nil
	}
}
