package cloudevent

import (
	"context"
	"encoding/json"
	"testing"

	"go.opentelemetry.io/otel/trace"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func TestRoundTrip(t *testing.T) {
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: "u1", Kind: principal.KindUser})
	sc := trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{9}, SpanID: trace.SpanID{9}, TraceFlags: 1})
	ctx = trace.ContextWithSpanContext(ctx, sc)

	e, err := New(ctx, "members", "members.member.created", "m1", map[string]string{"id": "m1"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(e)
	var got Event
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	var data map[string]string
	if err := got.Decode(&data); err != nil || data["id"] != "m1" || got.ActorID != "u1" {
		t.Fatalf("decode: %v %+v", err, got)
	}
	if trace.SpanContextFromContext(got.Context(context.Background())).TraceID() != sc.TraceID() {
		t.Fatal("trace not propagated")
	}
	if (Event{}).Context(ctx) != ctx {
		t.Fatal("empty traceparent must keep ctx")
	}
	if _, err := New(ctx, "s", "t", "", make(chan int)); err == nil {
		t.Fatal("expected marshal error")
	}
	if err := (Event{Data: []byte("{")}).Decode(&data); err == nil {
		t.Fatal("expected decode error")
	}
}
