// Package guilds tracks the guilds the bot belongs to: a guild joined is pending until an
// intranet admin authorizes it; revoking undoes what the bot did there and forgets the guild.
package guilds

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/rolesync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// Service manages guilds.
type Service struct {
	Store  *store.Store
	API    discordapi.API
	Roles  *rolesync.Syncer
	Events *eventsync.Syncer
	Clock  clock.Func
}

// ErrNotFound is returned for unknown guilds.
var ErrNotFound = problem.NotFound("guild_not_found", "guild not found")

// Get loads a guild.
func (s *Service) Get(ctx context.Context, id string) (model.Guild, error) {
	g, found, err := mongox.Get[model.Guild](ctx, s.Store.Guilds, mongox.ByID(id))
	if err == nil && !found {
		err = ErrNotFound
	}
	return g, err
}

// Filter selects the guilds a caller may list.
type Filter struct {
	// Authorized lists the authorized guilds; AuthorizedIDs restricts them unless AllAuthorized.
	Authorized    bool
	AllAuthorized bool
	AuthorizedIDs []string
	// Pending lists the pending guilds.
	Pending bool
}

// List returns up to limit guilds after the given ID.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]model.Guild, error) {
	var or bson.A
	if f.Authorized && (f.AllAuthorized || len(f.AuthorizedIDs) > 0) {
		c := bson.D{{Key: "status", Value: model.StatusAuthorized}}
		if !f.AllAuthorized {
			c = append(c, bson.E{Key: "_id", Value: bson.D{{Key: "$in", Value: f.AuthorizedIDs}}})
		}
		or = append(or, c)
	}
	if f.Pending {
		or = append(or, bson.D{{Key: "status", Value: model.StatusPending}})
	}
	if len(or) == 0 {
		return nil, nil
	}
	return mongox.Page[model.Guild](ctx, s.Store.Guilds, bson.D{{Key: "$or", Value: or}}, after, limit)
}

// Joined records a guild the bot belongs to as pending, unless known.
func (s *Service) Joined(ctx context.Context, id string) error {
	now := s.Clock.Now()
	g := model.Guild{ID: id, Status: model.StatusPending, CreatedAt: now, UpdatedAt: now}
	return s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		res, err := s.Store.Guilds.UpdateOne(ctx, mongox.ByID(id), bson.D{{Key: "$setOnInsert", Value: g}},
			options.UpdateOne().SetUpsert(true))
		if err != nil || res.UpsertedCount == 0 {
			return docstore.Effects{}, err
		}
		return docstore.Effects{Audit: []audit.Record{s.Store.Record(ctx, "discord.guild.join", store.GuildARN(id).String())}}, nil
	})
}

// Left forgets a guild the bot was removed from.
func (s *Service) Left(ctx context.Context, id string) error {
	if err := errors.Join(s.Roles.ForgetGuild(ctx, id), s.Events.ForgetGuild(ctx, id)); err != nil {
		return err
	}
	return s.delete(ctx, id, "discord.guild.leave")
}

func (s *Service) delete(ctx context.Context, id, action string) error {
	return s.Store.Tx(ctx, []audit.Record{s.Store.Record(ctx, action, store.GuildARN(id).String())}, func(ctx context.Context) error {
		_, err := s.Store.Guilds.DeleteOne(ctx, mongox.ByID(id))
		return err
	})
}

// Discover records the guilds the bot belongs to and forgets the others (missed gateway events).
func (s *Service) Discover(ctx context.Context) error {
	live, err := s.API.Guilds(ctx)
	if err != nil {
		return err
	}
	in := map[string]bool{}
	var errs []error
	for _, g := range live {
		in[g.ID] = true
		errs = append(errs, s.Joined(ctx, g.ID))
	}
	known, err := mongox.Find[model.Guild](ctx, s.Store.Guilds, bson.D{})
	if err != nil {
		return errors.Join(append(errs, err)...)
	}
	for _, g := range known {
		if !in[g.ID] {
			errs = append(errs, s.Left(ctx, g.ID))
		}
	}
	return errors.Join(errs...)
}

