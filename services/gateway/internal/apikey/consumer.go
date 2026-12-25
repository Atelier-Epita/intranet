package apikey

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
)

// Topic carries API key lifecycle events from authz.
const Topic = "authz.apikey.v1"

// invalidating lists the event suffixes that drop cache entries.
var invalidating = []string{".revoked", ".rotated", ".deleted", ".suspended", ".resumed"}

// HandleEvent invalidates the cache on the events that change what a key gives access to.
// The key ID is read from data.key_id, data.id or the subject.
// Errors are logged, never retried: cache entries expire on their own.
func (a *Authenticator) HandleEvent(ctx context.Context, e cloudevent.Event) error {
	if !slices.ContainsFunc(invalidating, func(s string) bool { return strings.HasSuffix(e.Type, s) }) {
		return nil
	}
	var d struct {
		KeyID string `json:"key_id"`
		ID    string `json:"id"`
	}
	_ = e.Decode(&d)
	id := cmp.Or(d.KeyID, d.ID, e.Subject)
	if id == "" {
		a.log.WarnContext(ctx, "api key event without key id", "type", e.Type)
		return nil
	}
	if err := a.Invalidate(ctx, id); err != nil {
		a.log.WarnContext(ctx, "api key cache invalidation failed", "key_id", id, "err", err)
	}
	return nil
}
