package consumer_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/consumer"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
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

type fakeApplier struct {
	calls []clients.Envelope
	fail  error
}

func (f *fakeApplier) Apply(_ context.Context, env clients.Envelope) (sheet.Sheet, error) {
	f.calls = append(f.calls, env)
	return sheet.Sheet{}, f.fail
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

func TestEnvelopes(t *testing.T) {
	f := &fakeApplier{}
	h := consumer.Envelopes(f, testkit.Logger())
	at := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	ok := map[string]any{"envelope_id": "env-1", "owner": "atl:borrowing:paris:sheet/x", "kind": sheet.EnvelopeKind,
		"status": "completed", "signed_file_id": "f1", "certificate_file_id": "f2", "completed_at": at}
	malformed := event(t, consumer.EnvelopeCompleted, "env-1", nil)
	malformed.Data = json.RawMessage(`"x"`)
	for _, ev := range []cloudevent.Event{
		malformed,
		event(t, "signatures.envelope.signed", "env-1", ok),
		event(t, consumer.EnvelopeCompleted, "env-1", map[string]any{"envelope_id": "env-1", "kind": "member_application"}),
		event(t, consumer.EnvelopeCompleted, "env-1", map[string]any{"kind": sheet.EnvelopeKind}),
		event(t, consumer.EnvelopeCompleted, "env-1", ok),
		event(t, consumer.EnvelopeRejected, "env-1", ok),
	} {
		if err := h(t.Context(), ev); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.calls) != 2 || f.calls[0].Owner != ok["owner"] || f.calls[0].SignedFileID != "f1" ||
		f.calls[0].CertificateFileID != "f2" || !f.calls[0].CompletedAt.Equal(at) {
		t.Fatalf("applied %+v", f.calls)
	}
	for _, tc := range []struct {
		fail  error
		retry bool
	}{
		{problem.Unavailable("down"), true},
		{problem.Conflict("concurrent_modification", "retry"), true},
		{errors.New("store"), true},
		{problem.BadGateway("broken"), false},
		{problem.Validation(map[string]string{"x": "y"}), false},
	} {
		f.fail = tc.fail
		if err := h(t.Context(), event(t, consumer.EnvelopeCancelled, "env-1", ok)); (err != nil) != tc.retry {
			t.Errorf("%v: retried %v, want %v", tc.fail, err != nil, tc.retry)
		}
	}
}
