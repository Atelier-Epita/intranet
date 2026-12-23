package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/projects/internal/preset"
)

// bind parses the JSON body before calling fn.
func bind[B any](fn func(c *gin.Context, in B)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in B
		if httpx.BindJSON(c, &in) {
			fn(c, in)
		}
	}
}

// managePresets checks the permission on the presets, which belong to no site.
func (h *Handler) managePresets(c *gin.Context) {
	if err := h.Authz.Check(c.Request.Context(), PermPresetManage, preset.ARN(arn.Wildcard)); err != nil {
		httpx.Fail(c, err)
	}
}

// registerPresets mounts the presets: everybody may choose one, few may change them.
func (h *Handler) registerPresets(g *gin.RouterGroup) {
	g.GET("", h.listPresets)
	m := g.Group("", h.managePresets)
	m.POST("", bind(func(c *gin.Context, in preset.Input) {
		p, err := h.Presets.Create(c.Request.Context(), in)
		httpx.Write(c, http.StatusCreated, p, err)
	}))
	m.GET("/:id", func(c *gin.Context) {
		p, err := h.Presets.Load(c.Request.Context(), c.Param("id"))
		httpx.Write(c, http.StatusOK, p, err)
	})
	m.PUT("/:id", bind(func(c *gin.Context, in struct {
		Version int64 `json:"version" binding:"min=0"`
		preset.Input
	}) {
		p, err := h.Presets.Load(c.Request.Context(), c.Param("id"))
		if err == nil {
			p, err = h.Presets.Replace(c.Request.Context(), p, in.Version, in.Input)
		}
		httpx.Write(c, http.StatusOK, p, err)
	}))
	m.DELETE("/:id", func(c *gin.Context) {
		p, err := h.Presets.Load(c.Request.Context(), c.Param("id"))
		if err == nil {
			err = h.Presets.Delete(c.Request.Context(), p)
		}
		httpx.NoContent(c, err)
	})
}

func (h *Handler) listPresets(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	var q struct {
		Purpose string `form:"purpose" binding:"omitempty,oneof=general sales"`
	}
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	items, err := h.Presets.List(c.Request.Context(), q.Purpose, after, limit+1)
	httpx.WritePage(c, items, err, limit, func(p preset.Preset) string { return p.ID })
}
