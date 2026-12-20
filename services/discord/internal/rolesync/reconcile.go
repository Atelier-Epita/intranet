package rolesync

import (
	"context"
	"errors"
	"maps"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// Reason is the Discord audit log reason of role changes.
const Reason = "Intranet role synchronisation"

// batch bounds the links reconciled per authz call.
const batch = 100

// target is an authorized guild with its mappings and assignable roles.
type target struct {
	id         string
	mappings   map[string][]string
	assignable map[string]bool
}

func (s *Syncer) targets(ctx context.Context, guildIDs ...string) ([]target, error) {
	filter := bson.D{{Key: "status", Value: model.StatusAuthorized}}
	if len(guildIDs) > 0 {
		filter = append(filter, bson.E{Key: "_id", Value: bson.D{{Key: "$in", Value: guildIDs}}})
	}
	guilds, err := store.Find[model.Guild](ctx, s.Store.Guilds, filter)
	if err != nil {
		return nil, err
	}
	var out []target
	var errs []error
	for _, g := range guilds {
		t := target{id: g.ID}
		if t.mappings, err = s.mappingsOf(ctx, g.ID); err == nil {
			t.assignable, err = s.assignable(ctx, g.ID)
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		out = append(out, t)
	}
	return out, errors.Join(errs...)
}

// desired returns the Discord roles a user holding intranetRoles should have in t.
func (t target) desired(intranetRoles []string) map[string]bool {
	out := map[string]bool{}
	for _, r := range intranetRoles {
		for _, d := range t.mappings[r] {
			if t.assignable[d] {
				out[d] = true
			}
		}
	}
	return out
}

// reconcile applies the mappings of the targets to the given links.
func (s *Syncer) reconcile(ctx context.Context, ts []target, links []model.Link) error {
	if len(ts) == 0 || len(links) == 0 {
		return nil
	}
	var errs []error
	for start := 0; start < len(links); start += batch {
		part := links[start:min(start+batch, len(links))]
		ids := make([]string, len(part))
		for i, l := range part {
			ids[i] = l.UserID
		}
		roles, err := s.Roles.UserRoles(ctx, ids)
		if err != nil {
			return errors.Join(append(errs, err)...)
		}
		for _, l := range part {
			for _, t := range ts {
				if err := s.apply(ctx, t.id, l, t.desired(roles[l.UserID])); err != nil {
					errs = append(errs, err)
				}
			}
		}
	}
	return errors.Join(errs...)
}

// apply makes the managed roles of a member match desired. Roles the member already holds
// without the bot having added them are left alone (and not recorded).
func (s *Syncer) apply(ctx context.Context, guildID string, l model.Link, desired map[string]bool) error {
	defer s.lock(guildID + ":" + l.DiscordUserID)()
	m, err := s.API.Member(ctx, guildID, l.DiscordUserID)
	if errors.Is(err, discordapi.ErrNotFound) {
		return s.forget(ctx, guildID, l.DiscordUserID) // left the guild: Discord dropped the roles
	}
	if err != nil {
		return err
	}
	managed, err := s.managed(ctx, guildID, l.DiscordUserID)
	if err != nil {
		return err
	}
	isManaged := map[string]bool{}
	for _, r := range managed {
		isManaged[r.DiscordRoleID] = true
	}
	for _, role := range slices.Sorted(maps.Keys(desired)) {
		if slices.Contains(m.RoleIDs, role) {
			continue // already held: ours if recorded, the admins' otherwise
		}
		if err := s.add(ctx, guildID, l, role); err != nil {
			return err
		}
	}
	for _, r := range managed {
		if desired[r.DiscordRoleID] {
			continue
		}
		if err := s.remove(ctx, r, l.UserID, slices.Contains(m.RoleIDs, r.DiscordRoleID)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Syncer) managed(ctx context.Context, guildID, discordUserID string) ([]model.Managed, error) {
	return store.Find[model.Managed](ctx, s.Store.ManagedRoles,
		bson.D{{Key: "guild_id", Value: guildID}, {Key: "discord_user_id", Value: discordUserID}})
}

func roleRecord(ctx context.Context, action, guildID, userID, roleID string) audit.Record {
	r := store.Record(ctx, action, store.GuildARN(guildID)).WithRef("discord_role_id", roleID)
	if userID != "" {
		r = r.WithRef("link", store.LinkARN(userID).String())
	}
	return r
}

// add records the role as managed, adds it on Discord, then checks the guild again.
//
// Race with a revocation (Revoke marks the guild revoking, then RemoveGuild reads the managed
// records and undoes them): the record is upserted in a transaction that also requires the
// guild to be authorized, so no record is created once the revocation started. A record created
// just before can still have its Discord call land after RemoveGuild read the records; hence the
// guild status is read again (primary) after the Discord call, and the grant is undone if the
// guild is no longer authorized. Either the re-read sees the revocation (and undoes the grant),
// or it ran before the guild was marked, in which case the role and its record already existed
// when RemoveGuild read the records, and RemoveGuild removes them. ReconcileAll sweeps whatever
// an undo failing midway leaves behind.
func (s *Syncer) add(ctx context.Context, guildID string, l model.Link, roleID string) error {
	doc := model.Managed{ID: model.ManagedID(guildID, l.DiscordUserID, roleID), GuildID: guildID,
		DiscordUserID: l.DiscordUserID, DiscordRoleID: roleID, CreatedAt: s.now()}
	rec := roleRecord(ctx, "discord.member_role.add", guildID, l.UserID, roleID)
	err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		if ok, err := s.authorized(ctx, guildID); err != nil {
			return err
		} else if !ok {
			return errNotAuthorized
		}
		_, err := s.Store.ManagedRoles.UpdateOne(ctx, store.ByID(doc.ID),
			bson.D{{Key: "$setOnInsert", Value: doc}}, options.UpdateOne().SetUpsert(true))
		return err
	})
	if errors.Is(err, errNotAuthorized) {
		return nil // revoked meanwhile: nothing to add
	}
	if err != nil {
		return err
	}
	if err := s.API.AddRole(ctx, guildID, l.DiscordUserID, roleID, Reason); err != nil {
		return err
	}
	if ok, err := s.authorized(ctx, guildID); err != nil || ok {
		return err
	}
	return s.remove(ctx, doc, l.UserID, true)
}

// remove removes a managed role on Discord (when held) then forgets it.
func (s *Syncer) remove(ctx context.Context, r model.Managed, userID string, held bool) error {
	if held {
		err := s.API.RemoveRole(ctx, r.GuildID, r.DiscordUserID, r.DiscordRoleID, Reason)
		if err != nil && !errors.Is(err, discordapi.ErrNotFound) {
			return err
		}
	}
	rec := roleRecord(ctx, "discord.member_role.remove", r.GuildID, userID, r.DiscordRoleID)
	return s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		_, err := s.Store.ManagedRoles.DeleteOne(ctx, store.ByID(r.ID))
		return err
	})
}

// forget drops the managed records of a member who left a guild.
func (s *Syncer) forget(ctx context.Context, guildID, discordUserID string) error {
	_, err := s.Store.ManagedRoles.DeleteMany(ctx,
		bson.D{{Key: "guild_id", Value: guildID}, {Key: "discord_user_id", Value: discordUserID}})
	return err
}
