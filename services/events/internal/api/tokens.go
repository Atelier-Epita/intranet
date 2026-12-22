package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func (h *Handler) getToken(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	t, err := h.Tokens.Get(c.Request.Context(), uid)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

// issueToken creates (or rotates) the caller's feed token; the token is only shown here.
func (h *Handler) issueToken(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	t, err := h.Tokens.Issue(c.Request.Context(), uid)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Cache-Control", privateCache)
	c.JSON(http.StatusCreated, t)
}

func (h *Handler) revokeToken(c *gin.Context) {
	uid, ok := sessionUser(c)
	if !ok {
		return
	}
	if err := h.Tokens.Revoke(c.Request.Context(), uid); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// calendarARN is the target of events.calendar.manage checks.
var calendarARN = arn.New("events", arn.Wildcard, "calendar", arn.Wildcard)

// resync reconciles the Google calendar with every event (events.calendar.manage).
func (h *Handler) resync(c *gin.Context) {
	ctx := c.Request.Context()
	if err := h.Authz.Check(ctx, PermCalendar, calendarARN); err != nil {
		httpx.Fail(c, err)
		return
	}
	n, err := h.Sync.SyncAll(ctx)
	if err != nil {
		httpx.Fail(c, problem.BadGateway("google calendar synchronisation failed").Wrap(err))
		return
	}
	c.JSON(http.StatusOK, gin.H{"checked": n})
}
