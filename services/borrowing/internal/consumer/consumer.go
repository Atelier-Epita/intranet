// Package consumer applies member erasures to borrowing sheets.
package consumer

import (
	"context"
	"log/slog"
	"regexp"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
)

// Topic and event consumed from members.
const (
	MemberTopic  = "members.member.v1"
	MemberErased = "members.member.erased"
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
