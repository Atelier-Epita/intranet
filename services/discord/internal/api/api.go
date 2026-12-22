// Package api exposes the discord REST API (/v1/discord): guild administration, role mappings,
// live browsing of Discord data and the caller's account link.
package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/guilds"
	"github.com/Atelier-Epita/intranet/services/discord/internal/links"
	"github.com/Atelier-Epita/intranet/services/discord/internal/rolesync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
)

// Permissions (see pkg/catalog).
const (
	PermAuthorize = "discord.guild.authorize"
	PermRead      = "discord.guild.read"
	PermUpdate    = "discord.guild.update"
)

// backgroundTimeout bounds a reconcile triggered by a request.
const backgroundTimeout = 10 * time.Minute

// Handler serves the API.
type Handler struct {
	Enabled       bool
	ApplicationID string
	API           discordapi.API
	Guilds        *guilds.Service
	Info          *guilds.InfoCache
	Roles         *rolesync.Syncer
	Events        *eventsync.Syncer
	Links         *links.Service
	Authz         authzclient.Authorizer
	Log           *slog.Logger
	// Background runs fn after the response (a goroutine by default; tests run it inline).
	Background func(ctx context.Context, fn func(context.Context) error)

	jobs coalescer
}

// Register mounts the routes under /v1/discord.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/discord", principal.RequireAuth())
	g.GET("/config", h.config)
	e := g.Group("", h.requireEnabled)
	e.GET("/guilds", h.listGuilds)
	e.GET("/guilds/:guild", h.getGuild)
	e.POST("/guilds/:guild/authorize", h.authorize)
	e.POST("/guilds/:guild/revoke", h.revoke)
	e.PATCH("/guilds/:guild", h.updateGuild)
	e.POST("/guilds/:guild/resync", h.resync)
	e.GET("/guilds/:guild/channels", h.channels)
	e.GET("/guilds/:guild/roles", h.roles)
	e.GET("/guilds/:guild/members", h.members)
	e.GET("/guilds/:guild/role-mappings", h.mappings)
	e.PUT("/guilds/:guild/role-mappings/:role", h.putMapping)
	e.DELETE("/guilds/:guild/role-mappings/:role", h.deleteMapping)
	e.GET("/guilds/:guild/events", h.events)
	me := e.Group("/me/link", requireUser)
	me.GET("", h.getLink)
	me.POST("", h.startLink)
	me.POST("/callback", h.callback)
	me.DELETE("", h.unlink)
}

func (h *Handler) requireEnabled(c *gin.Context) {
	if !h.Enabled {
		httpx.Fail(c, discordapi.ErrDisabled)
	}
}

// requireUser only lets user sessions through (not API keys nor services).
func requireUser(c *gin.Context) {
	if principal.FromContext(c.Request.Context()).Kind != principal.KindUser {
		httpx.Fail(c, problem.Forbidden("a user session is required"))
	}
}

// holdsAuthorize reports whether the caller holds discord.guild.authorize on every guild,
// a missing step-up aside (it is required to act, not to see).
func (h *Handler) holdsAuthorize(ctx context.Context) (bool, error) {
	err := h.Authz.Check(ctx, PermAuthorize, store.GuildARN(arn.Wildcard))
	if err == nil || problem.From(err).Code == "step_up_required" {
		return true, nil
	}
	if authzclient.Denied(err) {
		return false, nil
	}
	return false, err
}

type configView struct {
	Enabled       bool   `json:"enabled"`
	ApplicationID string `json:"application_id"`
	InstallURL    string `json:"install_url"`
}

func (h *Handler) config(c *gin.Context) {
	out := configView{Enabled: h.Enabled, ApplicationID: h.ApplicationID}
	if h.Enabled {
		ok, err := h.holdsAuthorize(c.Request.Context())
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		if ok {
			out.InstallURL = discordapi.InstallURL(h.ApplicationID)
		}
	}
	respond(c, out, nil)
}

func (h *Handler) background(ctx context.Context, name string, fn func(context.Context) error) {
	if h.Background != nil {
		h.Background(ctx, fn)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), backgroundTimeout)
		defer cancel()
		if err := fn(ctx); err != nil {
			h.Log.WarnContext(ctx, "discord background job failed", "job", name, "err", err)
		}
	}()
}

// after returns the items following the one with the given ID (lists read live from Discord).
func after[T any](items []T, id func(T) string, last string) []T {
	i := slices.IndexFunc(items, func(t T) bool { return id(t) == last })
	return items[i+1:]
}

func respond(c *gin.Context, v any, err error) {
	if err == nil {
		c.Header("Cache-Control", "no-store")
	}
	httpx.Write(c, http.StatusOK, v, err)
}

// respondPage answers the views of a page of up to limit+1 items.
func respondPage[T, V any](c *gin.Context, items []T, limit int, view func(T) V, id func(V) string) {
	out := make([]V, len(items))
	for i, item := range items {
		out[i] = view(item)
	}
	c.Header("Cache-Control", "no-store")
	httpx.WritePage(c, out, nil, limit, id)
}

// fail maps the Discord not found error to a guild-level 404.
func fail(c *gin.Context, err error) {
	if errors.Is(err, discordapi.ErrNotFound) {
		err = guilds.ErrNotFound
	}
	httpx.Fail(c, err)
}
