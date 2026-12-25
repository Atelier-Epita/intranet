package api

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// invitation is an event the caller is invited to by name, without the text of its author nor the other
// people: the event itself gives them to who may read it.
type invitation struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
	AllDay     bool      `json:"all_day"`
	Timezone   string    `json:"timezone"`
	Recurring  bool      `json:"recurring"`
	SiteID     string    `json:"site_id"`
	Location   string    `json:"location"`
	Visibility string    `json:"visibility"`
}

// myInvitations lists the events naming the caller among their invited users.
func (h *Handler) myInvitations(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	es, err := h.Events.Invitations(ctx, principal.FromContext(ctx).SessionUserID(), after, limit+1)
	out := make([]invitation, len(es))
	for i, e := range es {
		e = e.View()
		out[i] = invitation{ID: e.ID, Title: e.Title, StartsAt: e.StartsAt, EndsAt: e.EndsAt, AllDay: e.AllDay, Timezone: e.Timezone,
			Recurring: e.Recurring(), SiteID: e.SiteID, Location: e.Location, Visibility: e.Visibility}
	}
	httpx.WritePage(c, out, err, limit, func(i invitation) string { return i.ID })
}
