// Package consumer handles the Kafka events consumed by authz: gateway sessions (login
// history) and member departures.
package consumer

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// Topics consumed by authz.
var Topics = []string{"gateway.session.v1", "members.member.v1"}

// Event types handled.
const (
	SessionCreated = "gateway.session.created"
	SessionFailed  = "gateway.session.failed"
	MemberDeleted  = "members.member.deleted"
	MemberRestored = "members.member.restored"
	MemberErased   = "members.member.erased"
)

// Logins stores login attempts.
type Logins interface {
	AddLogin(ctx context.Context, l model.Login) error
}

// Members applies the lifecycle of the members to what authz holds about them.
type Members interface {
	Suspend(ctx context.Context, userID string) error
	Resume(ctx context.Context, userID string) error
	Erase(ctx context.Context, userID string) error
}

// sessionData is the payload of gateway session events.
type sessionData struct {
	UserID    string `json:"user_id"`
	IP        string `json:"ip"`
	UserAgent string `json:"user_agent"`
	Reason    string `json:"reason"`
}

// Handler returns the event handler. Malformed events are logged and skipped.
func Handler(logins Logins, members Members, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		var apply func(ctx context.Context, userID string) error
		switch ev.Type {
		case SessionCreated, SessionFailed:
			var d sessionData
			if err := ev.Decode(&d); err != nil {
				log.ErrorContext(ctx, "dropping malformed session event", "id", ev.ID, "err", err)
				return nil
			}
			return logins.AddLogin(ctx, loginOf(ev, d))
		case MemberDeleted:
			apply = members.Suspend
		case MemberRestored:
			apply = members.Resume
		case MemberErased:
			apply = members.Erase
		default:
			return nil
		}
		if ev.Subject == "" {
			log.ErrorContext(ctx, "dropping member event without member id", "id", ev.ID)
			return nil
		}
		if err := apply(ctx, ev.Subject); err != nil {
			return fmt.Errorf("%s %s: %w", ev.Type, ev.Subject, err)
		}
		log.InfoContext(ctx, "member event applied", "type", ev.Type, "event_id", ev.ID)
		return nil
	}
}

func loginOf(ev cloudevent.Event, d sessionData) model.Login {
	l := model.Login{
		ID: ids.NewAt(ev.Time), EventID: "gateway:" + ev.ID, UserID: d.UserID, Time: ev.Time.UTC(), IP: d.IP,
		UserAgent: model.ShortUA(d.UserAgent), Outcome: model.LoginSuccess, Source: "gateway",
	}
	if l.UserID == "" && ev.ActorKind == string(principal.KindUser) {
		l.UserID = ev.ActorID
	}
	if ev.Type == SessionFailed {
		l.Outcome, l.Reason = model.LoginFailure, d.Reason
	}
	return l
}
