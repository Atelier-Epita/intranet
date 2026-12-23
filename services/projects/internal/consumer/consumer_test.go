package consumer_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/projects/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

type fake struct {
	roles       []project.RoleEvent
	assignments []project.Assignment
	erased      []string
	orders      []production.OrderEvent
	fail        error
}

func (f *fake) OrderChanged(_ context.Context, e production.OrderEvent) error {
	f.orders = append(f.orders, e)
	return f.fail
}

func (f *fake) RoleChanged(_ context.Context, r project.RoleEvent) error {
	f.roles = append(f.roles, r)
	return f.fail
}

func (f *fake) AssignmentChanged(_ context.Context, a project.Assignment) error {
	f.assignments = append(f.assignments, a)
	return f.fail
}

func (f *fake) EraseMember(_ context.Context, uid string) error {
	f.erased = append(f.erased, uid)
	return f.fail
}

func TestHandler(t *testing.T) {
	f := &fake{}
	handle := func(typ, subject string, data any) error {
		t.Helper()
		ev, err := cloudevent.New(context.Background(), "authz", typ, subject, data)
		if err != nil {
			t.Fatal(err)
		}
		if topic := outbox.TopicOf(typ); !slices.Contains(consumer.Topics, topic) {
			t.Errorf("topic %s of %s not consumed", topic, typ)
		}
		return consumer.Handler(f, f, testkit.Logger())(context.Background(), ev)
	}
	role := map[string]any{"id": "R1", "name": "X", "scope": "project", "project_id": "P1"}
	asg := map[string]any{"id": "A1", "role_id": "R1", "subject_kind": "user", "subject_id": testenv.Member}
	for _, e := range []struct {
		typ, subject string
		data         any
	}{
		{consumer.RoleCreated, "R1", role},
		{consumer.RoleDeleted, "R1", role},
		{consumer.RoleUpdated, "R1", "not an object"},
		{consumer.AssignmentCreated, "A1", asg},
		{consumer.AssignmentRemoved, "A1", asg},
		{consumer.AssignmentRemoved, "A1", map[string]any{}},
		{consumer.MemberErased, testenv.Member, nil},
		{consumer.MemberErased, "not-a-member", nil},
		{"members.member.updated", testenv.Member, nil},
		{"sales.order.confirmed", "O1", map[string]any{"order_id": "O1", "status": "confirmed", "revision": 2}},
		{"sales.order.confirmed", "O1", "not an object"},
	} {
		if err := handle(e.typ, e.subject, e.data); err != nil {
			t.Fatal(err)
		}
	}
	created := project.RoleEvent{ID: "R1", Name: "X", Scope: "project", ProjectID: "P1"}
	deleted := created
	deleted.Deleted = true
	if !slices.Equal(f.roles, []project.RoleEvent{created, deleted}) {
		t.Fatalf("roles %+v", f.roles)
	}
	removed := project.Assignment{ID: "A1", RoleID: "R1", SubjectKind: "user", SubjectID: testenv.Member}
	assigned := removed
	assigned.Active = true
	if !slices.Equal(f.assignments, []project.Assignment{assigned, removed}) {
		t.Fatalf("assignments %+v", f.assignments)
	}
	if !slices.Equal(f.erased, []string{testenv.Member}) {
		t.Fatalf("erased %v", f.erased)
	}
	if len(f.orders) != 1 || f.orders[0].OrderID != "O1" || f.orders[0].Revision != 2 || f.orders[0].At.IsZero() {
		t.Fatalf("orders %+v", f.orders)
	}
	f.fail = errors.New("down")
	if handle(consumer.MemberErased, testenv.Member, nil) == nil {
		t.Fatal("error swallowed")
	}
}
