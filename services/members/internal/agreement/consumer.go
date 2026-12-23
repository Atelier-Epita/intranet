package agreement

import (
	"context"
	"log/slog"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

// MemberTopic carries the member erasures.
const MemberTopic = "members.member.v1"

// ErasureHandler withdraws the signature requests of erased members, which name them.
func ErasureHandler(s *Service, log *slog.Logger) kafkax.EventFunc {
	return func(ctx context.Context, ev cloudevent.Event) error {
		if ev.Type != member.EventErased || ev.Subject == "" {
			return nil
		}
		if err := s.Forget(ctx, ev.Subject); err != nil {
			log.WarnContext(ctx, "signature requests of erased member not withdrawn", "event", ev.ID, "err", err)
			return err
		}
		return nil
	}
}
