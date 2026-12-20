package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

type recorder struct {
	mu        sync.Mutex
	scheduled []string
	users     []string
	unlinked  []string
	all       chan struct{}
	err       error
}

func (r *recorder) Schedule(ctx context.Context, id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if principal.FromContext(ctx).Kind == principal.KindService {
		r.scheduled = append(r.scheduled, id)
	}
}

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

func record(t *testing.T, typ, subject string, data any) *kgo.Record {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "test", typ, subject, data)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Topic: "t", Value: b}
}

func TestEvents(t *testing.T) {
	r := &recorder{}
	h := Events(r, testenv.Logger())
	ctx := context.Background()
	for _, rec := range []*kgo.Record{
		record(t, "events.event.updated", "E1", nil), record(t, "events.event.created", "", nil),
		record(t, "other.type", "E2", nil), {Topic: "t", Value: []byte("{")},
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
	h := Authz(r, testenv.Logger(), 10*time.Millisecond)
	ctx := context.Background()
	if err := h(ctx, record(t, AssignmentCreated, "A1", map[string]string{"subject_kind": "user", "subject_id": "u1"})); err != nil {
		t.Fatal(err)
	}
	_ = h(ctx, record(t, AssignmentRemoved, "A2", map[string]string{"subject_kind": "api_key", "subject_id": "k1"}))
	_ = h(ctx, &kgo.Record{Value: []byte("x")})
	if len(r.users) != 1 || r.users[0] != "u1" {
		t.Fatalf("users %v", r.users)
	}
	r.err = errors.New("down")
	if err := h(ctx, record(t, AssignmentRemoved, "A3", map[string]string{"subject_kind": "user", "subject_id": "u2"})); err == nil {
		t.Fatal("errors are retried")
	}
	_ = h(ctx, record(t, "authz.role.updated", "R1", nil))
	_ = h(ctx, record(t, "authz.role.deleted", "R1", nil))
	select {
	case <-r.all:
	case <-time.After(time.Second):
		t.Fatal("full reconcile expected")
	}
}

func TestMembers(t *testing.T) {
	r := &recorder{}
	h := Members(r, testenv.Logger())
	ctx := context.Background()
	id := "0B6F6C6E-1111-4C5E-9A3E-000000000001"
	for _, rec := range []*kgo.Record{
		record(t, MemberErased, id, nil), record(t, MemberDeleted, "bad", nil),
		record(t, "members.member.updated", id, nil), {Value: []byte("x")},
	} {
		if err := h(ctx, rec); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.unlinked) != 1 || r.unlinked[0] != testenv.User1 {
		t.Fatalf("unlinked %v", r.unlinked)
	}
}
