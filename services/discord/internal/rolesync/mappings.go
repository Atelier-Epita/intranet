package rolesync

import (
	"context"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// MaxRoles bounds the Discord roles of one mapping.
const MaxRoles = 25

// Mappings lists the role mappings of a guild by intranet role ID.
func (s *Syncer) Mappings(ctx context.Context, guildID string, p pagination.Params) (pagination.Page[model.Mapping], error) {
	after := ""
	if p.After != nil {
		after = p.After.ID
	}
	items, err := store.Page[model.Mapping](ctx, s.Store.RoleMappings, store.Eq("guild_id", guildID), after, p.Limit+1)
	if err != nil {
		return pagination.Page[model.Mapping]{}, err
	}
	return pagination.NewPage(items, p.Limit, func(m model.Mapping) pagination.Cursor { return pagination.Cursor{ID: m.ID} }), nil
}

// PutMapping creates or replaces the mapping of an intranet role. Every Discord role must be
// assignable by the bot (422 otherwise).
func (s *Syncer) PutMapping(ctx context.Context, guildID, roleID string, discordRoleIDs []string) (model.Mapping, error) {
	if len(discordRoleIDs) > MaxRoles {
		return model.Mapping{}, problem.Validation(map[string]string{"discord_role_ids": "max"})
	}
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
		DiscordRoleIDs: ids, UpdatedAt: s.now()}
	rec := store.Record(ctx, "discord.role_mapping.put", store.MappingARN(guildID, roleID))
	err = s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		_, err := s.Store.RoleMappings.ReplaceOne(ctx, store.ByID(m.ID), m, options.Replace().SetUpsert(true))
		return err
	})
	return m, err
}

// DeleteMapping removes the mapping of an intranet role.
func (s *Syncer) DeleteMapping(ctx context.Context, guildID, roleID string) error {
	id := model.MappingID(guildID, roleID)
	rec := store.Record(ctx, "discord.role_mapping.delete", store.MappingARN(guildID, roleID))
	return s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		res, err := s.Store.RoleMappings.DeleteOne(ctx, store.ByID(id))
		if err == nil && res.DeletedCount == 0 {
			return problem.NotFound("role_mapping_not_found", "role mapping not found")
		}
		return err
	})
}

// mappingsOf returns, per intranet role, the mapped Discord roles of a guild.
func (s *Syncer) mappingsOf(ctx context.Context, guildID string) (map[string][]string, error) {
	ms, err := store.Find[model.Mapping](ctx, s.Store.RoleMappings, store.Eq("guild_id", guildID))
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
	_, err := s.Store.RoleMappings.DeleteMany(ctx, bson.D{{Key: "guild_id", Value: guildID}})
	return err
}
