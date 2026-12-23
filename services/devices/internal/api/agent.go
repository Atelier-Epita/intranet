package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

const ctxDevice = "atl.device"

// agent authenticates a device API key: its owner must be a live device whose active key is the
// caller. Disabled devices are rejected.
func (h *Handler) agent(c *gin.Context) {
	p := principal.FromContext(c.Request.Context())
	if !isDevice(p) {
		httpx.Fail(c, problem.Forbidden("the agent API needs a device API key"))
		return
	}
	d, err := h.Devices.Load(c.Request.Context(), p.OwnerID)
	switch {
	case errors.Is(err, device.ErrNotFound), err == nil && d.KeyID != p.ID:
		httpx.Fail(c, problem.Unauthorized("unknown device credentials"))
		return
	case err != nil:
		httpx.Fail(c, err)
		return
	case d.Disabled():
		httpx.Fail(c, device.ErrDisabled)
		return
	}
	c.Set(ctxDevice, d)
}

func current(c *gin.Context) model.Device { return c.MustGet(ctxDevice).(model.Device) }

type agentDevice struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	SiteID string `json:"site_id"`
}

func (h *Handler) heartbeat(c *gin.Context) {
	var in device.Heartbeat
	if c.Request.ContentLength != 0 && !httpx.BindJSON(c, &in) {
		return
	}
	d, err := h.Devices.Heartbeat(c.Request.Context(), current(c), in)
	httpx.Write(c, http.StatusOK, gin.H{"device": agentDevice{ID: d.ID, Kind: d.Kind, Name: d.Name, SiteID: d.SiteID},
		"poll_wait_s": int(job.MaxWait / time.Second)}, err)
}

// bounded parses an optional integer query parameter within [lo, hi].
func bounded(c *gin.Context, name string, def, lo, hi int) (int, bool) {
	raw := c.Query(name)
	if raw == "" {
		return def, true
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < lo || v > hi {
		httpx.Fail(c, problem.Validation(map[string]string{name: "range"}))
		return 0, false
	}
	return v, true
}

func (h *Handler) agentJobs(c *gin.Context) {
	wait, ok := bounded(c, "wait", 0, 0, int(job.MaxWait/time.Second))
	if !ok {
		return
	}
	limit, ok := bounded(c, "limit", 10, 1, 50)
	if !ok {
		return
	}
	js, err := h.Jobs.Poll(c.Request.Context(), current(c), time.Duration(wait)*time.Second, limit)
	httpx.Write(c, http.StatusOK, gin.H{"items": js}, err)
}

// ownJob returns the job of the path when it belongs to the calling device.
func (h *Handler) ownJob(c *gin.Context) (model.Job, bool) {
	j, err := h.Jobs.Own(c.Request.Context(), current(c), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return j, false
	}
	return j, true
}

func (h *Handler) agentAck(c *gin.Context) {
	if j, ok := h.ownJob(c); ok {
		j, err := h.Jobs.Ack(c.Request.Context(), j)
		httpx.Write(c, http.StatusOK, j, err)
	}
}

func (h *Handler) agentDone(c *gin.Context) {
	var in struct {
		Result map[string]any `json:"result"`
	}
	if c.Request.ContentLength != 0 && !httpx.BindJSON(c, &in) {
		return
	}
	if j, ok := h.ownJob(c); ok {
		j, err := h.Jobs.Done(c.Request.Context(), j, in.Result)
		httpx.Write(c, http.StatusOK, j, err)
	}
}

func (h *Handler) agentFail(c *gin.Context) {
	var in struct {
		Error string `json:"error"`
	}
	if c.Request.ContentLength != 0 && !httpx.BindJSON(c, &in) {
		return
	}
	if j, ok := h.ownJob(c); ok {
		j, err := h.Jobs.Fail(c.Request.Context(), j, in.Error)
		httpx.Write(c, http.StatusOK, j, err)
	}
}

// agentLabel serves the SVG of a label job of the calling device, rendered by inventory or projects.
func (h *Handler) agentLabel(c *gin.Context) {
	j, ok := h.ownJob(c)
	if !ok {
		return
	}
	item, _ := j.Payload["item_id"].(string)
	if j.Type != model.JobLabel || item == "" {
		httpx.Fail(c, job.ErrNotFound)
		return
	}
	template, _ := j.Payload["template"].(string)
	labels := h.Labels
	switch src, _ := j.Payload["source"].(string); src {
	case job.SourceProjects, job.SourceSales:
		labels = h.ProjectLabels
	case job.SourceLocation:
		labels = h.LocationLabels
	}
	svg, err := labels.LabelSVG(c.Request.Context(), item, template)
	switch {
	case errors.Is(err, svcclient.ErrNotFound):
		httpx.Fail(c, problem.NotFound("item_not_found", "the labelled item no longer exists"))
		return
	case err != nil:
		httpx.Fail(c, problem.BadGateway("label rendering unavailable").Wrap(err))
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, "image/svg+xml", svg)
}
