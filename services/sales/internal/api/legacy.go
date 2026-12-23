package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// requireService refuses the callers that are not a service of the intranet.
func requireService(c *gin.Context) {
	if p := principal.FromContext(c.Request.Context()); p.Kind != principal.KindService || p.ID == "" {
		httpx.Fail(c, problem.Forbidden("internal API reserved to services"))
	}
}

// legacyProduction exports the production documents stored before projects owned them.
func (h *Handler) legacyProduction(c *gin.Context) {
	var q struct {
		Collection string `form:"collection" binding:"required,oneof=items tasks events designs"`
		After      string `form:"after" binding:"max=64"`
		Limit      int    `form:"limit" binding:"min=0,max=1000"`
	}
	if !httpx.BindQuery(c, &q) {
		return
	}
	if q.Limit == 0 {
		q.Limit = store.LegacyLimit
	}
	docs, next, err := h.Orders.Store.LegacyPage(c.Request.Context(), q.Collection, q.After, q.Limit)
	httpx.Write(c, http.StatusOK, gin.H{"items": docs, "next": next}, err)
}
