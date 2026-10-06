package apikey

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
)

// Topic carries API key lifecycle events from authz.
const Topic = "authz.apikey.v1"

// invalidating lists the event suffixes that drop cache entries.
var invalidating = []string{".revoked", ".rotated", ".deleted"}

// HandleEvent invalidates the cache on revoked/rotated/deleted events.
// The key ID is read from data.key_id, data.id or the subject.
// Errors are logged, never retried: cache entries expire on their own.
func (a *Authenticator) HandleEvent(ctx context.Context, rec *kgo.Record) error {
	var e cloudevent.Event
	if err := json.Unmarshal(rec.Value, &e); err != nil {
		a.log.WarnContext(ctx, "invalid api key event", "offset", rec.Offset, "err", err)
		return nil
	}
	if !invalidates(e.Type) {
		return nil
	}
	id := keyID(e)
	if id == "" {
		a.log.WarnContext(ctx, "api key event without key id", "type", e.Type)
		return nil
	}
	if err := a.Invalidate(ctx, id); err != nil {
		a.log.WarnContext(ctx, "api key cache invalidation failed", "key_id", id, "err", err)
	}
	return nil
}

// keyID reads data.key_id, then data.id, then the event subject (the aggregate ID).
func keyID(e cloudevent.Event) string {
	var d struct {
		KeyID string `json:"key_id"`
		ID    string `json:"id"`
	}
	_ = e.Decode(&d)
	for _, id := range []string{d.KeyID, d.ID, e.Subject} {
		if id != "" {
			return id
		}
	}
	return ""
}

func invalidates(typ string) bool {
	for _, s := range invalidating {
		if strings.HasSuffix(typ, s) {
			return true
		}
	}
	return false
}
