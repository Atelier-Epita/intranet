package api

import (
	"context"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/discord/internal/guilds"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// Guild is the guild view: the stored settings plus what Discord says of it.
type Guild struct {
	ID                 string     `json:"id"`
	Name               string     `json:"name"`
	IconURL            string     `json:"icon_url"`
	Status             string     `json:"status"`
	EventSync          bool       `json:"event_sync"`
	AuthorizedAt       *time.Time `json:"authorized_at,omitempty"`
	BotTopRolePosition int        `json:"bot_top_role_position"`
}

func guildView(g model.Guild, i guilds.Info) Guild {
	return Guild{ID: g.ID, Name: i.Name, IconURL: i.IconURL, Status: g.Status, EventSync: g.EventSync,
		AuthorizedAt: g.AuthorizedAt, BotTopRolePosition: i.BotTopRolePosition}
}

// info returns the live guild information; Discord failures degrade to an empty one.
func (h *Handler) info(ctx context.Context, id string) guilds.Info {
	i, err := h.Info.Get(ctx, id)
	if err != nil {
		h.Log.WarnContext(ctx, "discord guild info unavailable", "guild", id, "err", err)
	}
	return i
}

// snowflakeRe matches Discord IDs.
var snowflakeRe = regexp.MustCompile(`^[0-9]{1,20}$`)

type listQuery struct {
	Status string `form:"status" binding:"omitempty,oneof=authorized pending"`
}

func (h *Handler) listGuilds(c *gin.Context) {
	var q listQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	limit, last, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	f := guilds.Filter{}
	if q.Status != model.StatusPending {
		s, err := h.Authz.Lookup(ctx, PermRead)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		f.Authorized, f.AllAuthorized, f.AuthorizedIDs = true, s.All, s.IDs
	}
	if q.Status != model.StatusAuthorized {
		var err error
		if f.Pending, err = h.holdsAuthorize(ctx); err != nil {
			httpx.Fail(c, err)
			return
		}
	}
	gs, err := h.Guilds.List(ctx, f, last, limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	ids := make([]string, len(gs))
	for i, g := range gs {
		ids[i] = g.ID
	}
	infos, err := h.Info.Many(ctx, ids)
	if err != nil {
		h.Log.WarnContext(ctx, "discord guild infos unavailable", "err", err)
	}
	respondPage(c, gs, limit, func(g model.Guild) Guild { return guildView(g, infos[g.ID]) }, func(g Guild) string { return g.ID })
}

// load checks perm on the guild and loads it. Pending guilds are only visible to authorize
// holders; with authorized, the guild must be authorized. Guilds being revoked are only
// reachable by the authorize and revoke actions.
func (h *Handler) load(c *gin.Context, perm string, authorized bool) (model.Guild, bool) {
	ctx := c.Request.Context()
	id := c.Param("guild")
	if !snowflakeRe.MatchString(id) {
		httpx.Fail(c, guilds.ErrNotFound)
		return model.Guild{}, false
	}
	if err := h.Authz.Check(ctx, perm, store.GuildARN(id)); err != nil {
		httpx.Fail(c, err)
		return model.Guild{}, false
	}
	g, err := h.Guilds.Get(ctx, id)
	if err == nil && g.Status == model.StatusRevoking && perm != PermAuthorize {
		err = guilds.ErrNotFound // being revoked: only the revocation may be retried
	}
	if err == nil && !g.Authorized() && perm != PermAuthorize {
		var holds bool
		if holds, err = h.holdsAuthorize(ctx); err == nil && (authorized || !holds) {
			err = guilds.ErrNotFound
		}
	}
	if err != nil {
		httpx.Fail(c, err)
		return g, false
	}
	return g, true
}

func (h *Handler) getGuild(c *gin.Context) {
	if g, ok := h.load(c, PermRead, false); ok {
		respond(c, guildView(g, h.info(c.Request.Context(), g.ID)), nil)
	}
}

func (h *Handler) authorize(c *gin.Context) {
	g, ok := h.load(c, PermAuthorize, false)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	g, err := h.Guilds.Authorize(ctx, g.ID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.resyncLater(ctx, g.ID, "guild authorized")
	respond(c, guildView(g, h.info(ctx, g.ID)), nil)
}

func (h *Handler) resyncLater(ctx context.Context, id, name string) {
	h.coalesced(ctx, "resync:"+id, name, func(ctx context.Context) error { return h.resyncGuild(ctx, id) })
}

func (h *Handler) resyncGuild(ctx context.Context, id string) error {
	if err := h.Roles.ReconcileGuild(ctx, id); err != nil {
		return err
	}
	return h.Events.SyncAll(ctx)
}

type revokeBody struct {
	Leave bool `json:"leave"`
}

func (h *Handler) revoke(c *gin.Context) {
	g, ok := h.load(c, PermAuthorize, false)
	if !ok {
		return
	}
	var b revokeBody
	if c.Request.ContentLength != 0 && !httpx.BindJSON(c, &b) {
		return
	}
	httpx.NoContent(c, h.Guilds.Revoke(c.Request.Context(), g.ID, b.Leave))
}

type patchBody struct {
	EventSync *bool `json:"event_sync"`
}

func (h *Handler) updateGuild(c *gin.Context) {
	g, ok := h.load(c, PermUpdate, true)
	if !ok {
		return
	}
	var b patchBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	ctx := c.Request.Context()
	if b.EventSync != nil {
		var err error
		if g, err = h.Guilds.SetEventSync(ctx, g.ID, *b.EventSync); err != nil {
			httpx.Fail(c, err)
			return
		}
		if *b.EventSync {
			h.coalesced(ctx, "events", "event sync enabled", h.Events.SyncAll)
		}
	}
	respond(c, guildView(g, h.info(ctx, g.ID)), nil)
}

func (h *Handler) resync(c *gin.Context) {
	g, ok := h.load(c, PermUpdate, true)
	if !ok {
		return
	}
	h.resyncLater(c.Request.Context(), g.ID, "guild resync")
	c.Status(http.StatusAccepted)
}
