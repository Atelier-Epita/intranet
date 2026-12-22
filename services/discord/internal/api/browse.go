package api

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/rolesync"
)

// Channel is a guild channel.
type Channel struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	ParentID string `json:"parent_id"`
	Position int    `json:"position"`
}

// Role is a guild role.
type Role struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Color      int    `json:"color"`
	Position   int    `json:"position"`
	Managed    bool   `json:"managed"`
	Privileged bool   `json:"privileged"`
	Assignable bool   `json:"assignable"`
}

// Member is a guild member, read live and never stored.
type Member struct {
	UserID      string   `json:"user_id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"display_name"`
	AvatarURL   string   `json:"avatar_url"`
	RoleIDs     []string `json:"role_ids"`
	Bot         bool     `json:"bot"`
	Linked      bool     `json:"linked"`
}

// SyncedEvent is an intranet event pushed to a guild.
type SyncedEvent struct {
	IntranetEventID string    `json:"intranet_event_id"`
	DiscordEventID  string    `json:"discord_event_id"`
	StartsAt        time.Time `json:"starts_at"`
	EndsAt          time.Time `json:"ends_at"`
	SyncedAt        time.Time `json:"synced_at"`
}

// maxQuery bounds the member search query.
const maxQuery = 100

// readPage loads the authorized guild of a list and its page parameters.
func (h *Handler) readPage(c *gin.Context) (guildID string, limit int, last string, ok bool) {
	g, ok := h.load(c, PermRead, true)
	if !ok {
		return "", 0, "", false
	}
	limit, last, ok = httpx.PageParams(c)
	return g.ID, limit, last, ok
}

func (h *Handler) channels(c *gin.Context) {
	guildID, limit, last, ok := h.readPage(c)
	if !ok {
		return
	}
	cs, err := h.API.Channels(c.Request.Context(), guildID)
	if err != nil {
		fail(c, err)
		return
	}
	slices.SortStableFunc(cs, func(a, b discordapi.Channel) int {
		return cmp.Or(cmp.Compare(a.Position, b.Position), cmp.Compare(a.ID, b.ID))
	})
	cs = after(cs, func(ch discordapi.Channel) string { return ch.ID }, last)
	respondPage(c, cs, limit, func(ch discordapi.Channel) Channel { return Channel(ch) }, func(ch Channel) string { return ch.ID })
}

func (h *Handler) roles(c *gin.Context) {
	guildID, limit, last, ok := h.readPage(c)
	if !ok {
		return
	}
	rs, _, err := h.Roles.GuildRoles(c.Request.Context(), guildID)
	if err != nil {
		fail(c, err)
		return
	}
	rs = after(rs, func(r rolesync.Role) string { return r.ID }, last)
	respondPage(c, rs, limit, roleView, func(r Role) string { return r.ID })
}

func roleView(r rolesync.Role) Role {
	return Role{ID: r.ID, Name: r.Name, Color: r.Color, Position: r.Position, Managed: r.Managed,
		Privileged: r.Privileged, Assignable: r.Assignable}
}

// members lists members by user ID, or searches them by name prefix (one page, no cursor).
func (h *Handler) members(c *gin.Context) {
	guildID, limit, last, ok := h.readPage(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var ms []discordapi.Member
	var err error
	if query := strings.TrimSpace(c.Query("query")); query == "" {
		ms, err = h.API.Members(ctx, guildID, last, limit+1)
	} else if len(query) > maxQuery {
		err = problem.BadRequest("invalid_query", "query is too long")
	} else {
		ms, err = h.API.SearchMembers(ctx, guildID, query, limit)
		limit = len(ms) // a search answers a single page
	}
	if err != nil {
		fail(c, err)
		return
	}
	ids := make([]string, len(ms))
	for i, m := range ms {
		ids[i] = m.User.ID
	}
	linked, err := h.Links.Linked(ctx, ids)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	respondPage(c, ms, limit, func(m discordapi.Member) Member {
		return Member{UserID: m.User.ID, Username: m.User.Username, DisplayName: cmp.Or(m.Nick, m.User.DisplayName),
			AvatarURL: m.User.AvatarURL, RoleIDs: append([]string{}, m.RoleIDs...), Bot: m.User.Bot, Linked: linked[m.User.ID]}
	}, func(m Member) string { return m.UserID })
}

func (h *Handler) events(c *gin.Context) {
	guildID, limit, last, ok := h.readPage(c)
	if !ok {
		return
	}
	items, err := h.Events.Page(c.Request.Context(), guildID, last, limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	respondPage(c, items, limit, func(r model.Synced) SyncedEvent {
		return SyncedEvent{IntranetEventID: r.IntranetEventID, DiscordEventID: r.DiscordEventID,
			StartsAt: r.StartsAt, EndsAt: r.EndsAt, SyncedAt: r.SyncedAt}
	}, func(e SyncedEvent) string { return model.SyncedID(guildID, e.IntranetEventID) })
}
