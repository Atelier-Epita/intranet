package rolesync

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// ReconcileUser reconciles one intranet user in every authorized guild (link, role assignment).
func (s *Syncer) ReconcileUser(ctx context.Context, userID string) error {
	l, found, err := store.Get[model.Link](ctx, s.Store.Links, store.ByID(userID))
	if err != nil || !found {
		return err
	}
	ts, err := s.targets(ctx)
	return errors.Join(err, s.reconcile(ctx, ts, []model.Link{l}))
}

// ReconcileMember reconciles a Discord user who joined a guild, if linked.
func (s *Syncer) ReconcileMember(ctx context.Context, guildID, discordUserID string) error {
	l, found, err := store.Get[model.Link](ctx, s.Store.Links, store.Eq("discord_user_id", discordUserID))
	if err != nil || !found {
		return err
	}
	ts, err := s.targets(ctx, guildID)
	return errors.Join(err, s.reconcile(ctx, ts, []model.Link{l}))
}

// ReconcileGuild reconciles every linked user in one guild (mapping change, resync).
func (s *Syncer) ReconcileGuild(ctx context.Context, guildID string) error {
	ts, err := s.targets(ctx, guildID)
	if err != nil || len(ts) == 0 {
		return err
	}
	links, err := store.Find[model.Link](ctx, s.Store.Links, bson.D{})
	if err != nil {
		return err
	}
	return s.reconcile(ctx, ts, links)
}

// ReconcileAll reconciles every linked user in every authorized guild and removes the managed
// roles left by users who are no longer linked or in guilds that are not authorized.
func (s *Syncer) ReconcileAll(ctx context.Context) error {
	ts, terr := s.targets(ctx)
	links, err := store.Find[model.Link](ctx, s.Store.Links, bson.D{})
	if err != nil {
		return errors.Join(terr, err)
	}
	linked := map[string]bool{}
	for _, l := range links {
		linked[l.DiscordUserID] = true
	}
	users, err := s.Store.ManagedRoles.Distinct(ctx, "discord_user_id", bson.D{}).Raw()
	var stale []error
	if err == nil {
		vals, _ := users.Values()
		for _, v := range vals {
			if id, ok := v.StringValueOK(); ok && !linked[id] {
				stale = append(stale, s.RemoveUser(ctx, "", id))
			}
		}
	}
	return errors.Join(terr, err, errors.Join(stale...), s.reconcile(ctx, ts, links), s.sweep(ctx))
}

// RemoveUser removes every role the bot added to a Discord user (unlink, erasure). userID is
// the intranet user, for the audit records ("" when unknown).
func (s *Syncer) RemoveUser(ctx context.Context, userID, discordUserID string) error {
	return s.removeWhere(ctx, userID, bson.D{{Key: "discord_user_id", Value: discordUserID}})
}

// RemoveGuild removes every role the bot added in a guild and the guild mappings (revocation).
func (s *Syncer) RemoveGuild(ctx context.Context, guildID string) error {
	if err := s.removeWhere(ctx, "", bson.D{{Key: "guild_id", Value: guildID}}); err != nil {
		return err
	}
	return s.deleteGuildMappings(ctx, guildID)
}

// ForgetGuild drops the records of a guild the bot was removed from (nothing to undo on Discord).
func (s *Syncer) ForgetGuild(ctx context.Context, guildID string) error {
	_, err := s.Store.ManagedRoles.DeleteMany(ctx, bson.D{{Key: "guild_id", Value: guildID}})
	if err != nil {
		return err
	}
	return s.deleteGuildMappings(ctx, guildID)
}

func (s *Syncer) removeWhere(ctx context.Context, userID string, filter bson.D) error {
	rs, err := store.Find[model.Managed](ctx, mongox.Primary(s.Store.ManagedRoles), filter)
	if err != nil {
		return err
	}
	var errs []error
	for _, r := range rs {
		unlock := s.lock(r.GuildID + ":" + r.DiscordUserID)
		err := s.remove(ctx, r, userID, true)
		unlock()
		if err != nil && !errors.Is(err, discordapi.ErrNotFound) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
