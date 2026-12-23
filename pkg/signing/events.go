package signing

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Topic carries the envelope events; their closing types are the ones owner services react to.
const (
	Topic          = "signatures.envelope.v1"
	EventCompleted = "signatures.envelope.completed"
	EventRejected  = "signatures.envelope.rejected"
	EventCancelled = "signatures.envelope.cancelled"
)

// Handler applies the closing events of the envelopes of the given kinds. Only outages and
// concurrent writes are retried by the consumer.
func Handler(apply map[string]func(context.Context, Envelope) error, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		if ev.Type != EventCompleted && ev.Type != EventRejected && ev.Type != EventCancelled {
			return nil
		}
		var d struct {
			EnvelopeID        string     `json:"envelope_id"`
			Owner             string     `json:"owner"`
			Kind              string     `json:"kind"`
			Status            string     `json:"status"`
			SignedFileID      string     `json:"signed_file_id"`
			CertificateFileID string     `json:"certificate_file_id"`
			CompletedAt       *time.Time `json:"completed_at"`
		}
		if err := ev.Decode(&d); err != nil || d.EnvelopeID == "" || apply[d.Kind] == nil {
			return nil
		}
		err := apply[d.Kind](ctx, Envelope{ID: d.EnvelopeID, Owner: d.Owner, Status: d.Status,
			SignedFileID: d.SignedFileID, CertificateFileID: d.CertificateFileID, CompletedAt: d.CompletedAt})
		if err != nil && !retriable(err) {
			log.WarnContext(ctx, "dropping envelope event", "event", ev.ID, "err", err)
			return nil
		}
		return err
	}
}

func retriable(err error) bool {
	st := problem.From(err).Status
	return st == http.StatusConflict || (st >= 500 && st != http.StatusBadGateway)
}
