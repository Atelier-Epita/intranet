package consumer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

type recorder struct {
	scheduled []string
	users     []string
	unlinked  []string
	all       chan struct{}
	err       error
}

func (r *recorder) Schedule(_ context.Context, id string) { r.scheduled = append(r.scheduled, id) }

func (r *recorder) ReconcileUser(_ context.Context, id string) error {
	r.users = append(r.users, id)
	return r.err
}

func (r *recorder) ReconcileAll(context.Context) error {
	r.all <- struct{}{}
	return errors.New("down")
}

func (r *recorder) Unlink(_ context.Context, id string) error {
	r.unlinked = append(r.unlinked, id)
	return r.err
}

func event(t *testing.T, typ, subject string, data any) cloudevent.Event {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "test", typ, subject, data)
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

func TestEvents(t *testing.T) {
	r := &recorder{}
	h := Events(r.Schedule)
	ctx := context.Background()
	for _, rec := range []cloudevent.Event{
		event(t, "events.event.updated", "E1", nil), event(t, "events.event.created", "", nil),
		event(t, "other.type", "E2", nil),
	} {
		if err := h(ctx, rec); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.scheduled) != 1 || r.scheduled[0] != "E1" {
		t.Fatalf("scheduled %v", r.scheduled)
	}
}

func TestAuthz(t *testing.T) {
	r := &recorder{all: make(chan struct{}, 1)}
	h := Authz(r, testkit.Logger(), 10*time.Millisecond)
	ctx := context.Background()
	if err := h(ctx, event(t, "authz.assignment.created", "A1", map[string]string{"subject_kind": "user", "subject_id": "u1"})); err != nil {
		t.Fatal(err)
	}
	_ = h(ctx, event(t, "authz.assignment.removed", "A2", map[string]string{"subject_kind": "api_key", "subject_id": "k1"}))
	if len(r.users) != 1 || r.users[0] != "u1" {
		t.Fatalf("users %v", r.users)
	}
	r.err = errors.New("down")
	if err := h(ctx, event(t, "authz.assignment.removed", "A3", map[string]string{"subject_kind": "user", "subject_id": "u2"})); err == nil {
		t.Fatal("errors are retried")
	}
	_ = h(ctx, event(t, "authz.role.updated", "R1", nil))
	_ = h(ctx, event(t, "authz.role.deleted", "R1", nil))
	select {
	case <-r.all:
	case <-time.After(time.Second):
		t.Fatal("full reconcile expected")
	}
}

func TestMembers(t *testing.T) {
	r := &recorder{}
	h := Members(r.Unlink, testkit.Logger())
	ctx := context.Background()
	id := "0B6F6C6E-1111-4C5E-9A3E-000000000001"
	for _, rec := range []cloudevent.Event{
		event(t, "members.member.erased", id, nil), event(t, "members.member.deleted", "bad", nil),
		event(t, "members.member.updated", id, nil),
	} {
		if err := h(ctx, rec); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.unlinked) != 1 || r.unlinked[0] != testenv.User1 {
		t.Fatalf("unlinked %v", r.unlinked)
	}
}
