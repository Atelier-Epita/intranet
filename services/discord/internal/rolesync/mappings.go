package rolesync

import (
	"context"
	"slices"

	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// Mappings returns up to limit role mappings of a guild after the given ID.
func (s *Syncer) Mappings(ctx context.Context, guildID, after string, limit int) ([]model.Mapping, error) {
	return mongox.Page[model.Mapping](ctx, s.Store.RoleMappings, store.Eq("guild_id", guildID), after, limit)
}

// PutMapping creates or replaces the mapping of an intranet role. Every Discord role must be
// assignable by the bot (422 otherwise).
func (s *Syncer) PutMapping(ctx context.Context, guildID, roleID string, discordRoleIDs []string) (model.Mapping, error) {
	ok, err := s.assignable(ctx, guildID)
	if err != nil {
		return model.Mapping{}, err
	}
	ids := slices.Compact(slices.Sorted(slices.Values(discordRoleIDs)))
	for _, id := range ids {
		if !ok[id] {
			p := problem.Validation(map[string]string{"discord_role_ids": "not_assignable"})
			p.Detail = "role " + id + " cannot be assigned by the bot"
			return model.Mapping{}, p
		}
	}
	m := model.Mapping{ID: model.MappingID(guildID, roleID), GuildID: guildID, IntranetRoleID: roleID,
		DiscordRoleIDs: ids, UpdatedAt: s.Clock.Now()}
	rec := s.Store.Record(ctx, "discord.role_mapping.put", store.MappingARN(guildID, roleID).String())
	err = s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		_, err := s.Store.RoleMappings.ReplaceOne(ctx, mongox.ByID(m.ID), m, options.Replace().SetUpsert(true))
		return err
	})
	return m, err
}

// DeleteMapping removes the mapping of an intranet role.
func (s *Syncer) DeleteMapping(ctx context.Context, guildID, roleID string) error {
	id := model.MappingID(guildID, roleID)
	rec := s.Store.Record(ctx, "discord.role_mapping.delete", store.MappingARN(guildID, roleID).String())
	return s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		res, err := s.Store.RoleMappings.DeleteOne(ctx, mongox.ByID(id))
		if err == nil && res.DeletedCount == 0 {
			return problem.NotFound("role_mapping_not_found", "role mapping not found")
		}
		return err
	})
}

// mappingsOf returns, per intranet role, the mapped Discord roles of a guild.
func (s *Syncer) mappingsOf(ctx context.Context, guildID string) (map[string][]string, error) {
	ms, err := mongox.Find[model.Mapping](ctx, s.Store.RoleMappings, store.Eq("guild_id", guildID))
	if err != nil {
		return nil, err
	}
	out := make(map[string][]string, len(ms))
	for _, m := range ms {
		out[m.IntranetRoleID] = m.DiscordRoleIDs
	}
	return out, nil
}

// deleteGuildMappings removes every mapping of a guild (revocation).
func (s *Syncer) deleteGuildMappings(ctx context.Context, guildID string) error {
	_, err := s.Store.RoleMappings.DeleteMany(ctx, store.Eq("guild_id", guildID))
	return err
}
