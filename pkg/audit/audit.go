// Package audit defines audit records. Records never contain PII: only identifiers.
package audit

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/trace"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// Topic receives every audit record.
const Topic = "audit.records.v1"

// Outcome of an audited action.
type Outcome string

// Outcomes.
const (
	Success Outcome = "success"
	Denied  Outcome = "denied"
	Failure Outcome = "failure"
)

// Record is one audited action.
type Record struct {
	ID        string         `json:"id" bson:"_id"`
	Time      time.Time      `json:"time" bson:"time"`
	Service   string         `json:"service" bson:"service"`
	Action    string         `json:"action" bson:"action"`
	Resource  string         `json:"resource,omitempty" bson:"resource,omitempty"`
	Outcome   Outcome        `json:"outcome" bson:"outcome"`
	ActorKind principal.Kind `json:"actor_kind" bson:"actor_kind"`
	ActorID   string         `json:"actor_id,omitempty" bson:"actor_id,omitempty"`
	OwnerKind string         `json:"owner_kind,omitempty" bson:"owner_kind,omitempty"`
	OwnerID   string         `json:"owner_id,omitempty" bson:"owner_id,omitempty"`
	AdminMode bool           `json:"admin_mode,omitempty" bson:"admin_mode,omitempty"`
	IP        string         `json:"ip,omitempty" bson:"ip,omitempty"`
	RequestID string         `json:"request_id,omitempty" bson:"request_id,omitempty"`
	TraceID   string         `json:"trace_id,omitempty" bson:"trace_id,omitempty"`
	// Refs holds related identifiers (IDs or ARNs only, never names or free text).
	Refs map[string]string `json:"refs,omitempty" bson:"refs,omitempty"`
}

// New builds a record for the principal and trace found in ctx.
func New(ctx context.Context, service, action, resource string, outcome Outcome) Record {
	p := principal.FromContext(ctx)
	r := Record{
		ID: ids.New(), Time: time.Now().UTC(), Service: service, Action: action, Resource: resource,
		Outcome: outcome, ActorKind: p.Kind, ActorID: p.ID, OwnerKind: string(p.OwnerKind), OwnerID: p.OwnerID,
		AdminMode: p.AdminMode, IP: p.IP, RequestID: p.RequestID,
	}
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		r.TraceID = sc.TraceID().String()
	}
	return r
}

// WithRef adds a related identifier.
func (r Record) WithRef(key, id string) Record {
	if r.Refs == nil {
		r.Refs = map[string]string{}
	}
	r.Refs[key] = id
	return r
}
