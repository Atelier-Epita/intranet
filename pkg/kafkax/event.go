package kafkax

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// EventFunc processes one domain event. Returning an error retries it.
type EventFunc func(ctx context.Context, ev cloudevent.Event) error

// Events adapts fn to records holding CloudEvents. fn runs with the trace of the event, as the given
// service, with the event ID as request ID. Malformed records are logged and skipped.
func Events(service string, log *slog.Logger, fn EventFunc) Handler {
	return func(ctx context.Context, rec *kgo.Record) error {
		var ev cloudevent.Event
		if err := json.Unmarshal(rec.Value, &ev); err != nil {
			log.WarnContext(ctx, "dropping malformed event", "topic", rec.Topic, "offset", rec.Offset)
			return nil
		}
		return fn(principal.WithContext(ev.Context(ctx),
			principal.Principal{ID: service, Kind: principal.KindService, RequestID: ev.ID}), ev)
	}
}
