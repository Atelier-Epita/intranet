package api

import (
	"errors"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/printing"
)

func (h *Handler) listPrints(c *gin.Context) {
	limit, before, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	f := printing.Filter{Status: c.Query("status"), Unattributed: c.Query("unattributed") == "true"}
	if f.Status != "" && !slices.Contains(model.PrintStatuses, f.Status) {
		httpx.Fail(c, problem.Validation(map[string]string{"status": "oneof"}))
		return
	}
	d, ok := h.loadDevice(c, PermRead)
	if !ok {
		return
	}
	f.DeviceID = d.ID
	ps, err := h.Prints.List(c.Request.Context(), f, before, limit+1)
	httpx.WritePage(c, ps, err, limit, func(p model.Print) string { return p.ID })
}

// loadPrint returns the print of the path and its printer when the caller may read the printer.
func (h *Handler) loadPrint(c *gin.Context) (model.Print, model.Device, bool) {
	ctx := c.Request.Context()
	p, err := h.Prints.Get(ctx, c.Param("id"))
	var d model.Device
	if err == nil {
		if d, err = h.Devices.Load(ctx, p.DeviceID); errors.Is(err, device.ErrNotFound) {
			err = printing.ErrNotFound
		}
	}
	if err == nil {
		err = h.Authz.Check(ctx, PermRead, d.ARN(), arn.Site(d.SiteID))
	}
	if err != nil {
		httpx.Fail(c, readable(err, printing.ErrNotFound))
		return p, d, false
	}
	return p, d, true
}

func (h *Handler) getPrint(c *gin.Context) {
	if p, _, ok := h.loadPrint(c); ok {
		c.JSON(http.StatusOK, p)
	}
}

// attribute requires devices.job.submit (project parent) and, to attribute the print to another member than
// the caller or to change the attribution of somebody else, devices.device.update on the printer.
func (h *Handler) attribute(c *gin.Context) {
	var in printing.Attribution
	if !httpx.BindJSON(c, &in) {
		return
	}
	if err := in.Validate(); err != nil {
		httpx.Fail(c, err)
		return
	}
	p, d, ok := h.loadPrint(c)
	if !ok || !h.check(c, PermSubmit, model.JobARN(d.SiteID, p.ID), submitParents(d.SiteID, in.ProjectID)...) {
		return
	}
	caller := principal.FromContext(c.Request.Context())
	uid := caller.UserID() //nolint:forbidigo // devices.job.submit is checked above
	mine := p.UserID != "" && p.UserID == uid || p.UserID == "" && (p.ProjectID == "" || p.AttributedBy == caller.ID)
	changed := in.UserID != p.UserID || in.ProjectID != p.ProjectID
	if (in.UserID != "" && in.UserID != uid || changed && !mine) && !h.check(c, PermUpdate, d.ARN(), arn.Site(d.SiteID)) {
		return
	}
	p, err := h.Prints.Attribute(c.Request.Context(), d, p, in)
	httpx.Write(c, http.StatusOK, p, err)
}

func (h *Handler) consumePrint(c *gin.Context) {
	p, d, ok := h.loadPrint(c)
	if !ok || !h.check(c, PermSubmit, model.JobARN(d.SiteID, p.ID), submitParents(d.SiteID, p.ProjectID)...) {
		return
	}
	p, err := h.Prints.Consume(c.Request.Context(), p)
	httpx.Write(c, http.StatusOK, p, err)
}
