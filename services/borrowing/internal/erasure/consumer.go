// Package erasure consumes member erasures and pseudonymises the sheets of erased members.
package erasure

import (
	"context"
	"encoding/json"
	"log/slog"
	"regexp"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// Topic and event consumed from members.
const (
	Topic       = "members.member.v1"
	EventErased = "members.member.erased"
)

var memberRe = regexp.MustCompile(`^[0-9a-f-]{36}$`)

// Eraser pseudonymises the sheets of a member; done is false while the erasure is deferred.
type Eraser interface {
	EraseMember(ctx context.Context, memberID string) (done bool, err error)
}

// Handler applies members.member.erased events (subject = member ID). Malformed and other
// events are skipped; store errors are retried by the consumer.
func Handler(e Eraser, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
		if ev.Type != EventErased {
			return nil
		}
		if !memberRe.MatchString(ev.Subject) {
			log.WarnContext(ctx, "dropping erasure without member", "event", ev.ID)
			return nil
		}
		ctx = principal.WithContext(ev.Context(ctx), principal.Principal{ID: "borrowing", Kind: principal.KindService, RequestID: ev.ID})
		done, err := e.EraseMember(ctx, ev.Subject)
		if err == nil && !done {
			log.InfoContext(ctx, "member erasure deferred: items still borrowed", "event", ev.ID)
		}
		return err
	}
}
