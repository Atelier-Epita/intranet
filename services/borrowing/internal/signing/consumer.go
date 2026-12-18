// Package signing consumes the envelope events of the signatures service and records the
// signature outcome of borrowing sheets.
package signing

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
)

// Topic and events consumed from signatures.
const (
	Topic          = "signatures.envelope.v1"
	EventCompleted = "signatures.envelope.completed"
	EventRejected  = "signatures.envelope.rejected"
	EventCancelled = "signatures.envelope.cancelled"
)

// Applier records the outcome of an envelope.
type Applier interface {
	Apply(ctx context.Context, env clients.Envelope) (sheet.Sheet, error)
}

type eventData struct {
	EnvelopeID        string     `json:"envelope_id"`
	Owner             string     `json:"owner"`
	Kind              string     `json:"kind"`
	Status            string     `json:"status"`
	SignedFileID      string     `json:"signed_file_id"`
	CertificateFileID string     `json:"certificate_file_id"`
	CompletedAt       *time.Time `json:"completed_at"`
}

// Handler applies the closing events of borrowing sheet envelopes. Malformed and other events
// are skipped; store errors are retried by the consumer.
func Handler(a Applier, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
		if ev.Type != EventCompleted && ev.Type != EventRejected && ev.Type != EventCancelled {
			return nil
		}
		var d eventData
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.EnvelopeID == "" || d.Kind != sheet.EnvelopeKind {
			return nil
		}
		ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: "borrowing", Kind: principal.KindService, RequestID: ev.ID})
		_, err := a.Apply(ctx, clients.Envelope{ID: d.EnvelopeID, Owner: d.Owner, Status: d.Status,
			SignedFileID: d.SignedFileID, CertificateFileID: d.CertificateFileID, CompletedAt: d.CompletedAt})
		if err != nil && !retriable(err) {
			log.WarnContext(ctx, "dropping envelope event", "event", ev.ID, "err", err)
			return nil
		}
		return err
	}
}

// retriable reports whether an error may pass on retry: outages and concurrent writes.
func retriable(err error) bool {
	st := problem.From(err).Status
	return st == http.StatusConflict || (st >= 500 && st != http.StatusBadGateway)
}
