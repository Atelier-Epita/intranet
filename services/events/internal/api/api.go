// Package api exposes the events REST API (public feeds and authenticated management).
package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/token"
)

// Permissions (see pkg/catalog).
const (
	PermRead        = "events.event.read"
	PermCreate      = "events.event.create"
	PermUpdate      = "events.event.update"
	PermDelete      = "events.event.delete"
	PermReadPrivate = "events.event.read_private"
	PermManageAll   = "events.event.manage_all"
	PermCalendar    = "events.calendar.manage"
)

// Window limits.
const (
	PublicMaxWindow = 62 * 24 * time.Hour
	MaxWindow       = 366 * 24 * time.Hour
	DefaultWindow   = 5 * 24 * time.Hour
)

// Authorizer asks authz for decisions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
	Lookup(ctx context.Context, permission string) (authzclient.Scope, error)
	Roles(ctx context.Context) (authzclient.Roles, error)
}

// Signer issues principal tokens (used to evaluate tokenised feeds as their owner).
type Signer interface {
	Sign(p principal.Principal) (string, error)
}

// Resyncer reconciles the Google calendar.
type Resyncer interface {
	SyncAll(ctx context.Context) (int, error)
}

// Feed configures the ICS feeds.
type Feed struct {
	Name string
	// Host is the UID domain of ICS events.
	Host string
	TZ   *time.Location
}

// Handler serves the API.
type Handler struct {
	Events *event.Service
	Tokens *token.Service
	Sync   Resyncer
	Authz  Authorizer
	Signer Signer
	Feed   Feed
	Now    func() time.Time
}

func (h *Handler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// Register mounts the public routes under /v1/public and the authenticated ones under /v1/events.
func (h *Handler) Register(r gin.IRouter) {
	pub := r.Group("/v1/public")
	pub.GET("/events", h.publicEvents)
	pub.GET("/events/:id", h.publicEvent)
	pub.GET("/calendar.ics", h.publicICS)
	pub.GET("/calendar/:file", h.tokenICS)

	g := r.Group("/v1/events", principal.RequireAuth())
	g.GET("", h.list)
	g.POST("", h.create)
	g.GET("/occurrences", h.occurrences)
	g.GET("/me/calendar-token", h.getToken)
	g.POST("/me/calendar-token", h.issueToken)
	g.DELETE("/me/calendar-token", h.revokeToken)
	g.POST("/calendar/resync", h.resync)
	g.GET("/:id", h.get)
	g.PATCH("/:id", h.update)
	g.DELETE("/:id", h.remove)
}

type pageQuery struct {
	Limit  string `form:"limit"`
	Cursor string `form:"cursor"`
}

func params(c *gin.Context) (pagination.Params, bool) {
	var q pageQuery
	_ = c.ShouldBindQuery(&q)
	p, err := pagination.Parse(q.Limit, q.Cursor)
	if err != nil {
		httpx.Fail(c, err)
		return p, false
	}
	return p, true
}

// window parses from/to (RFC 3339); from defaults to now, to to from + DefaultWindow.
func (h *Handler) window(c *gin.Context, maxSpan time.Duration) (time.Time, time.Time, bool) {
	parse := func(name string, def time.Time) (time.Time, bool) {
		v := c.Query(name)
		if v == "" {
			return def, true
		}
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			httpx.Fail(c, problem.BadRequest("invalid_window", name+" must be an RFC 3339 date-time"))
			return t, false
		}
		return t, true
	}
	from, ok := parse("from", h.now())
	if !ok {
		return from, from, false
	}
	to, ok := parse("to", from.Add(DefaultWindow))
	if !ok {
		return from, to, false
	}
	if !to.After(from) || to.Sub(from) > maxSpan {
		httpx.Fail(c, problem.BadRequest("invalid_window",
			"to must be after from, within "+maxSpan.String()))
		return from, to, false
	}
	return from, to, true
}

// access describes the caller for visibility decisions: its roles (fetched once per request),
// its read_private scope, and the events it manages (update, plus manage_all in admin mode).
func (h *Handler) access(ctx context.Context) (event.Access, error) {
	p := principal.FromContext(ctx)
	a := event.Access{UserID: p.SessionUserID()}
	if !p.Authenticated() {
		return a, nil
	}
	roles, err := h.Authz.Roles(ctx)
	if err != nil {
		return a, err
	}
	a.RoleIDs, a.ProjectRoleIDs = roles.Global, roles.Project
	if a.ReadPrivate, err = h.scope(ctx, PermReadPrivate); err != nil {
		return a, err
	}
	manage := []string{PermUpdate}
	if p.AdminMode {
		manage = append(manage, PermManageAll)
	}
	a.Manage, err = h.scope(ctx, manage...)
	return a, err
}

// scope returns the union of the caller's scopes for perms.
func (h *Handler) scope(ctx context.Context, perms ...string) (event.Scope, error) {
	var out event.Scope
	for _, perm := range perms {
		s, err := h.Authz.Lookup(ctx, perm)
		if err != nil {
			return out, err
		}
		out.All = out.All || s.All
		out.Sites, out.Projects, out.IDs = append(out.Sites, s.Sites...), append(out.Projects, s.Projects...), append(out.IDs, s.IDs...)
	}
	return out, nil
}

// authorize checks perm on target; the creator passes when allowCreator, and manage_all
// (elevated) is the fallback. The most helpful denial is reported.
func (h *Handler) authorize(c *gin.Context, perm string, e event.Event, allowCreator bool) bool {
	ctx := c.Request.Context()
	if uid := principal.FromContext(ctx).SessionUserID(); allowCreator && uid != "" && uid == e.CreatedBy {
		return true
	}
	err := h.Authz.Check(ctx, perm, e.ARN(), e.Parents()...)
	if err == nil {
		return true
	}
	merr := h.Authz.Check(ctx, PermManageAll, e.ARN(), e.Parents()...)
	if merr == nil {
		return true
	}
	if p := problem.From(merr); p.Code == "admin_mode_required" && problem.From(err).Status == http.StatusForbidden {
		err = merr
	}
	httpx.Fail(c, err)
	return false
}

// sessionUser returns the signed-in user or fails: a calendar token acts as the user, so an API key
// (limited to its scopes) must not get one.
func sessionUser(c *gin.Context) (string, bool) {
	uid := principal.FromContext(c.Request.Context()).SessionUserID()
	if uid == "" {
		httpx.Fail(c, problem.Forbidden("a user session is required"))
		return "", false
	}
	return uid, true
}

// userID returns the human user of the request or fails.
func userID(c *gin.Context) (string, bool) {
	uid := principal.FromContext(c.Request.Context()).UserID()
	if uid == "" {
		httpx.Fail(c, problem.Forbidden("a user account is required"))
		return "", false
	}
	return uid, true
}