// Authorize lets the bot act in a pending guild it still belongs to.
func (s *Service) Authorize(ctx context.Context, id string) (model.Guild, error) {
	g, err := s.Get(ctx, id)
	if err != nil {
		return g, err
	}
	if g.Status != model.StatusPending {
		return g, problem.Conflict("guild_not_pending", "guild is not pending")
	}
	if _, err := s.API.Guild(ctx, id); errors.Is(err, discordapi.ErrNotFound) {
		return g, errors.Join(s.Left(ctx, id), ErrNotFound)
	} else if err != nil {
		return g, err
	}
	now := s.Clock.Now()
	g.Status, g.AuthorizedAt, g.AuthorizedBy, g.UpdatedAt = model.StatusAuthorized, &now, principal.FromContext(ctx).ID, now
	err = s.Store.Tx(ctx, []audit.Record{s.Store.Record(ctx, "discord.guild.authorize", store.GuildARN(id).String())}, func(ctx context.Context) error {
		res, err := s.Store.Guilds.ReplaceOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "status", Value: model.StatusPending}}, g)
		if err == nil && res.MatchedCount == 0 {
			return problem.Conflict("guild_not_pending", "guild is no longer pending")
		}
		return err
	})
	return g, err
}

// Revoke removes the managed roles and the synced events of a guild, forgets it and leaves it
// when asked. The guild is first marked revoking (atomically, from the status read), so no
// reconcile acts there any more; a revocation interrupted midway is finished by FinishRevokes.
func (s *Service) Revoke(ctx context.Context, id string, leave bool) error {
	g, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	leave = leave || g.RevokeLeave
	rec := s.Store.Record(ctx, "discord.guild.revoke", store.GuildARN(id).String())
	err = s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		res, err := s.Store.Guilds.UpdateOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "status", Value: g.Status}},
			bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: model.StatusRevoking},
				{Key: "revoke_leave", Value: leave}, {Key: "updated_at", Value: s.Clock.Now()}}}})
		if err == nil && res.MatchedCount == 0 {
			return problem.Conflict("guild_changed", "guild changed meanwhile, retry")
		}
		return err
	})
	if err != nil {
		return err
	}
	return s.finishRevoke(ctx, id, leave)
}

// finishRevoke undoes what the bot did in a revoking guild, leaves it if asked and forgets it.
func (s *Service) finishRevoke(ctx context.Context, id string, leave bool) error {
	if err := errors.Join(s.Roles.RemoveGuild(ctx, id), s.Events.RemoveGuild(ctx, id)); err != nil {
		return err
	}
	if leave {
		if err := s.API.LeaveGuild(ctx, id); err != nil {
			return err
		}
	}
	return s.delete(ctx, id, "discord.guild.forget")
}

// FinishRevokes completes the revocations interrupted midway (crash, Discord failure).
func (s *Service) FinishRevokes(ctx context.Context) error {
	gs, err := mongox.Find[model.Guild](ctx, s.Store.Guilds, store.Eq("status", model.StatusRevoking))
	if err != nil {
		return err
	}
	var errs []error
	for _, g := range gs {
		errs = append(errs, s.finishRevoke(ctx, g.ID, g.RevokeLeave))
	}
	return errors.Join(errs...)
}

// SetEventSync enables or disables the event sync of an authorized guild; disabling deletes
// the Discord events pushed there.
func (s *Service) SetEventSync(ctx context.Context, id string, on bool) (model.Guild, error) {
	g, err := s.Get(ctx, id)
	if err != nil || g.EventSync == on {
		return g, err
	}
	if !on {
		if err := s.Events.RemoveGuild(ctx, id); err != nil {
			return g, err
		}
	}
	g.EventSync, g.UpdatedAt = on, s.Clock.Now()
	err = s.Store.Tx(ctx, []audit.Record{s.Store.Record(ctx, "discord.guild.update", store.GuildARN(id).String())}, func(ctx context.Context) error {
		_, err := s.Store.Guilds.UpdateOne(ctx, mongox.ByID(id), bson.D{{Key: "$set", Value: bson.D{
			{Key: "event_sync", Value: on}, {Key: "updated_at", Value: g.UpdatedAt}}}})
		return err
	})
	return g, err
}
