// Package cloudevent implements the CloudEvents 1.0 JSON envelope used on Kafka.
package cloudevent

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.opentelemetry.io/otel/propagation"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// Event is a CloudEvents 1.0 structured-mode event.
type Event struct {
	SpecVersion     string          `json:"specversion"`
	ID              string          `json:"id"`
	Source          string          `json:"source"`
	Type            string          `json:"type"`
	Subject         string          `json:"subject,omitempty"`
	Time            time.Time       `json:"time"`
	DataContentType string          `json:"datacontenttype"`
	Data            json.RawMessage `json:"data"`
	TraceParent     string          `json:"traceparent,omitempty"`
	ActorKind       string          `json:"atlactorkind,omitempty"`
	ActorID         string          `json:"atlactorid,omitempty"`
	Site            string          `json:"atlsite,omitempty"`
	Version         int64           `json:"atlversion,omitempty"`
}

// New builds an event from ctx (principal, trace) and data.
// typ follows "<service>.<aggregate>.<event>", e.g. "members.member.created".
func New(ctx context.Context, source, typ, subject string, data any) (Event, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return Event{}, fmt.Errorf("cloudevent: marshal data: %w", err)
	}
	p := principal.FromContext(ctx)
	carrier := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(ctx, carrier)
	return Event{
		SpecVersion: "1.0", ID: ids.New(), Source: source, Type: typ, Subject: subject,
		Time: time.Now().UTC(), DataContentType: "application/json", Data: raw,
		TraceParent: carrier.Get("traceparent"), ActorKind: string(p.Kind), ActorID: p.ID,
	}, nil
}

// Context returns ctx enriched with the event trace parent.
func (e Event) Context(ctx context.Context) context.Context {
	if e.TraceParent == "" {
		return ctx
	}
	return propagation.TraceContext{}.Extract(ctx, propagation.MapCarrier{"traceparent": e.TraceParent})
}

// Decode unmarshals the event data into dst.
func (e Event) Decode(dst any) error {
	if err := json.Unmarshal(e.Data, dst); err != nil {
		return fmt.Errorf("cloudevent: decode %s: %w", e.Type, err)
	}
	return nil
}
