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

// errNotAuthorized aborts the recording of a grant in a guild no longer authorized.
var errNotAuthorized = errors.New("rolesync: guild not authorized")

// authorized reads (from the primary) whether the bot may act in a guild.
func (s *Syncer) authorized(ctx context.Context, guildID string) (bool, error) {
	g, found, err := store.Get[model.Guild](ctx, s.Store.Guilds, store.ByID(guildID))
	return found && g.Authorized(), err
}

// sweep removes the managed roles left in guilds that are not authorized (a grant undone
// midway during a revocation, a guild forgotten while a grant was in flight). When the bot is
// no longer in the guild there is nothing to undo on Discord: the records are dropped.
func (s *Syncer) sweep(ctx context.Context) error {
	raw, err := mongox.Primary(s.Store.ManagedRoles).Distinct(ctx, "guild_id", bson.D{}).Raw()
	if err != nil {
		return err
	}
	vals, err := raw.Values()
	if err != nil {
		return err
	}
	var errs []error
	for _, v := range vals {
		id, ok := v.StringValueOK()
		if !ok {
			continue
		}
		if ok, err := s.authorized(ctx, id); err != nil || ok {
			errs = append(errs, err)
			continue
		}
		if _, err := s.API.Guild(ctx, id); errors.Is(err, discordapi.ErrNotFound) {
			_, err = s.Store.ManagedRoles.DeleteMany(ctx, store.Eq("guild_id", id))
			errs = append(errs, err)
			continue
		} else if err != nil {
			errs = append(errs, err)
			continue
		}
		errs = append(errs, s.removeWhere(ctx, "", store.Eq("guild_id", id)))
	}
	return errors.Join(errs...)
}
