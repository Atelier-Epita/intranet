package signing_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
)

func event(t *testing.T, typ, subject string, data any) cloudevent.Event {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "test", typ, subject, data)
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

func TestHandler(t *testing.T) {
	var calls []signing.Envelope
	var fail error
	h := signing.Handler(map[string]func(context.Context, signing.Envelope) error{
		"borrowing_sheet": func(_ context.Context, env signing.Envelope) error {
			calls = append(calls, env)
			return fail
		},
	}, testkit.Logger())
	at := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	ok := map[string]any{"envelope_id": "env-1", "owner": "atl:borrowing:paris:sheet/x", "kind": "borrowing_sheet",
		"status": "completed", "signed_file_id": "f1", "certificate_file_id": "f2", "completed_at": at}
	malformed := event(t, signing.EventCompleted, "env-1", nil)
	malformed.Data = json.RawMessage(`"x"`)
	for _, ev := range []cloudevent.Event{
		malformed,
		event(t, "signatures.envelope.signed", "env-1", ok),
		event(t, signing.EventCompleted, "env-1", map[string]any{"envelope_id": "env-1", "kind": "member_application"}),
		event(t, signing.EventCompleted, "env-1", map[string]any{"kind": "borrowing_sheet"}),
		event(t, signing.EventCompleted, "env-1", ok),
		event(t, signing.EventRejected, "env-1", ok),
	} {
		if err := h(t.Context(), ev); err != nil {
			t.Fatal(err)
		}
	}
	if len(calls) != 2 || calls[0].Owner != ok["owner"] || calls[0].SignedFileID != "f1" ||
		calls[0].CertificateFileID != "f2" || !calls[0].CompletedAt.Equal(at) {
		t.Fatalf("applied %+v", calls)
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
		fail = tc.fail
		if err := h(t.Context(), event(t, signing.EventCancelled, "env-1", ok)); (err != nil) != tc.retry {
			t.Errorf("%v: retried %v, want %v", tc.fail, err != nil, tc.retry)
		}
	}
}
