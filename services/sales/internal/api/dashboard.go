package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// registerDashboard mounts the manager dashboard: it covers the sites on which the caller holds
// the dashboard permission.
func (h *Handler) registerDashboard(g *gin.RouterGroup) {
	g.GET("/dashboard", func(c *gin.Context) {
		var q struct {
			Site string `form:"site" binding:"omitempty,max=36"`
		}
		if !httpx.BindQuery(c, &q) {
			return
		}
		sc, err := h.Authz.Lookup(c.Request.Context(), PermDashboardRead)
		if err == nil && sc.Empty() {
			err = problem.Forbidden("the dashboard is not available to you")
		}
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		ov, err := h.Dashboard.Overview(c.Request.Context(), sc, q.Site)
		httpx.Write(c, http.StatusOK, ov, err)
	})
}
