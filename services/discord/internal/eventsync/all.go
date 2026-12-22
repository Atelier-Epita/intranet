package eventsync

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// SyncAll reconciles every public event of the window and every synced event.
func (s *Syncer) SyncAll(ctx context.Context) error {
	now := s.Clock.Now()
	ids, err := s.Source.Upcoming(ctx, now, now.Add(s.Window))
	if err != nil {
		return err
	}
	synced, err := store.Distinct(ctx, s.Store.SyncedEvents, "intranet_event_id")
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	var errs []error
	for _, id := range append(ids, synced...) { // soonest first: Discord caps the events of a guild
		if seen[id] || ctx.Err() != nil {
			continue
		}
		seen[id] = true
		errs = append(errs, s.SyncEvent(ctx, id))
	}
	return errors.Join(errs...)
}

// RemoveGuild deletes every Discord event pushed to a guild (revocation, sync disabled).
func (s *Syncer) RemoveGuild(ctx context.Context, guildID string) error {
	recs, err := mongox.Find[model.Synced](ctx, s.Store.SyncedEvents, store.Eq("guild_id", guildID))
	if err != nil {
		return err
	}
	var errs []error
	for _, r := range recs {
		errs = append(errs, s.remove(ctx, r))
	}
	return errors.Join(errs...)
}

// ForgetGuild drops the records of a guild the bot was removed from.
func (s *Syncer) ForgetGuild(ctx context.Context, guildID string) error {
	_, err := s.Store.SyncedEvents.DeleteMany(ctx, store.Eq("guild_id", guildID))
	return err
}

// Page returns up to limit events synced to a guild after the given ID.
func (s *Syncer) Page(ctx context.Context, guildID, after string, limit int) ([]model.Synced, error) {
	return mongox.Page[model.Synced](ctx, s.Store.SyncedEvents, store.Eq("guild_id", guildID), after, limit)
}

// Debouncer coalesces the changes of an event: the event is synced once, Delay after its last
// change. A lost change is repaired by the periodic reconcile.
type Debouncer struct {
	Sync  func(ctx context.Context, id string) error
	Delay time.Duration
	Log   *slog.Logger

	mu     sync.Mutex
	timers map[string]*time.Timer
}

// Schedule (re)arms the sync of id; ctx values (not its cancellation) are kept.
func (d *Debouncer) Schedule(ctx context.Context, id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timers == nil {
		d.timers = map[string]*time.Timer{}
	}
	if t, ok := d.timers[id]; ok {
		t.Stop()
	}
	ctx = context.WithoutCancel(ctx)
	var t *time.Timer
	t = time.AfterFunc(d.Delay, func() {
		d.mu.Lock()
		if d.timers[id] == t {
			delete(d.timers, id)
		}
		d.mu.Unlock()
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		if err := d.Sync(ctx, id); err != nil {
			d.Log.WarnContext(ctx, "discord event sync failed", "event", id, "err", err)
		}
	})
	d.timers[id] = t
}
