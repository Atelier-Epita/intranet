package consumer_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/kafkax/kafkatest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/projects/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

type fake struct {
	mu          sync.Mutex
	roles       []project.RoleEvent
	assignments []project.Assignment
	erased      []string
	kinds       []principal.Kind
	fail        error
	seen        chan string
}

func (f *fake) record(ctx context.Context, what string) error {
	f.kinds = append(f.kinds, principal.FromContext(ctx).Kind)
	if f.seen != nil {
		f.seen <- what
	}
	return f.fail
}

func (f *fake) RoleChanged(ctx context.Context, r project.RoleEvent) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.roles = append(f.roles, r)
	return f.record(ctx, "role")
}

func (f *fake) AssignmentChanged(ctx context.Context, a project.Assignment) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.assignments = append(f.assignments, a)
	return f.record(ctx, "assignment")
}

func (f *fake) EraseMember(ctx context.Context, uid string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.erased = append(f.erased, uid)
	return f.record(ctx, uid)
}

func event(t *testing.T, typ, subject string, data any) cloudevent.Event {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "authz", typ, subject, data)
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

func record(t *testing.T, typ, subject string, data any) *kgo.Record {
	b, _ := json.Marshal(event(t, typ, subject, data))
	return &kgo.Record{Topic: "t", Value: b}
}

func TestHandler(t *testing.T) {
	f := &fake{}
	h := consumer.Handler(f, testenv.Logger())
	ctx := context.Background()
	role := map[string]any{"id": "R1", "name": "X", "scope": "project", "project_id": "P1"}
	asg := map[string]any{"id": "A1", "role_id": "R1", "subject_kind": "user", "subject_id": testenv.Member}
	for _, r := range []*kgo.Record{
		{Topic: "t", Value: []byte("nope")},
		record(t, consumer.RoleCreated, "R1", role),
		record(t, consumer.RoleDeleted, "R1", role),
		record(t, consumer.RoleUpdated, "R1", "not an object"),
		record(t, consumer.AssignmentCreated, "A1", asg),
		record(t, consumer.AssignmentRemoved, "A1", asg),
		record(t, consumer.AssignmentRemoved, "A1", map[string]any{}),
		record(t, consumer.MemberErased, testenv.Member, map[string]any{}),
		record(t, consumer.MemberErased, "not-a-member", map[string]any{}),
		record(t, "members.member.updated", testenv.Member, map[string]any{}),
	} {
		if err := h(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.roles) != 2 || f.roles[0].Deleted || !f.roles[1].Deleted || f.roles[0].ProjectID != "P1" {
		t.Fatalf("roles %+v", f.roles)
	}
	if len(f.assignments) != 2 || !f.assignments[0].Active || f.assignments[1].Active || f.assignments[0].SubjectID != testenv.Member {
		t.Fatalf("assignments %+v", f.assignments)
	}
	if len(f.erased) != 1 || f.kinds[0] != principal.KindService {
		t.Fatalf("erased %v kinds %v", f.erased, f.kinds)
	}
	f.fail = errors.New("down")
	if err := h(ctx, record(t, consumer.MemberErased, testenv.Member, map[string]any{})); err == nil {
		t.Fatal("error swallowed")
	}
}

// TestKafka consumes an erasure from a real broker.
func TestKafka(t *testing.T) {
	brokers := kafkatest.Start(t)
	cfg := kafkax.Config{Brokers: brokers, ClientID: "projects-test"}
	p, err := kafkax.NewProducer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	ev := event(t, consumer.MemberErased, testenv.Member, map[string]any{})
	ev.Source = "members"
	m, err := outbox.FromEvent(ev)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := p.Publish(ctx, []outbox.Message{m}); err != nil {
		t.Fatal(err)
	}
	f := &fake{seen: make(chan string, 1)}
	c, err := kafkax.NewConsumer(cfg, consumer.Group, consumer.Topics, consumer.Handler(f, testenv.Logger()), testenv.Logger())
	if err != nil {
		t.Fatal(err)
	}
	errc := make(chan error, 1)
	go func() { errc <- c.Run(ctx) }()
	select {
	case id := <-f.seen:
		if id != testenv.Member {
			t.Fatalf("erased %s", id)
		}
	case <-ctx.Done():
		t.Fatal("erasure not consumed")
	}
	cancel()
	<-errc
}
