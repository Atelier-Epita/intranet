package eventsync

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// SyncAll reconciles every public event of the window and every synced event.
func (s *Syncer) SyncAll(ctx context.Context) error {
	now := s.now()
	ids, err := s.Source.Upcoming(ctx, now, now.Add(s.Window))
	if err != nil {
		return err
	}
	synced, err := s.Store.SyncedEvents.Distinct(ctx, "intranet_event_id", bson.D{}).Raw()
	if err != nil {
		return err
	}
	vals, _ := synced.Values()
	for _, v := range vals {
		if id, ok := v.StringValueOK(); ok {
			ids = append(ids, id)
		}
	}
	seen := map[string]bool{}
	var errs []error
	for _, id := range ids {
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
	recs, err := store.Find[model.Synced](ctx, s.Store.SyncedEvents, store.Eq("guild_id", guildID))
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

// Page lists the events synced to a guild.
func (s *Syncer) Page(ctx context.Context, guildID string, p pagination.Params) (pagination.Page[model.Synced], error) {
	after := ""
	if p.After != nil {
		after = p.After.ID
	}
	items, err := store.Page[model.Synced](ctx, s.Store.SyncedEvents, store.Eq("guild_id", guildID), after, p.Limit+1)
	if err != nil {
		return pagination.Page[model.Synced]{}, err
	}
	return pagination.NewPage(items, p.Limit, func(r model.Synced) pagination.Cursor { return pagination.Cursor{ID: r.ID} }), nil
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
