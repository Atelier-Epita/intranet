// Package consumer applies the authz role/assignment events (project member lists) and the
// member erasures consumed from Kafka.
package consumer

import (
	"context"
	"log/slog"
	"regexp"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
)

// Group is the consumer group of the projects service.
const Group = "projects-sync"

// Topics consumed by projects.
var Topics = []string{"authz.role.v1", "authz.assignment.v1", "members.member.v1"}

// Event types handled.
const (
	RoleCreated       = "authz.role.created"
	RoleUpdated       = "authz.role.updated"
	RoleDeleted       = "authz.role.deleted"
	AssignmentCreated = "authz.assignment.created"
	AssignmentRemoved = "authz.assignment.removed"
	MemberErased      = "members.member.erased"
)

// Syncer applies the consumed changes.
type Syncer interface {
	RoleChanged(ctx context.Context, r project.RoleEvent) error
	AssignmentChanged(ctx context.Context, a project.Assignment) error
	EraseMember(ctx context.Context, uid string) error
}

var memberRe = regexp.MustCompile(`^[0-9a-f-]{36}$`)

// Handler dispatches events to s. Malformed and unrelated events are skipped; store and authz
// errors are retried by the consumer.
func Handler(s Syncer, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		switch ev.Type {
		case RoleCreated, RoleUpdated, RoleDeleted:
			var r project.RoleEvent
			if err := ev.Decode(&r); err != nil || r.ID == "" {
				log.WarnContext(ctx, "dropping malformed role event", "event", ev.ID)
				return nil
			}
			r.Deleted = ev.Type == RoleDeleted
			return s.RoleChanged(ctx, r)
		case AssignmentCreated, AssignmentRemoved:
			var a project.Assignment
			if err := ev.Decode(&a); err != nil || a.ID == "" {
				log.WarnContext(ctx, "dropping malformed assignment event", "event", ev.ID)
				return nil
			}
			a.Active = ev.Type == AssignmentCreated
			return s.AssignmentChanged(ctx, a)
		case MemberErased:
			if !memberRe.MatchString(ev.Subject) {
				log.WarnContext(ctx, "dropping erasure without member", "event", ev.ID)
				return nil
			}
			return s.EraseMember(ctx, ev.Subject)
		}
		return nil
	}
}
