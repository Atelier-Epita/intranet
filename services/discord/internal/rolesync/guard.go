package rolesync

import (
	"context"
	"errors"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// errNotAuthorized aborts the recording of a grant in a guild no longer authorized.
var errNotAuthorized = errors.New("rolesync: guild not authorized")

// authorized reads (from the primary) whether the bot may act in a guild.
func (s *Syncer) authorized(ctx context.Context, guildID string) (bool, error) {
	g, found, err := mongox.Get[model.Guild](ctx, s.Store.Guilds, mongox.ByID(guildID))
	return found && g.Authorized(), err
}

// sweep removes the managed roles left in guilds that are not authorized (a grant undone
// midway during a revocation, a guild forgotten while a grant was in flight). When the bot is
// no longer in the guild there is nothing to undo on Discord: the records are dropped.
func (s *Syncer) sweep(ctx context.Context) error {
	ids, err := store.Distinct(ctx, mongox.Primary(s.Store.ManagedRoles), "guild_id")
	if err != nil {
		return err
	}
	var errs []error
	for _, id := range ids {
		if ok, err := s.authorized(ctx, id); err != nil || ok {
			errs = append(errs, err)
			continue
		}
		_, err := s.API.Guild(ctx, id)
		if errors.Is(err, discordapi.ErrNotFound) {
			_, err = s.Store.ManagedRoles.DeleteMany(ctx, store.Eq("guild_id", id))
		} else if err == nil {
			err = s.removeWhere(ctx, "", store.Eq("guild_id", id))
		}
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
