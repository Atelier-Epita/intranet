package api

import (
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/rolesync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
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

func (h *Handler) channels(c *gin.Context) {
	g, ok := h.load(c, PermRead, true)
	if !ok {
		return
	}
	p, ok := params(c)
	if !ok {
		return
	}
	cs, err := h.API.Channels(c.Request.Context(), g.ID)
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]Channel, len(cs))
	for i, ch := range cs {
		out[i] = Channel{ID: ch.ID, Name: ch.Name, Type: ch.Type, ParentID: ch.ParentID, Position: ch.Position}
	}
	slices.SortStableFunc(out, func(a, b Channel) int {
		if a.Position != b.Position {
			return a.Position - b.Position
		}
		return strings.Compare(a.ID, b.ID)
	})
	respond(c, pageOf(out, func(ch Channel) string { return ch.ID }, p), nil)
}

func (h *Handler) roles(c *gin.Context) {
	g, ok := h.load(c, PermRead, true)
	if !ok {
		return
	}
	p, ok := params(c)
	if !ok {
		return
	}
	rs, _, err := h.Roles.GuildRoles(c.Request.Context(), g.ID)
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]Role, len(rs))
	for i, r := range rs {
		out[i] = roleView(r)
	}
	respond(c, pageOf(out, func(r Role) string { return r.ID }, p), nil)
}

func roleView(r rolesync.Role) Role {
	return Role{ID: r.ID, Name: r.Name, Color: r.Color, Position: r.Position, Managed: r.Managed,
		Privileged: r.Privileged, Assignable: r.Assignable}
}

type membersQuery struct {
	Query string `form:"query"`
}

// members lists members by user ID, or searches them by name prefix (one page, no cursor).
func (h *Handler) members(c *gin.Context) {
	g, ok := h.load(c, PermRead, true)
	if !ok {
		return
	}
	p, ok := params(c)
	if !ok {
		return
	}
	var q membersQuery
	_ = c.ShouldBindQuery(&q)
	ctx := c.Request.Context()
	var ms []discordapi.Member
	var err error
	if query := strings.TrimSpace(q.Query); query != "" {
		if len(query) > maxQuery {
			httpx.Fail(c, problem.BadRequest("invalid_query", "query is too long"))
			return
		}
		ms, err = h.API.SearchMembers(ctx, g.ID, query, p.Limit)
		p.Limit = len(ms) + 1 // a search answers a single page
	} else {
		after := ""
		if p.After != nil {
			after = p.After.ID
		}
		ms, err = h.API.Members(ctx, g.ID, after, p.Limit+1)
	}
	if err != nil {
		fail(c, err)
		return
	}
	ids := make([]string, len(ms))
	for i, m := range ms {
		ids[i] = m.User.ID
	}
	linked, err := store.Find[model.Link](ctx, h.Guilds.Store.Links,
		bson.D{{Key: "discord_user_id", Value: bson.D{{Key: "$in", Value: ids}}}})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	isLinked := map[string]bool{}
	for _, l := range linked {
		isLinked[l.DiscordUserID] = true
	}
	out := make([]Member, len(ms))
	for i, m := range ms {
		name := m.User.DisplayName
		if m.Nick != "" {
			name = m.Nick
		}
		out[i] = Member{UserID: m.User.ID, Username: m.User.Username, DisplayName: name, AvatarURL: m.User.AvatarURL,
			RoleIDs: m.RoleIDs, Bot: m.User.Bot, Linked: isLinked[m.User.ID]}
		if out[i].RoleIDs == nil {
			out[i].RoleIDs = []string{}
		}
	}
	respond(c, pagination.NewPage(out, p.Limit, func(m Member) pagination.Cursor { return pagination.Cursor{ID: m.UserID} }), nil)
}

func (h *Handler) events(c *gin.Context) {
	g, ok := h.load(c, PermRead, true)
	if !ok {
		return
	}
	p, ok := params(c)
	if !ok {
		return
	}
	page, err := h.Events.Page(c.Request.Context(), g.ID, p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := pagination.Page[SyncedEvent]{Items: make([]SyncedEvent, len(page.Items)), NextCursor: page.NextCursor}
	for i, r := range page.Items {
		out.Items[i] = SyncedEvent{IntranetEventID: r.IntranetEventID, DiscordEventID: r.DiscordEventID,
			StartsAt: r.StartsAt, EndsAt: r.EndsAt, SyncedAt: r.SyncedAt}
	}
	respond(c, out, nil)
}
