package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/ids"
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
	return RoleMapping{IntranetRoleID: m.IntranetRoleID, DiscordRoleIDs: append([]string{}, m.DiscordRoleIDs...), UpdatedAt: m.UpdatedAt}
}

func (h *Handler) mappings(c *gin.Context) {
	guildID, limit, last, ok := h.readPage(c)
	if !ok {
		return
	}
	items, err := h.Roles.Mappings(c.Request.Context(), guildID, last, limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	respondPage(c, items, limit, mappingView, func(m RoleMapping) string { return model.MappingID(guildID, m.IntranetRoleID) })
}

// loadMapping loads the guild to update and validates the intranet role ID (a ULID).
func (h *Handler) loadMapping(c *gin.Context) (guildID, roleID string, ok bool) {
	g, ok := h.load(c, PermUpdate, true)
	if !ok {
		return "", "", false
	}
	roleID = c.Param("role")
	if !ids.Valid(roleID) {
		httpx.Fail(c, problem.NotFound("role_not_found", "unknown intranet role"))
		return "", "", false
	}
	return g.ID, roleID, true
}

type mappingBody struct {
	DiscordRoleIDs []string `json:"discord_role_ids" binding:"required,max=25,dive,numeric,max=20"`
}

func (h *Handler) putMapping(c *gin.Context) {
	guildID, roleID, ok := h.loadMapping(c)
	if !ok {
		return
	}
	var b mappingBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	ctx := c.Request.Context()
	m, err := h.Roles.PutMapping(ctx, guildID, roleID, b.DiscordRoleIDs)
	if err != nil {
		fail(c, err)
		return
	}
	h.reconcileGuild(ctx, guildID, "role mapping changed")
	respond(c, mappingView(m), nil)
}

func (h *Handler) deleteMapping(c *gin.Context) {
	guildID, roleID, ok := h.loadMapping(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if err := h.Roles.DeleteMapping(ctx, guildID, roleID); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.reconcileGuild(ctx, guildID, "role mapping deleted")
	c.Status(http.StatusNoContent)
}

// reconcileGuild reconciles the member roles of a guild in the background, coalesced per guild.
func (h *Handler) reconcileGuild(ctx context.Context, guildID, name string) {
	h.coalesced(ctx, "roles:"+guildID, name, func(ctx context.Context) error { return h.Roles.ReconcileGuild(ctx, guildID) })
}
