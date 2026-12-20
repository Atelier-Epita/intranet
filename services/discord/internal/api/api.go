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
	"github.com/Atelier-Epita/intranet/pkg/pagination"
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

// Authorizer asks authz for decisions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
	Lookup(ctx context.Context, permission string) (authzclient.Scope, error)
}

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
	Authz         Authorizer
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
		c.Abort()
		return
	}
	c.Next()
}

// requireUser only lets user sessions through (not API keys nor services).
func requireUser(c *gin.Context) {
	if principal.FromContext(c.Request.Context()).Kind != principal.KindUser {
		httpx.Fail(c, problem.Forbidden("a user session is required"))
		c.Abort()
		return
	}
	c.Next()
}

// holdsAuthorize reports whether the caller holds discord.guild.authorize on every guild,
// a missing step-up aside (it is required to act, not to see).
func (h *Handler) holdsAuthorize(ctx context.Context) (bool, error) {
	err := h.Authz.Check(ctx, PermAuthorize, store.GuildARN(arn.Wildcard))
	switch p := problem.From(err); {
	case err == nil, p.Code == "step_up_required":
		return true, nil
	case p.Status == http.StatusForbidden || p.Status == http.StatusUnauthorized:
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
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, out)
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

type pageQuery struct {
	Limit  string `form:"limit"`
	Cursor string `form:"cursor"`
}

func params(c *gin.Context) (pagination.Params, bool) {
	var q pageQuery
	_ = c.ShouldBindQuery(&q)
	p, err := pagination.Parse(q.Limit, q.Cursor)
	if err != nil {
		httpx.Fail(c, err)
		return p, false
	}
	return p, true
}

// pageOf paginates an in-memory list by item ID (lists read live from Discord).
func pageOf[T any](items []T, id func(T) string, p pagination.Params) pagination.Page[T] {
	start := 0
	if p.After != nil {
		if i := slices.IndexFunc(items, func(t T) bool { return id(t) == p.After.ID }); i >= 0 {
			start = i + 1
		}
	}
	items = items[start:]
	return pagination.NewPage(items[:min(len(items), p.Limit+1)], p.Limit, func(t T) pagination.Cursor { return pagination.Cursor{ID: id(t)} })
}

func respond(c *gin.Context, v any, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, v)
}

// fail maps the Discord not found error to a guild-level 404.
func fail(c *gin.Context, err error) {
	if errors.Is(err, discordapi.ErrNotFound) {
		err = guilds.ErrNotFound
	}
	httpx.Fail(c, err)
}
