package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

// nextHorizon bounds the search for the next occurrence of a series.
const nextHorizon = 10 * 366 * 24 * time.Hour

// Slot is the time span of one occurrence.
type Slot struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

// PublicEventDetail is a public event (link previews, Discord sync).
type PublicEventDetail struct {
	ID                    string `json:"id"`
	Title                 string `json:"title"`
	Description           string `json:"description"`
	SiteID                string `json:"site_id"`
	Location              string `json:"location"`
	AllDay                bool   `json:"all_day"`
	ExternalGuestsAllowed bool   `json:"external_guests_allowed"`
	Recurring             bool   `json:"recurring"`
	// Next is the next occurrence ending after now; nil once the series is over.
	Next *Slot `json:"next"`
}

// publicEvent serves /v1/public/events/<id>. Private events, shown as busy or not,
// are indistinguishable from missing ones.
func (h *Handler) publicEvent(c *gin.Context) {
	e, err := h.Events.Load(c.Request.Context(), c.Param("id"))
	if err == nil && e.Visibility != event.Public {
		err = event.ErrNotFound
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	next, err := h.nextSlot(e)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Cache-Control", publicCache)
	c.JSON(http.StatusOK, PublicEventDetail{ID: e.ID, Title: e.Title, Description: e.Description, SiteID: e.SiteID,
		Location: e.Location, AllDay: e.AllDay, ExternalGuestsAllowed: e.ExternalGuestsAllowed,
		Recurring: e.Recurring(), Next: next})
}

// nextSlot returns the first occurrence of e whose end is after now, in the event time zone.
func (h *Handler) nextSlot(e event.Event) (*Slot, error) {
	now := h.Clock.Now()
	if e.LastEnd != nil && !e.LastEnd.After(now) {
		return nil, nil
	}
	occ, err := e.Series().Between(now, now.Add(nextHorizon), 1)
	if err != nil {
		return nil, problem.Internal(fmt.Errorf("expand %s: %w", e.ID, err))
	}
	if len(occ) == 0 {
		return nil, nil
	}
	loc := e.TZ()
	return &Slot{StartsAt: occ[0].Start.In(loc), EndsAt: occ[0].End.In(loc)}, nil
}
