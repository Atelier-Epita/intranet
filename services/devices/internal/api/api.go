// Package api exposes the devices REST API under /v1/devices (users and device agents) and the files
// delegate under /internal/v1.
package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/printing"
)

// Permissions (see pkg/catalog).
const (
	PermRead       = "devices.device.read"
	PermCreate     = "devices.device.create"
	PermUpdate     = "devices.device.update"
	PermDelete     = "devices.device.delete"
	PermSubmit     = "devices.job.submit"
	PermFileManage = "devices.file.manage"
)

// Authorizer asks authz for decisions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
	Lookup(ctx context.Context, permission string) (authzclient.Scope, error)
}

// Labels renders item labels.
type Labels interface {
	LabelSVG(ctx context.Context, itemID, template string) ([]byte, error)
}

// Handler serves the API.
type Handler struct {
	Devices *device.Service
	Jobs    *job.Service
	Prints  *printing.Service
	Labels  Labels
	// SalesLabels renders the labels of production items (jobs whose source is "sales").
	SalesLabels Labels
	Authz       Authorizer
}

// Register mounts the routes.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/devices", principal.RequireAuth())
	a := g.Group("/agent", h.agent)
	a.POST("/heartbeat", h.heartbeat)
	a.GET("/jobs", h.agentJobs)
	a.POST("/jobs/:id/ack", h.agentAck)
	a.POST("/jobs/:id/done", h.agentDone)
	a.POST("/jobs/:id/fail", h.agentFail)
	a.GET("/jobs/:id/label.svg", h.agentLabel)

	u := g.Group("", h.usersOnly)
	u.GET("", h.listDevices)
	u.POST("", h.register)
	u.GET("/jobs", h.listJobs)
	u.GET("/jobs/:id", h.getJob)
	u.POST("/jobs/:id/cancel", h.cancelJob)
	u.POST("/jobs/:id/retry", h.retryJob)
	u.POST("/jobs/:id/consume", h.consumeJob)
	u.GET("/prints/:id", h.getPrint)
	u.PUT("/prints/:id/attribution", h.attribute)
	u.POST("/prints/:id/consume", h.consumePrint)
	u.GET("/:id", h.getDevice)
	u.PATCH("/:id", h.updateDevice)
	u.DELETE("/:id", h.deleteDevice)
	u.POST("/:id/credentials/rotate", h.rotate)
	u.PUT("/:id/moonraker", h.moonraker)
	u.POST("/:id/sync", h.sync)
	u.POST("/:id/jobs", h.submit)
	u.POST("/:id/logs", h.logJob)
	u.GET("/:id/prints", h.listPrints)

	r.POST("/internal/v1/attachments/authorize", principal.RequireAuth(), h.authorizeAttachment)
}

// isDevice reports whether the principal is a device API key.
func isDevice(p principal.Principal) bool {
	return p.Kind == principal.KindAPIKey && p.OwnerKind == principal.OwnerDevice
}

// usersOnly keeps device keys out of the user routes.
func (h *Handler) usersOnly(c *gin.Context) {
	if isDevice(principal.FromContext(c.Request.Context())) {
		httpx.Fail(c, problem.Forbidden("device keys may only call the agent API"))
		return
	}
	c.Next()
}

// params parses the pagination query parameters and returns the cursor ID.
func params(c *gin.Context) (pagination.Params, string, bool) {
	p, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, err)
		return p, "", false
	}
	if p.After == nil {
		return p, "", true
	}
	return p, p.After.ID, true
}

// page writes a page of items fetched with limit+1, or fails.
func page[T any](c *gin.Context, items []T, err error, limit int, id func(T) string) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, pagination.NewPage(items, limit, func(t T) pagination.Cursor { return pagination.Cursor{ID: id(t)} }))
}

// plainDenial reports a plain permission denial (not step-up, admin mode or dependency errors).
func plainDenial(err error) bool {
	p := problem.From(err)
	return p.Status == http.StatusForbidden && p.Code == "forbidden"
}

// readable hides resources the caller may not read (404) but keeps other errors.
func readable(err, notFound error) error {
	if err != nil && plainDenial(err) {
		return notFound
	}
	return err
}

// check fails the request unless the caller holds perm on target.
func (h *Handler) check(c *gin.Context, perm string, target arn.ARN, parents ...arn.ARN) bool {
	if err := h.Authz.Check(c.Request.Context(), perm, target, parents...); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

// loadDevice returns the device of the path when the caller holds perm on it; unreadable devices
// are not found.
func (h *Handler) loadDevice(c *gin.Context, perm string) (model.Device, bool) {
	ctx := c.Request.Context()
	d, err := h.Devices.Load(ctx, c.Param("id"))
	if err == nil {
		err = h.Authz.Check(ctx, PermRead, d.ARN(), model.SiteARN(d.SiteID))
		err = readable(err, device.ErrNotFound)
	}
	if err == nil && perm != PermRead {
		err = h.Authz.Check(ctx, perm, d.ARN(), model.SiteARN(d.SiteID))
	}
	if err != nil {
		httpx.Fail(c, err)
		return d, false
	}
	return d, true
}

// submitParents are the parents of a devices.job.submit check.
func submitParents(site, project string) []arn.ARN {
	ps := []arn.ARN{model.SiteARN(site)}
	if project != "" {
		ps = append(ps, model.ProjectARN(site, project))
	}
	return ps
}

// scope returns the devices.device.read scope of the caller.
func (h *Handler) scope(c *gin.Context) (authzclient.Scope, bool) {
	s, err := h.Authz.Lookup(c.Request.Context(), PermRead)
	if err != nil {
		httpx.Fail(c, err)
		return s, false
	}
	return s, true
}
