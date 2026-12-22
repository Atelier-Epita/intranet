// Package consumer applies the Kafka events discord listens to: event changes (debounced event
// sync), authz role and assignment changes (role reconcile) and member deletions (unlink).
package consumer

import (
	"context"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
)

// Consumer groups and topics.
const (
	EventsGroup  = "discord-events"
	EventsTopic  = "events.event.v1"
	AuthzGroup   = "discord-roles"
	MembersGroup = "discord-members"
	MembersTopic = "members.member.v1"
)

// AuthzTopics are the authz topics consumed.
var AuthzTopics = []string{"authz.assignment.v1", "authz.role.v1"}

var memberRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Roles reconciles member roles.
type Roles interface {
	ReconcileUser(ctx context.Context, userID string) error
	ReconcileAll(ctx context.Context) error
}

// Events handles events.event.v1: only the subject (event ID) is read, and given to schedule.
func Events(schedule func(ctx context.Context, id string)) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		if ev.Subject != "" && strings.HasPrefix(ev.Type, "events.event.") {
			schedule(ctx, ev.Subject)
		}
		return nil
	}
}

type assignmentData struct {
	SubjectKind string `json:"subject_kind"`
	SubjectID   string `json:"subject_id"`
}

// Authz handles authz.assignment.v1 (reconcile the user) and authz.role.v1 (full reconcile,
// coalesced over fullDelay).
func Authz(r Roles, log *slog.Logger, fullDelay time.Duration) kafkax.EventFunc {
	var mu sync.Mutex
	var pending *time.Timer
	full := func(ctx context.Context) {
		mu.Lock()
		defer mu.Unlock()
		if pending != nil {
			pending.Stop()
		}
		ctx = context.WithoutCancel(ctx)
		pending = time.AfterFunc(fullDelay, func() {
			ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
			defer cancel()
			if err := r.ReconcileAll(ctx); err != nil {
				log.WarnContext(ctx, "discord role reconcile failed", "err", err)
			}
		})
	}
	return func(ctx context.Context, ev cloudevent.Event) error {
		switch {
		case ev.Type == "authz.assignment.created" || ev.Type == "authz.assignment.removed":
			var d assignmentData
			if err := ev.Decode(&d); err != nil || d.SubjectKind != "user" || d.SubjectID == "" {
				return nil
			}
			return r.ReconcileUser(ctx, d.SubjectID)
		case strings.HasPrefix(ev.Type, "authz.role."):
			full(ctx)
		}
		return nil
	}
}

// Members handles members.member.v1: a deleted or erased member is unlinked.
func Members(unlink func(ctx context.Context, userID string) error, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		if ev.Type != "members.member.deleted" && ev.Type != "members.member.erased" {
			return nil
		}
		id := strings.ToLower(strings.TrimSpace(ev.Subject))
		if !memberRe.MatchString(id) {
			log.WarnContext(ctx, "dropping member event without member", "event", ev.ID)
			return nil
		}
		return unlink(ctx, id)
	}
}
