package audit

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/trace"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func TestNew(t *testing.T) {
	ctx := principal.WithContext(context.Background(), principal.Principal{
		ID: "k1", Kind: principal.KindAPIKey, OwnerKind: principal.OwnerProject, OwnerID: "p1", IP: "1.2.3.4", RequestID: "r",
	})
	ctx = trace.ContextWithSpanContext(ctx, trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{1}, SpanID: trace.SpanID{1}}))
	r := New(ctx, "inventory", "inventory.item.update", "atl:inventory:paris:item/1", Success).WithRef("project", "p1")
	if r.ActorID != "k1" || r.OwnerID != "p1" || r.TraceID == "" || r.Refs["project"] != "p1" || r.ID == "" {
		t.Fatalf("unexpected record %+v", r)
	}
	if New(context.Background(), "s", "a", "", Denied).ActorKind != principal.KindAnonymous {
		t.Fatal("anonymous expected")
	}
}
