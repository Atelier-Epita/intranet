package api

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/history"
)

// registerOwn mounts what the caller did, which needs no permission; g only lets signed-in users in.
func (h *Handler) registerOwn(g *gin.RouterGroup) {
	g.GET("/activity", h.myActivity)
	g.GET("/issues", h.myIssues)
}

func (h *Handler) myActivity(c *gin.Context) {
	limit, before, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	as, err := h.History.OfUser(ctx, principal.FromContext(ctx).SessionUserID(), before, limit+1)
	httpx.WritePage(c, as, err, limit, func(a history.Action) string { return a.ID })
}

// ownIssue is an issue as its reporter wrote it, without who handles it nor their answer.
type ownIssue struct {
	ID          string     `json:"id"`
	ItemID      string     `json:"item_id"`
	SiteID      string     `json:"site_id"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Photos      []string   `json:"photos"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}

func (h *Handler) myIssues(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	is, err := h.Issues.OfUser(ctx, principal.FromContext(ctx).SessionUserID(), after, limit+1)
	out := make([]ownIssue, len(is))
	for i, v := range is {
		out[i] = ownIssue{ID: v.ID, ItemID: v.ItemID, SiteID: v.SiteID, Title: v.Title, Description: v.Description,
			Photos: append([]string{}, v.Photos...), Status: v.Status, CreatedAt: v.CreatedAt, ResolvedAt: v.ResolvedAt}
	}
	httpx.WritePage(c, out, err, limit, func(v ownIssue) string { return v.ID })
}
