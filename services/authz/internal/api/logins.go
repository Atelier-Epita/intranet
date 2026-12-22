package api

import (
	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// logins lists the login history of every user, or of user_id (sensitive).
func (h *Handler) logins(c *gin.Context) {
	if h.allow(c, "authz.login.read", loginsARN) {
		h.listLogins(c, c.Query("user_id"))
	}
}

// myLogins lists the login history of the caller.
func (h *Handler) myLogins(c *gin.Context) {
	if p, ok := userOnly(c); ok {
		h.listLogins(c, p.ID)
	}
}

// listLogins writes a page of logins, newest first (the cursor is the oldest returned ID).
func (h *Handler) listLogins(c *gin.Context, userID string) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ls, err := h.Store.ListLogins(c.Request.Context(), userID, after, limit+1)
	httpx.WritePage(c, ls, unavailable(err), limit, func(l model.Login) string { return l.ID })
}
