package signing_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/signing"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

type fakeApplier struct {
	calls []clients.Envelope
	kinds []principal.Kind
	fail  error
}

func (f *fakeApplier) Apply(ctx context.Context, env clients.Envelope) (sheet.Sheet, error) {
	f.calls = append(f.calls, env)
	f.kinds = append(f.kinds, principal.FromContext(ctx).Kind)
	return sheet.Sheet{}, f.fail
}

func record(t *testing.T, typ string, data map[string]any) *kgo.Record {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "signatures", typ, "env-1", data)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Topic: signing.Topic, Value: b}
}

func TestHandler(t *testing.T) {
	f := &fakeApplier{}
	h := signing.Handler(f, testenv.Logger())
	ctx := context.Background()
	at := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	ok := map[string]any{"envelope_id": "env-1", "owner": "atl:borrowing:paris:sheet/x", "kind": sheet.EnvelopeKind,
		"status": "completed", "signed_file_id": "f1", "certificate_file_id": "f2", "completed_at": at}
	other := map[string]any{"envelope_id": "env-1", "kind": "member_application"}
	for _, r := range []*kgo.Record{
		{Topic: signing.Topic, Value: []byte("nope")},
		record(t, "signatures.envelope.signed", ok),
		record(t, signing.EventCompleted, other),
		record(t, signing.EventCompleted, map[string]any{"kind": sheet.EnvelopeKind}),
		record(t, signing.EventCompleted, ok),
		record(t, signing.EventRejected, ok),
	} {
		if err := h(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.calls) != 2 || f.calls[0].SignedFileID != "f1" || !f.calls[0].CompletedAt.Equal(at) || f.kinds[0] != principal.KindService {
		t.Fatalf("calls %+v", f.calls)
	}
	f.fail = problem.Unavailable("down")
	if err := h(ctx, record(t, signing.EventCancelled, ok)); err == nil {
		t.Fatal("outage swallowed")
	}
	f.fail = problem.Conflict("concurrent_modification", "retry")
	if err := h(ctx, record(t, signing.EventCancelled, ok)); err == nil {
		t.Fatal("concurrent write swallowed")
	}
	for _, fail := range []error{problem.BadGateway("broken"), problem.Validation(map[string]string{"x": "y"})} {
		f.fail = fail
		if err := h(ctx, record(t, signing.EventCompleted, ok)); err != nil {
			t.Fatalf("permanent error retried: %v", err)
		}
	}
	f.fail = errors.New("store")
	if err := h(ctx, record(t, signing.EventCompleted, ok)); err == nil {
		t.Fatal("internal error swallowed")
	}
}
