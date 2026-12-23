package consumer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

type fakeEraser struct {
	calls []string
	fail  error
}

func (f *fakeEraser) EraseMember(_ context.Context, id string) (bool, error) {
	f.calls = append(f.calls, id)
	return false, f.fail
}

func event(t *testing.T, typ, subject string, data any) cloudevent.Event {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "test", typ, subject, data)
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

func TestErasures(t *testing.T) {
	f := &fakeEraser{}
	h := consumer.Erasures(f, testkit.Logger())
	for _, ev := range []cloudevent.Event{
		event(t, "members.member.updated", testenv.Member, nil),
		event(t, consumer.MemberErased, "not-a-member", nil),
		event(t, consumer.MemberErased, testenv.Member, nil),
	} {
		if err := h(t.Context(), ev); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.calls) != 1 || f.calls[0] != testenv.Member {
		t.Fatalf("erased %v", f.calls)
	}
	f.fail = errors.New("down")
	if err := h(t.Context(), event(t, consumer.MemberErased, testenv.Member, nil)); err == nil {
		t.Fatal("store error swallowed")
	}
}
