// Package consumer applies the Kafka events discord listens to: event changes (debounced event
// sync), authz role and assignment changes (role reconcile) and member deletions (unlink).
package consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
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

// Event types handled.
const (
	AssignmentCreated = "authz.assignment.created"
	AssignmentRemoved = "authz.assignment.removed"
	MemberDeleted     = "members.member.deleted"
	MemberErased      = "members.member.erased"
)

var memberRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Scheduler debounces event syncs.
type Scheduler interface {
	Schedule(ctx context.Context, id string)
}

// Roles reconciles member roles.
type Roles interface {
	ReconcileUser(ctx context.Context, userID string) error
	ReconcileAll(ctx context.Context) error
}

// Unlinker removes the link of a user.
type Unlinker interface {
	Unlink(ctx context.Context, userID string) error
}

func decode(ctx context.Context, rec *kgo.Record, log *slog.Logger) (cloudevent.Event, context.Context, bool) {
	var ev cloudevent.Event
	if err := json.Unmarshal(rec.Value, &ev); err != nil {
		log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
		return ev, ctx, false
	}
	ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: store.Service, Kind: principal.KindService, RequestID: ev.ID})
	return ev, ctx, true
}

// Events handles events.event.v1: only the subject (event ID) is read.
func Events(s Scheduler, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		ev, ctx, ok := decode(ctx, rec, log)
		if ok && ev.Subject != "" && strings.HasPrefix(ev.Type, "events.event.") {
			s.Schedule(ctx, ev.Subject)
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
func Authz(r Roles, log *slog.Logger, fullDelay time.Duration) func(context.Context, *kgo.Record) error {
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
	return func(ctx context.Context, rec *kgo.Record) error {
		ev, ctx, ok := decode(ctx, rec, log)
		switch {
		case !ok:
		case ev.Type == AssignmentCreated || ev.Type == AssignmentRemoved:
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
func Members(u Unlinker, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		ev, ctx, ok := decode(ctx, rec, log)
		if !ok || (ev.Type != MemberDeleted && ev.Type != MemberErased) {
			return nil
		}
		id := strings.ToLower(strings.TrimSpace(ev.Subject))
		if !memberRe.MatchString(id) {
			log.WarnContext(ctx, "dropping member event without member", "event", ev.ID)
			return nil
		}
		return u.Unlink(ctx, id)
	}
}
