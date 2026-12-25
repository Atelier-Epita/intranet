package api

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/ics"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
)

// Cache policies.
const (
	publicCache  = "public, max-age=60"
	privateCache = "private, no-store"
	icsType      = "text/calendar; charset=utf-8"
	// feedPast is how far back feeds include occurrences; feeds cover the next 12 months.
	feedPast = 31 * 24 * time.Hour
)

// PublicEvent is a public occurrence (the main page contract).
type PublicEvent struct {
	ID                    string    `json:"id"`
	Title                 string    `json:"title"`
	Description           string    `json:"description"`
	StartsAt              time.Time `json:"starts_at"`
	EndsAt                time.Time `json:"ends_at"`
	AllDay                bool      `json:"all_day"`
	SiteID                string    `json:"site_id"`
	Location              string    `json:"location"`
	ExternalGuestsAllowed bool      `json:"external_guests_allowed"`
	// Busy marks a private event shown as reserved (title "Réservé", no description).
	Busy bool `json:"busy"`
}

func (h *Handler) publicEvents(c *gin.Context) {
	p, ok := params(c)
	if !ok {
		return
	}
	from, to, ok := h.window(c, PublicMaxWindow)
	if !ok {
		return
	}
	page, err := h.Events.Occurrences(c.Request.Context(), from, to, event.Access{}, event.Filter{}, p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := pagination.Page[PublicEvent]{Items: make([]PublicEvent, len(page.Items)), NextCursor: page.NextCursor}
	for i, o := range page.Items {
		out.Items[i] = PublicEvent{ID: o.ID, Title: o.Title, Description: o.Description, StartsAt: o.StartsAt,
			EndsAt: o.EndsAt, AllDay: o.AllDay, SiteID: o.SiteID, Location: o.Location,
			ExternalGuestsAllowed: o.ExternalGuestsAllowed, Busy: o.Busy}
	}
	c.Header("Cache-Control", publicCache)
	c.JSON(http.StatusOK, out)
}

func (h *Handler) publicICS(c *gin.Context) {
	h.writeFeed(c, event.Access{}, event.Filter{}, h.Feed.Name, publicCache)
}

// tokenICS serves /v1/public/calendar/<token>.ics with the events the token owner may read.
//
// The feed is evaluated as its owner: the service signs a short-lived user principal
// (no admin mode, no step-up) so that authz applies the owner's read_private scope.
func (h *Handler) tokenICS(c *gin.Context) {
	c.Header("Cache-Control", privateCache)
	c.Header("Referrer-Policy", "no-referrer")
	tok, ok := strings.CutSuffix(c.Param("file"), ".ics")
	if !ok {
		httpx.Fail(c, problem.NotFound("calendar_token_not_found", "no calendar token"))
		return
	}
	ctx := c.Request.Context()
	uid, err := h.Tokens.Resolve(ctx, tok)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	ctx, err = h.actAs(ctx, uid)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Request = c.Request.WithContext(ctx)
	a, err := h.access(ctx)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.writeFeed(c, a, event.Filter{}, h.Feed.Name+" (personnel)", privateCache)
}

// actAs returns ctx acting for uid, the owner of a calendar feed. Its token is delegated: authz only
// answers the lookups that hide events, and no other service accepts it.
func (h *Handler) actAs(ctx context.Context, uid string) (context.Context, error) {
	anon := principal.FromContext(ctx)
	p := principal.Principal{ID: uid, Kind: principal.KindUser, IP: anon.IP, RequestID: anon.RequestID}
	tok, err := h.Signer.Sign(principal.Delegated(store.Service, uid, anon.RequestID))
	if err != nil {
		return ctx, problem.Internal(err)
	}
	return principal.WithToken(principal.WithContext(ctx, p), tok), nil
}

func (h *Handler) writeFeed(c *gin.Context, a event.Access, f event.Filter, name, cache string) {
	now := h.Clock.Now()
	events, err := h.Events.Window(c.Request.Context(), now.Add(-feedPast), now.AddDate(1, 0, 0), a, f)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	cal := ics.Calendar{Name: name, TZ: h.Feed.TZ, Now: now, Events: make([]ics.Event, 0, len(events))}
	for _, e := range events {
		switch a.Level(e) {
		case event.Hidden:
			continue
		case event.Busy:
			e = e.Redacted()
		}
		cal.Events = append(cal.Events, h.icsEvent(e))
	}
	var buf bytes.Buffer
	if err := ics.Write(&buf, cal); err != nil {
		httpx.Fail(c, problem.Internal(err))
		return
	}
	c.Header("Cache-Control", cache)
	c.Data(http.StatusOK, icsType, buf.Bytes())
}

func (h *Handler) icsEvent(e event.Event) ics.Event {
	out := ics.Event{
		UID: e.ID + "@" + h.Feed.Host, Summary: e.Title, Description: e.Description, Location: e.Location,
		Start: e.StartsAt, End: e.EndsAt, AllDay: e.AllDay, TZ: e.TZ(), Created: e.CreatedAt,
		Modified: e.UpdatedAt, Sequence: e.Version, Class: ics.ClassPublic,
	}
	switch {
	case e.Busy:
		out.Class = ics.ClassConfidential
	case e.Visibility != event.Public:
		out.Class = ics.ClassPrivate
	}
	if e.Recurring() {
		out.RRule, out.ExDates = e.Recurrence.RRule, e.Recurrence.ExDates
	}
	return out
}
