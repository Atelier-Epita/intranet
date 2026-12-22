// Package api exposes the borrowing REST API: sheets, external persons and identity documents.
package api

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// Permissions (see pkg/catalog).
const (
	PermRead         = "borrowing.sheet.read"
	PermCreate       = "borrowing.sheet.create"
	PermUpdate       = "borrowing.sheet.update"
	PermApprove      = "borrowing.sheet.approve"
	PermReadAll      = "borrowing.sheet.read_all"
	PermIdentityRead = person.PermIdentityRead
	PermPersonManage = "borrowing.person.manage"
)

// Step-up policy for identity data (phase 1 contracts).
const (
	StepUpACR    = "passkey"
	StepUpMaxAge = 15 * time.Minute
)

// SheetCollection is the ARN covering every sheet.
var SheetCollection = sheet.ARN(arn.Wildcard, arn.Wildcard)

// Handler serves the API.
type Handler struct {
	Sheets  *sheet.Service
	Persons *person.Service
	Vision  *clients.Vision
	Authz   authzclient.Authorizer
	// MaxPhotoBytes bounds uploaded photos.
	MaxPhotoBytes int64
	Now           clock.Func
}

// Register mounts the routes under /v1/borrowing and the internal routes under /internal/v1.
func (h *Handler) Register(r gin.IRouter) {
	attachment.Register(r, store.Service, h.authorizeFiles)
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

func (h *Handler) check(c *gin.Context, perm string, target arn.ARN, parents ...arn.ARN) bool {
	if err := h.Authz.Check(c.Request.Context(), perm, target, parents...); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

// steppedUp fails unless the session was recently validated with a passkey.
func (h *Handler) steppedUp(c *gin.Context) bool {
	if principal.FromContext(c.Request.Context()).SteppedUp(StepUpACR, StepUpMaxAge, h.Now.Now()) {
		return true
	}
	httpx.Fail(c, problem.Forbidden("a recent passkey validation is required").WithCode("step_up_required"))
	return false
}
