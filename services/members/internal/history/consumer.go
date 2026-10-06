package history

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// AssignmentTopic carries role assignment events from authz.
const AssignmentTopic = "authz.assignment.v1"

// RoleChange is the projection of an authz assignment event concerning a user.
type RoleChange struct {
	ID        string    `bson:"_id"`
	MemberID  string    `bson:"member_id"`
	RoleID    string    `bson:"role_id"`
	RoleName  string    `bson:"role_name"`
	ProjectID string    `bson:"project_id,omitempty"`
	Action    string    `bson:"action"`
	At        time.Time `bson:"at"`
}

var actions = map[string]string{"authz.assignment.created": "assigned", "authz.assignment.deleted": "unassigned"}

type assignment struct {
	RoleID      string `json:"role_id"`
	RoleName    string `json:"role_name"`
	SubjectKind string `json:"subject_kind"`
	SubjectID   string `json:"subject_id"`
	ProjectID   string `json:"project_id"`
}

// Handler projects role assignments. Unknown or malformed events are skipped; store errors are retried.
func Handler(coll *mongo.Collection, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
		action, ok := actions[ev.Type]
		if !ok {
			return nil
		}
		var a assignment
		if err := ev.Decode(&a); err != nil || a.SubjectID == "" || a.RoleID == "" {
			log.WarnContext(ctx, "dropping malformed assignment", "event", ev.ID)
			return nil
		}
		if a.SubjectKind != "user" {
			return nil
		}
		at := ev.Time
		if at.IsZero() {
			at = time.Now().UTC()
		}
		_, err := coll.InsertOne(ev.Context(ctx), RoleChange{ID: ev.ID, MemberID: a.SubjectID, RoleID: a.RoleID,
			RoleName: a.RoleName, ProjectID: a.ProjectID, Action: action, At: at})
		if mongox.IsDuplicate(err) {
			return nil
		}
		return err
	}
}
