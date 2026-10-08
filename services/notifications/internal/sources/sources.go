// Package sources turns producer events (Kafka), Alertmanager alerts and expiring trainings into
// dispatch requests: one notification type and one recipient rule per source.
package sources

import (
	"context"
	"encoding/json"
	"log/slog"
	"regexp"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/dispatch"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
)

// Group is the consumer group of the notifications sources.
const Group = "notifications-sources"

// Topics consumed by notifications.
var Topics = []string{
	"borrowing.reminder.v1", "borrowing.sheet.v1", "inventory.stock.v1", "inventory.issue.v1", "inventory.maintenance.v1",
	"finance.purchase.v1", "finance.expense.v1", "finance.invoice.v1", "bank.connection.v1", "projects.project.v1",
	"events.event.v1", "members.member.v1", "notifications.broadcast.v1",
}

// Dispatcher delivers requests.
type Dispatcher interface {
	Dispatch(ctx context.Context, r dispatch.Request) (dispatch.Result, error)
}

// HolderResolver lists the users holding a permission on a resource.
type HolderResolver interface {
	Of(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) ([]string, error)
}

// OptIns lists the users who enabled an opt-in type.
type OptIns interface {
	OptedIn(ctx context.Context, typ string) ([]string, error)
}

// Directory lists active members.
type Directory interface {
	ActiveIDs(ctx context.Context, maxIDs int) ([]string, error)
}

// Creators remembers who created finance invoices.
type Creators interface {
	SetCreator(ctx context.Context, invoiceID, userID string) error
	Creator(ctx context.Context, invoiceID string) (string, error)
}

// Eraser removes the data of an erased member.
type Eraser interface {
	Erase(ctx context.Context, userID string) error
}

// Handler maps consumed events to dispatch requests.
type Handler struct {
	Dispatcher Dispatcher
	Holders    HolderResolver
	OptIns     OptIns
	Directory  Directory
	Creators   Creators
	Eraser     Eraser
	// MaxBroadcast caps the recipients of a broadcast.
	MaxBroadcast int
	Log          *slog.Logger
}

type mapper func(ctx context.Context, h *Handler, ev cloudevent.Event) error

var mappers = map[string]mapper{}

func on(typ string, m mapper) { mappers[typ] = m }

var (
	idRe   = regexp.MustCompile(`^[0-9A-Za-z_-]{1,64}$`)
	siteRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
)

func validID(s string) bool   { return idRe.MatchString(s) }
func validSite(s string) bool { return siteRe.MatchString(s) }

// Handle implements kafkax.Handler. Malformed and unrelated events are skipped; store, authz and
// members errors are retried by the consumer.
func (h *Handler) Handle(ctx context.Context, rec *kgo.Record) error {
	var ev cloudevent.Event
	if err := json.Unmarshal(rec.Value, &ev); err != nil || ev.ID == "" {
		h.Log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
		return nil
	}
	m, ok := mappers[ev.Type]
	if !ok {
		return nil
	}
	ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: clients.ServiceID, Kind: principal.KindService, RequestID: ev.ID})
	return m(ctx, h, ev)
}

// decode decodes ev data, logging and skipping malformed payloads (ok false).
func (h *Handler) decode(ctx context.Context, ev cloudevent.Event, dst any) bool {
	if err := ev.Decode(dst); err != nil {
		h.Log.WarnContext(ctx, "dropping malformed payload", "event", ev.ID, "type", ev.Type)
		return false
	}
	return true
}

// message builds the message of a source event.
func message(ev cloudevent.Event, typ, site, link string, params map[string]string) model.Message {
	actor := ""
	if ev.ActorKind == string(principal.KindUser) {
		actor = ev.ActorID
	}
	at := ev.Time
	if at.IsZero() {
		at = time.Now().UTC()
	}
	for k, v := range params {
		params[k] = clip(v, 500)
	}
	return model.Message{EventID: ev.ID, Type: typ, SiteID: site, Link: link, Params: params, OccurredAt: at, ActorID: actor}
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func siteARN(site string) arn.ARN { return arn.New("settings", site, "site", site) }

func projectARN(site, id string) arn.ARN { return arn.New("projects", site, "project", id) }

// parents returns the site parent and, when set and valid, the project parent.
func parents(site, project string) []arn.ARN {
	ps := []arn.ARN{siteARN(site)}
	if validID(project) {
		ps = append(ps, projectARN(site, project))
	}
	return ps
}

// toHolders dispatches m to the holders of permission on target (plus extra users).
func (h *Handler) toHolders(ctx context.Context, m model.Message, permission string, target arn.ARN, ps []arn.ARN, extra ...string) error {
	users, err := h.Holders.Of(ctx, permission, target, ps...)
	if err != nil {
		return err
	}
	_, err = h.Dispatcher.Dispatch(ctx, dispatch.Request{Message: m, Users: append(users, extra...)})
	return err
}

// toUsers dispatches m to users.
func (h *Handler) toUsers(ctx context.Context, m model.Message, users ...string) error {
	_, err := h.Dispatcher.Dispatch(ctx, dispatch.Request{Message: m, Users: users})
	return err
}

func rfc3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
