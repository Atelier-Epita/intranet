// Package consumer applies the authz role/assignment events (project member lists) and the
// member erasures consumed from Kafka.
package consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"regexp"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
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

type roleData struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Scope     string `json:"scope"`
	ProjectID string `json:"project_id"`
}

type assignmentData struct {
	ID          string `json:"id"`
	RoleID      string `json:"role_id"`
	SubjectKind string `json:"subject_kind"`
	SubjectID   string `json:"subject_id"`
}

// Handler dispatches records to s. Malformed and unrelated events are skipped; store and authz
// errors are retried by the consumer.
func Handler(s Syncer, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
		ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: clients.ServiceID, Kind: principal.KindService, RequestID: ev.ID})
		switch ev.Type {
		case RoleCreated, RoleUpdated, RoleDeleted:
			var d roleData
			if err := ev.Decode(&d); err != nil || d.ID == "" {
				log.WarnContext(ctx, "dropping malformed role event", "event", ev.ID)
				return nil
			}
			return s.RoleChanged(ctx, project.RoleEvent{ID: d.ID, Name: d.Name, Scope: d.Scope, ProjectID: d.ProjectID, Deleted: ev.Type == RoleDeleted})
		case AssignmentCreated, AssignmentRemoved:
			var d assignmentData
			if err := ev.Decode(&d); err != nil || d.ID == "" {
				log.WarnContext(ctx, "dropping malformed assignment event", "event", ev.ID)
				return nil
			}
			return s.AssignmentChanged(ctx, project.Assignment{ID: d.ID, RoleID: d.RoleID, SubjectKind: d.SubjectKind,
				SubjectID: d.SubjectID, Active: ev.Type == AssignmentCreated})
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
