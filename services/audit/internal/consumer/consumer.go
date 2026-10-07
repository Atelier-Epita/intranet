// Package consumer writes audit records received from Kafka.
package consumer

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
)

// Writer stores records.
type Writer interface {
	Insert(ctx context.Context, r audit.Record) error
}

// Handler returns the Kafka handler. Malformed records are logged and skipped.
func Handler(w Writer, log *slog.Logger) func(context.Context, *kgo.Record) error {
	return func(ctx context.Context, rec *kgo.Record) error {
		var r audit.Record
		if err := json.Unmarshal(rec.Value, &r); err != nil || r.ID == "" {
			log.ErrorContext(ctx, "dropping malformed audit record", "offset", rec.Offset, "err", err)
			return nil
		}
		return w.Insert(ctx, r)
	}
}
