// Package consumer applies member erasures and signature outcomes to borrowing sheets.
package consumer

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
)

// Topics and events consumed from members and signatures.
const (
	MemberTopic       = "members.member.v1"
	MemberErased      = "members.member.erased"
	EnvelopeTopic     = "signatures.envelope.v1"
	EnvelopeCompleted = "signatures.envelope.completed"
	EnvelopeRejected  = "signatures.envelope.rejected"
	EnvelopeCancelled = "signatures.envelope.cancelled"
)

var memberRe = regexp.MustCompile(`^[0-9a-f-]{36}$`)

// Eraser pseudonymises the sheets of a member; done is false while the erasure is deferred.
type Eraser interface {
	EraseMember(ctx context.Context, memberID string) (done bool, err error)
}

// Erasures handles members.member.erased (subject = member ID). Store errors are retried by the
// consumer.
func Erasures(e Eraser, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		if ev.Type != MemberErased {
			return nil
		}
		if !memberRe.MatchString(ev.Subject) {
			log.WarnContext(ctx, "dropping erasure without member", "event", ev.ID)
			return nil
		}
		done, err := e.EraseMember(ctx, ev.Subject)
		if err == nil && !done {
			log.InfoContext(ctx, "member erasure deferred: items still borrowed", "event", ev.ID)
		}
		return err
	}
}

// Applier records the outcome of an envelope.
type Applier interface {
	Apply(ctx context.Context, env clients.Envelope) (sheet.Sheet, error)
}

// Envelopes applies the closing events of borrowing sheet envelopes. Only outages and concurrent
// writes are retried by the consumer.
func Envelopes(a Applier, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		if ev.Type != EnvelopeCompleted && ev.Type != EnvelopeRejected && ev.Type != EnvelopeCancelled {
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
		if err := ev.Decode(&d); err != nil || d.EnvelopeID == "" || d.Kind != sheet.EnvelopeKind {
			return nil
		}
		_, err := a.Apply(ctx, clients.Envelope{ID: d.EnvelopeID, Owner: d.Owner, Status: d.Status,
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
