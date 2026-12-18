// Package api exposes the borrowing REST API: sheets, external persons and identity documents.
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
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
)

// Permissions (see pkg/catalog).
const (
	PermRead         = "borrowing.sheet.read"
	PermCreate       = "borrowing.sheet.create"
	PermUpdate       = "borrowing.sheet.update"
	PermApprove      = "borrowing.sheet.approve"
	PermReadAll      = "borrowing.sheet.read_all"
	PermIdentityRead = "borrowing.identity.read"
	PermPersonManage = "borrowing.person.manage"
)

// Step-up policy for identity data (phase 1 contracts).
const (
	StepUpACR    = "passkey"
	StepUpMaxAge = 15 * time.Minute
)

// SheetCollection is the ARN covering every sheet.
var SheetCollection = sheet.ARN(arn.Wildcard, arn.Wildcard)

// Authorizer asks authz for decisions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
	Lookup(ctx context.Context, permission string) (authzclient.Scope, error)
}

// Extractor reads identity fields from an ID document photo (vision).
type Extractor interface {
	ExtractIdentity(ctx context.Context, img clients.Image, kind string) (clients.Identity, error)
}

// Handler serves the API.
type Handler struct {
	Sheets  *sheet.Service
	Persons *person.Service
	Vision  Extractor
	Authz   Authorizer
	// MaxPhotoBytes bounds uploaded photos.
	MaxPhotoBytes int64
	Now           func() time.Time
}

func (h *Handler) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

// Register mounts the routes under /v1/borrowing and the internal routes under /internal/v1.
func (h *Handler) Register(r gin.IRouter) {
	h.registerInternal(r)
	g := r.Group("/v1/borrowing", principal.RequireAuth())
	g.POST("/identity/extract", h.extract)

	g.GET("/persons", h.listPersons)
	g.POST("/persons", h.createPerson)
	g.GET("/persons/:id", h.getPerson)
	g.PATCH("/persons/:id", h.updatePerson)
	g.PUT("/persons/:id/photo", h.replacePhoto)
	g.GET("/persons/:id/identity", h.identity)
	g.GET("/persons/:id/photo", h.photo)

	g.GET("/sheets", h.listSheets)
	g.POST("/sheets", h.createSheet)
	g.GET("/sheets/export.csv", h.exportSheets)
	g.GET("/sheets/:id", h.getSheet)
	g.PATCH("/sheets/:id", h.updateSheet)
	g.POST("/sheets/:id/submit", h.submit)
	g.GET("/sheets/:id/signing", h.signing)
	g.POST("/sheets/:id/signing/refresh", h.refreshSigning)
	g.DELETE("/sheets/:id/signing", h.withdrawSigning)
	g.POST("/sheets/:id/approve", h.approve)
	g.POST("/sheets/:id/cancel", h.cancel)
	g.POST("/sheets/:id/returns", h.returnItems)
	g.POST("/sheets/:id/detect-items", h.detect)
}

type pageQuery struct {
	Limit  string `form:"limit"`
	Cursor string `form:"cursor"`
}

// params parses pagination; after is the ID cursor ("" for the first page).
func params(c *gin.Context) (pagination.Params, string, bool) {
	var q pageQuery
	_ = c.ShouldBindQuery(&q)
	p, err := pagination.Parse(q.Limit, q.Cursor)
	if err != nil {
		httpx.Fail(c, err)
		return p, "", false
	}
	after := ""
	if p.After != nil {
		after = p.After.ID
	}
	return p, after, true
}

// respond writes a page or fails.
func respond[T any](c *gin.Context, items []T, err error, limit int, id func(T) string) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, pagination.NewPage(items, limit, func(v T) pagination.Cursor { return pagination.Cursor{ID: id(v)} }))
}

func (h *Handler) check(c *gin.Context, perm string, target arn.ARN, parents ...arn.ARN) bool {
	if err := h.Authz.Check(c.Request.Context(), perm, target, parents...); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

// steppedUp fails unless the session was recently validated with a passkey.
func (h *Handler) steppedUp(c *gin.Context) bool {
	if principal.FromContext(c.Request.Context()).SteppedUp(StepUpACR, StepUpMaxAge, h.now()) {
		return true
	}
	httpx.Fail(c, problem.Forbidden("a recent passkey validation is required").WithCode("step_up_required"))
	return false
}

// scope merges the Lookup scopes of perms.
func (h *Handler) scope(ctx context.Context, perms ...string) (authzclient.Scope, error) {
	var out authzclient.Scope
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

// userID returns the human user of the request ("" for services and project keys).
func userID(c *gin.Context) string { return principal.FromContext(c.Request.Context()).UserID() }
