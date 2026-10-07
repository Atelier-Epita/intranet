package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func TestTraceIDsAdded(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter(&buf, "svc", "debug")
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}, TraceFlags: trace.FlagsSampled,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), sc)
	log.With("k", "v").DebugContext(ctx, "hello", "x", 1)

	var m map[string]any
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m["service"] != "svc" || m["trace_id"] == nil || m["msg"] != "hello" {
		t.Fatalf("unexpected log: %v", m)
	}
}

func TestParseLevel(t *testing.T) {
	for in, want := range map[string]string{"debug": "DEBUG", "WARN": "WARN", "error": "ERROR", "": "INFO"} {
		if got := parseLevel(in).String(); got != want {
			t.Errorf("parseLevel(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestWithGroup(t *testing.T) {
	var buf bytes.Buffer
	NewWithWriter(&buf, "svc", "info").WithGroup("g").Info("x", "a", 1)
	if !bytes.Contains(buf.Bytes(), []byte(`"g":{"a":1}`)) {
		t.Fatalf("group missing: %s", buf.String())
	}
}
