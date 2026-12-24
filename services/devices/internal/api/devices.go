package api

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// credentials is returned once with the raw API key.
type credentials struct {
	Device model.Device `json:"device"`
	APIKey string       `json:"api_key"`
}

func (h *Handler) listDevices(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, device.Sorts)
	if !ok {
		return
	}
	kind, status := c.Query("kind"), c.Query("status")
	if (kind != "" && !slices.Contains(model.Kinds, kind)) || (status != "" && !slices.Contains(model.Statuses, status)) {
		httpx.Fail(c, problem.Validation(map[string]string{"kind": "oneof", "status": "oneof"}))
		return
	}
	s, ok := h.scope(c)
	if !ok {
		return
	}
	f := device.Filter{Order: order, All: s.All, Sites: s.Sites, IDs: s.IDs, Site: c.Query("site"), Kind: kind, Status: status}
	ds, err := h.Devices.List(c.Request.Context(), f, after, limit+1)
	httpx.WriteSorted(c, ds, err, limit, order, func(d model.Device) string { return d.ID })
}

func (h *Handler) register(c *gin.Context) {
	var in device.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	if in.SiteID == "" {
		httpx.Fail(c, problem.Validation(map[string]string{"site_id": "required"}))
		return
	}
	if !h.check(c, PermCreate, arn.Site(in.SiteID)) {
		return
	}
	d, key, err := h.Devices.Register(c.Request.Context(), in)
	httpx.Write(c, http.StatusCreated, credentials{Device: d.View(), APIKey: key}, err)
}

func (h *Handler) getDevice(c *gin.Context) {
	if d, ok := h.loadDevice(c, PermRead); ok {
		c.JSON(http.StatusOK, d.View())
	}
}

func (h *Handler) updateDevice(c *gin.Context) {
	var p device.Patch
	if !httpx.BindJSON(c, &p) {
		return
	}
	d, ok := h.loadDevice(c, PermUpdate)
	if !ok {
		return
	}
	d, err := h.Devices.Update(c.Request.Context(), d, p)
	httpx.Write(c, http.StatusOK, d.View(), err)
}

func (h *Handler) deleteDevice(c *gin.Context) {
	d, ok := h.loadDevice(c, PermDelete)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := h.Devices.Delete(ctx, d)
	if err == nil {
		err = h.Jobs.CancelDevice(ctx, d.ID)
	}
	httpx.NoContent(c, err)
}

func (h *Handler) rotate(c *gin.Context) {
	d, ok := h.loadDevice(c, PermUpdate)
	if !ok {
		return
	}
	d, key, err := h.Devices.Rotate(c.Request.Context(), d)
	httpx.Write(c, http.StatusOK, credentials{Device: d.View(), APIKey: key}, err)
}

func (h *Handler) moonraker(c *gin.Context) {
	var in device.MoonrakerInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	d, ok := h.loadDevice(c, PermUpdate)
	if !ok {
		return
	}
	d, err := h.Devices.SetMoonraker(c.Request.Context(), d, in)
	httpx.Write(c, http.StatusOK, d.View(), err)
}

func (h *Handler) sync(c *gin.Context) {
	d, ok := h.loadDevice(c, PermUpdate)
	if !ok {
		return
	}
	n, err := h.Prints.Sync(c.Request.Context(), d)
	httpx.Write(c, http.StatusOK, gin.H{"prints": n}, err)
}
