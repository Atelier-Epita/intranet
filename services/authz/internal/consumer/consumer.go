// Package consumer handles the Kafka events consumed by authz: gateway sessions (login
// history) and member erasure.
package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// Topics consumed by authz.
var Topics = []string{"gateway.session.v1", "members.member.v1"}

// Event types handled.
const (
	SessionCreated = "gateway.session.created"
	SessionFailed  = "gateway.session.failed"
	MemberErased   = "members.member.erased"
)

// MaxUserAgent bounds the stored user agent.
const MaxUserAgent = 200

// Logins stores login attempts.
type Logins interface {
	AddLogin(ctx context.Context, l model.Login) error
}

// Eraser removes everything authz holds about a user.
type Eraser interface {
	Erase(ctx context.Context, userID string) error
}

// ServiceContext returns ctx acting as the authz service (background jobs).
func ServiceContext(ctx context.Context) context.Context {
	return principal.WithContext(ctx, principal.Principal{ID: model.Service, Kind: principal.KindService})
}

// sessionData is the payload of gateway session events.
type sessionData struct {
	UserID    string `json:"user_id"`
	IP        string `json:"ip"`
	UserAgent string `json:"user_agent"`
	Reason    string `json:"reason"`
}

// memberData is the payload of member events.
type memberData struct {
	ID string `json:"id"`
}

// Handler returns the Kafka handler. Malformed events are logged and skipped.
func Handler(logins Logins, eraser Eraser, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.ErrorContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset, "err", err)
			return nil
		}
		ctx = ServiceContext(ev.Context(ctx))
		switch ev.Type {
		case SessionCreated, SessionFailed:
			var d sessionData
			if err := ev.Decode(&d); err != nil {
				log.ErrorContext(ctx, "dropping malformed session event", "id", ev.ID, "err", err)
				return nil
			}
			return logins.AddLogin(ctx, loginOf(ev, d))
		case MemberErased:
			var d memberData
			_ = ev.Decode(&d)
			id := d.ID
			if id == "" {
				id = ev.Subject
			}
			if id == "" {
				log.ErrorContext(ctx, "dropping erasure without member id", "id", ev.ID)
				return nil
			}
			if err := eraser.Erase(ctx, id); err != nil {
				return fmt.Errorf("erase %s: %w", id, err)
			}
			log.InfoContext(ctx, "member erased from authz", "event_id", ev.ID)
		}
		return nil
	}
}

func loginOf(ev cloudevent.Event, d sessionData) model.Login {
	l := model.Login{
		ID: ids.NewAt(ev.Time), EventID: "gateway:" + ev.ID, UserID: d.UserID, Time: ev.Time.UTC(), IP: d.IP,
		UserAgent: ShortUA(d.UserAgent), Outcome: model.LoginSuccess, Source: "gateway",
	}
	if l.UserID == "" && ev.ActorKind == string(principal.KindUser) {
		l.UserID = ev.ActorID
	}
	if ev.Type == SessionFailed {
		l.Outcome, l.Reason = model.LoginFailure, d.Reason
	}
	return l
}

// ShortUA truncates a user agent.
func ShortUA(ua string) string {
	ua = strings.TrimSpace(ua)
	if len(ua) > MaxUserAgent {
		return strings.ToValidUTF8(ua[:MaxUserAgent], "")
	}
	return ua
}
