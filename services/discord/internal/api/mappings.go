package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
)

// RoleMapping maps an intranet role to Discord roles.
type RoleMapping struct {
	IntranetRoleID string    `json:"intranet_role_id"`
	DiscordRoleIDs []string  `json:"discord_role_ids"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func mappingView(m model.Mapping) RoleMapping {
	ids := m.DiscordRoleIDs
	if ids == nil {
		ids = []string{}
	}
	return RoleMapping{IntranetRoleID: m.IntranetRoleID, DiscordRoleIDs: ids, UpdatedAt: m.UpdatedAt}
}

func (h *Handler) mappings(c *gin.Context) {
	g, ok := h.load(c, PermRead, true)
	if !ok {
		return
	}
	p, ok := params(c)
	if !ok {
		return
	}
	page, err := h.Roles.Mappings(c.Request.Context(), g.ID, p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := pagination.Page[RoleMapping]{Items: make([]RoleMapping, len(page.Items)), NextCursor: page.NextCursor}
	for i, m := range page.Items {
		out.Items[i] = mappingView(m)
	}
	respond(c, out, nil)
}

// roleID validates the intranet role ID (a ULID).
func roleID(c *gin.Context) (string, bool) {
	id := c.Param("role")
	if !ids.Valid(id) {
		httpx.Fail(c, problem.NotFound("role_not_found", "unknown intranet role"))
		return "", false
	}
	return id, true
}

type mappingBody struct {
	DiscordRoleIDs []string `json:"discord_role_ids" binding:"required,max=25,dive,numeric,max=20"`
}

func (h *Handler) putMapping(c *gin.Context) {
	g, ok := h.load(c, PermUpdate, true)
	if !ok {
		return
	}
	rid, ok := roleID(c)
	if !ok {
		return
	}
	var b mappingBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	ctx := c.Request.Context()
	m, err := h.Roles.PutMapping(ctx, g.ID, rid, b.DiscordRoleIDs)
	if err != nil {
		fail(c, err)
		return
	}
	h.reconcileGuild(ctx, g.ID, "role mapping changed")
	respond(c, mappingView(m), nil)
}

func (h *Handler) deleteMapping(c *gin.Context) {
	g, ok := h.load(c, PermUpdate, true)
	if !ok {
		return
	}
	rid, ok := roleID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if err := h.Roles.DeleteMapping(ctx, g.ID, rid); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.reconcileGuild(ctx, g.ID, "role mapping deleted")
	c.Status(http.StatusNoContent)
}

// reconcileGuild reconciles the member roles of a guild in the background, coalesced per guild.
func (h *Handler) reconcileGuild(ctx context.Context, guildID, name string) {
	h.coalesced(ctx, "roles:"+guildID, name, func(ctx context.Context) error { return h.Roles.ReconcileGuild(ctx, guildID) })
}
