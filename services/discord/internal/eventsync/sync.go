package eventsync

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// Reason is the Discord audit log reason of event changes.
const Reason = "Intranet calendar synchronisation"

// Source reads the public events API.
type Source interface {
	// Event returns a public event; found is false when it is missing, deleted or not public.
	Event(ctx context.Context, id string) (PublicEvent, bool, error)
	// Upcoming returns the IDs of the public events with an occurrence in [from, to).
	Upcoming(ctx context.Context, from, to time.Time) ([]string, error)
}

// Syncer reconciles the Discord scheduled events with the public events.
type Syncer struct {
	Store     *store.Store
	API       discordapi.API
	Source    Source
	PublicURL string
	Window    time.Duration
	Log       *slog.Logger
	Now       func() time.Time

	locks sync.Map
}

func (s *Syncer) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Syncer) lock(key string) func() {
	v, _ := s.locks.LoadOrStore(key, &sync.Mutex{})
	m := v.(*sync.Mutex)
	m.Lock()
	return m.Unlock
}

// guilds returns the IDs of the authorized guilds with event sync enabled.
func (s *Syncer) guilds(ctx context.Context) (map[string]bool, error) {
	gs, err := store.Find[model.Guild](ctx, s.Store.Guilds,
		bson.D{{Key: "status", Value: model.StatusAuthorized}, {Key: "event_sync", Value: true}})
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(gs))
	for _, g := range gs {
		out[g.ID] = true
	}
	return out, nil
}

// active reads (from the primary) whether events are pushed to a guild.
func (s *Syncer) active(ctx context.Context, guildID string) (bool, error) {
	g, found, err := store.Get[model.Guild](ctx, s.Store.Guilds, store.ByID(guildID))
	return found && g.Authorized() && g.EventSync, err
}

// SyncEvent pushes, updates or removes the Discord events of one intranet event in every guild.
func (s *Syncer) SyncEvent(ctx context.Context, eventID string) error {
	defer s.lock(eventID)()
	ev, found, err := s.Source.Event(ctx, eventID)
	if err != nil {
		return err
	}
	guilds, err := s.guilds(ctx)
	if err != nil {
		return err
	}
	recs, err := store.Find[model.Synced](ctx, s.Store.SyncedEvents, store.Eq("intranet_event_id", eventID))
	if err != nil {
		return err
	}
	now := s.now()
	want := found && ev.Next != nil && ev.Next.EndsAt.After(now) && ev.Next.StartsAt.Before(now.Add(s.Window))
	byGuild := map[string]model.Synced{}
	var errs []error
	for _, r := range recs {
		if want && guilds[r.GuildID] {
			byGuild[r.GuildID] = r
		} else {
			errs = append(errs, s.remove(ctx, r))
		}
	}
	if !want {
		return errors.Join(errs...)
	}
	for g := range guilds {
		r, ok := byGuild[g]
		var prev *model.Synced
		if ok {
			prev = &r
		}
		errs = append(errs, s.push(ctx, g, ev, prev))
	}
	return errors.Join(errs...)
}

// push creates or updates the Discord event of the next occurrence of ev in a guild.
func (s *Syncer) push(ctx context.Context, guildID string, ev PublicEvent, prev *model.Synced) error {
	now := s.now()
	content := Content(ev, s.PublicURL)
	hash := Hash(content)
	future := content.Start.After(now)
	if prev != nil && !prev.EndsAt.After(now) {
		// The occurrence pushed is over: replace it with the next one.
		if err := s.remove(ctx, *prev); err != nil {
			return err
		}
		prev = nil
	}
	if prev == nil {
		if !future {
			return nil // Discord refuses events starting in the past
		}
		id, err := s.API.CreateEvent(ctx, guildID, content, Reason)
		if err != nil {
			return err
		}
		r := model.Synced{ID: model.SyncedID(guildID, ev.ID), GuildID: guildID, IntranetEventID: ev.ID, DiscordEventID: id}
		if err := s.save(ctx, "discord.event.create", r, content, hash, true); err != nil {
			return err
		}
		// Revoked or disabled while the event was being created: undo (see rolesync add).
		if ok, err := s.active(ctx, guildID); err != nil || ok {
			return err
		}
		return s.remove(ctx, r)
	}
	if prev.Hash == hash {
		return nil
	}
	err := s.API.UpdateEvent(ctx, guildID, prev.DiscordEventID, content, future, Reason)
	if errors.Is(err, discordapi.ErrNotFound) {
		// Deleted on Discord: forget it and push it again.
		if err := s.forget(ctx, *prev); err != nil {
			return err
		}
		return s.push(ctx, guildID, ev, nil)
	}
	if err != nil {
		return err
	}
	return s.save(ctx, "discord.event.update", *prev, content, hash, false)
}

// save records the pushed content. A concurrent creation of the same mapping wins: the
// duplicate Discord event is then deleted.
func (s *Syncer) save(ctx context.Context, action string, r model.Synced, c discordapi.ScheduledEvent, hash string, created bool) error {
	r.StartsAt, r.EndsAt, r.Hash, r.SyncedAt = c.Start, c.End, hash, s.now()
	rec := store.Record(ctx, action, store.GuildARN(r.GuildID)).
		WithRef("intranet_event_id", r.IntranetEventID).WithRef("discord_event_id", r.DiscordEventID)
	err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		if created {
			_, err := s.Store.SyncedEvents.InsertOne(ctx, r)
			return err
		}
		_, err := s.Store.SyncedEvents.ReplaceOne(ctx, store.ByID(r.ID), r)
		return err
	})
	if created && mongox.IsDuplicate(err) {
		return s.API.DeleteEvent(ctx, r.GuildID, r.DiscordEventID, Reason)
	}
	return err
}

// remove deletes a Discord event and its record.
func (s *Syncer) remove(ctx context.Context, r model.Synced) error {
	if err := s.API.DeleteEvent(ctx, r.GuildID, r.DiscordEventID, Reason); err != nil {
		return err
	}
	return s.forget(ctx, r)
}

func (s *Syncer) forget(ctx context.Context, r model.Synced) error {
	rec := store.Record(ctx, "discord.event.delete", store.GuildARN(r.GuildID)).
		WithRef("intranet_event_id", r.IntranetEventID).WithRef("discord_event_id", r.DiscordEventID)
	return s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		_, err := s.Store.SyncedEvents.DeleteOne(ctx, store.ByID(r.ID))
		return err
	})
}
