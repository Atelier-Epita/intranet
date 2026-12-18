// Package jobs runs the periodic reconciliation of envelopes with Documenso.
package jobs

import (
	"context"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/signatures/internal/files"
)

// BatchSize bounds the envelopes refreshed per run.
const BatchSize = 100

// Syncer refreshes stale envelopes.
type Syncer interface {
	SyncStale(ctx context.Context, age time.Duration, limit int) error
}

// Reconcile returns the job refreshing envelopes unchanged for age (missed webhooks).
func Reconcile(s Syncer, age time.Duration) func(context.Context) error {
	return func(ctx context.Context) error {
		ctx = principal.WithContext(ctx, principal.Principal{ID: files.ServiceID, Kind: principal.KindService})
		return s.SyncStale(ctx, age, BatchSize)
	}
}
