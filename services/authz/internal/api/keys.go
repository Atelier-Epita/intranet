package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// keyOwner resolves the owner of the key routes and authorizes the request.
type keyOwner func(c *gin.Context) (principal.OwnerKind, string, bool)

func (h *Handler) registerKeys(g *gin.RouterGroup) {
	me := func(c *gin.Context) (principal.OwnerKind, string, bool) {
		p, ok := userOnly(c)
		return principal.OwnerUser, p.ID, ok
	}
	project := func(c *gin.Context) (principal.OwnerKind, string, bool) {
		id := c.Param("id")
		if !roles.ValidID(id) {
			httpx.Fail(c, problem.NotFound("project_not_found", "project not found"))
			return "", "", false
		}
		return principal.OwnerProject, id, h.allow(c, "projects.apikey.manage", projectARN(c))
	}
	for path, owner := range map[string]keyOwner{"/me/api-keys": me, "/projects/:id/api-keys": project} {
		k := g.Group(path)
		k.GET("", h.listOwnKeys(owner))
		k.POST("", h.createKey(owner))
		k.DELETE("/:key", h.revokeOwnKey(owner))
		k.POST("/:key/rotate", h.rotateKey(owner))
	}
	g.GET("/api-keys", h.listKeys)
	g.DELETE("/api-keys/:key", h.revokeKey)
}

// registerDeviceKeys mounts the internal device key routes (devices service principal only).
func (h *Handler) registerDeviceKeys(r gin.IRouter) {
	device := func(c *gin.Context) (principal.OwnerKind, string, bool) {
		if !apikeys.DeviceIssuerOnly(c.Request.Context()) {
			httpx.Fail(c, problem.Forbidden("only the devices service manages device keys"))
			return "", "", false
		}
		id := c.Param("id")
		if !roles.ValidID(id) {
			httpx.Fail(c, problem.NotFound("device_not_found", "device not found"))
			return "", "", false
		}
		return principal.OwnerDevice, id, true
	}
	k := r.Group("/internal/v1/devices/:id/api-keys", principal.RequireAuth())
	k.GET("", h.listOwnKeys(device))
	k.POST("", h.createKey(device))
	k.DELETE("", h.revokeOwner(device))
	k.DELETE("/:key", h.revokeOwnKey(device))
	k.POST("/:key/rotate", h.rotateKey(device))
}

// revokeOwner revokes every active key of the owner.
func (h *Handler) revokeOwner(owner keyOwner) gin.HandlerFunc {
	return func(c *gin.Context) {
		kind, id, ok := owner(c)
		if !ok {
			return
		}
		if err := h.Keys.RevokeOwner(c.Request.Context(), kind, id); err != nil {
			httpx.Fail(c, problem.Unavailable("key store unavailable").Wrap(err))
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// createdKey is returned once, with the raw secret.
type createdKey struct {
	model.APIKey
	Key string `json:"key"`
}

func (h *Handler) listOwnKeys(owner keyOwner) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := pageParams(c)
		if !ok {
			return
		}
		kind, id, ok := owner(c)
		if !ok {
			return
		}
		ks, err := h.Keys.List(c.Request.Context(), store.KeyFilter{OwnerKind: kind, OwnerID: id}, after(p), p.Limit+1)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		respondPage(c, ks, p.Limit, func(k model.APIKey) string { return k.ID })
	}
}

func (h *Handler) createKey(owner keyOwner) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in apikeys.Input
		kind, id, ok := owner(c)
		if !ok || !httpx.BindJSON(c, &in) {
			return
		}
		k, raw, err := h.Keys.Create(c.Request.Context(), kind, id, in)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.JSON(http.StatusCreated, createdKey{APIKey: k, Key: raw})
	}
}

// ownKey returns the key of the path when it belongs to the owner.
func (h *Handler) ownKey(c *gin.Context, owner keyOwner) (model.APIKey, bool) {
	kind, id, ok := owner(c)
	if !ok {
		return model.APIKey{}, false
	}
	k, err := h.Keys.Get(c.Request.Context(), c.Param("key"))
	if err == nil && (k.OwnerKind != kind || k.OwnerID != id) {
		err = problem.NotFound("api_key_not_found", "API key not found")
	}
	if err != nil {
		httpx.Fail(c, err)
		return k, false
	}
	return k, true
}

func (h *Handler) revokeOwnKey(owner keyOwner) gin.HandlerFunc {
	return func(c *gin.Context) {
		k, ok := h.ownKey(c, owner)
		if !ok {
			return
		}
		if _, err := h.Keys.Revoke(c.Request.Context(), k.ID); err != nil {
			httpx.Fail(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (h *Handler) rotateKey(owner keyOwner) gin.HandlerFunc {
	return func(c *gin.Context) {
		k, ok := h.ownKey(c, owner)
		if !ok {
			return
		}
		k, raw, err := h.Keys.Rotate(c.Request.Context(), k.ID)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.JSON(http.StatusOK, createdKey{APIKey: k, Key: raw})
	}
}

// listKeys lists every key (elevated).
func (h *Handler) listKeys(c *gin.Context) {
	p, ok := pageParams(c)
	if !ok || !h.allow(c, "authz.apikey.read", keysARN) {
		return
	}
	f := store.KeyFilter{OwnerKind: principal.OwnerKind(c.Query("owner_kind")), OwnerID: c.Query("owner_id")}
	ks, err := h.Keys.List(c.Request.Context(), f, after(p), p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	respondPage(c, ks, p.Limit, func(k model.APIKey) string { return k.ID })
}

// revokeKey revokes any key (elevated).
func (h *Handler) revokeKey(c *gin.Context) {
	id := c.Param("key")
	if !h.allow(c, "authz.apikey.revoke", model.APIKeyARN(id)) {
		return
	}
	if _, err := h.Keys.Revoke(c.Request.Context(), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
