package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

func (h *Handler) submit(c *gin.Context) {
	var in job.SubmitInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	d, ok := h.loadDevice(c, PermRead)
	if !ok || !h.check(c, PermSubmit, model.JobARN(d.SiteID, ids.New()), submitParents(d.SiteID, in.ProjectID)...) {
		return
	}
	j, err := h.Jobs.Submit(c.Request.Context(), d, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, j)
}

func (h *Handler) logJob(c *gin.Context) {
	var in job.LogInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	d, ok := h.loadDevice(c, PermRead)
	if !ok || !h.check(c, PermSubmit, model.JobARN(d.SiteID, ids.New()), submitParents(d.SiteID, in.ProjectID)...) {
		return
	}
	j, err := h.Jobs.LogManual(c.Request.Context(), d, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, j)
}

func (h *Handler) listJobs(c *gin.Context) {
	p, before, ok := params(c)
	if !ok {
		return
	}
	f := job.Filter{Site: c.Query("site"), Device: c.Query("device"), Type: c.Query("type")}
	if s := c.Query("status"); s != "" {
		f.Statuses = strings.Split(s, ",")
	}
	bad := f.Type != "" && !slices.Contains(model.JobTypes, f.Type)
	for _, s := range f.Statuses {
		bad = bad || !slices.Contains(model.JobStatuses, s)
	}
	if bad {
		httpx.Fail(c, problem.Validation(map[string]string{"type": "oneof", "status": "oneof"}))
		return
	}
	s, ok := h.scope(c)
	if !ok {
		return
	}
	f.All, f.Sites, f.DeviceIDs = s.All, s.Sites, s.IDs
	js, err := h.Jobs.List(c.Request.Context(), f, before, p.Limit+1)
	page(c, js, err, p.Limit, func(j model.Job) string { return j.ID })
}

// jobTarget is the resource checked for a job: its device, or its site while unassigned.
func jobTarget(j model.Job) arn.ARN {
	if j.DeviceID == "" {
		return model.SiteARN(j.SiteID)
	}
	return model.DeviceARN(j.SiteID, j.DeviceID)
}

// loadJob returns the job of the path when the caller may read it and holds perm ("" for none) on its
// device.
func (h *Handler) loadJob(c *gin.Context, perm string) (model.Job, bool) {
	ctx := c.Request.Context()
	j, err := h.Jobs.Get(ctx, c.Param("id"))
	if err == nil {
		err = readable(h.Authz.Check(ctx, PermRead, jobTarget(j), model.SiteARN(j.SiteID)), job.ErrNotFound)
	}
	if err == nil && perm != "" {
		err = h.Authz.Check(ctx, perm, jobTarget(j), model.SiteARN(j.SiteID))
	}
	if err != nil {
		httpx.Fail(c, err)
		return j, false
	}
	return j, true
}

func (h *Handler) getJob(c *gin.Context) {
	if j, ok := h.loadJob(c, ""); ok {
		c.JSON(http.StatusOK, j)
	}
}

func (h *Handler) cancelJob(c *gin.Context) {
	j, ok := h.loadJob(c, PermUpdate)
	if !ok {
		return
	}
	j, err := h.Jobs.Cancel(c.Request.Context(), j)
	respond(c, j, err)
}

func (h *Handler) retryJob(c *gin.Context) {
	j, ok := h.loadJob(c, PermUpdate)
	if !ok {
		return
	}
	j, err := h.Jobs.Retry(c.Request.Context(), j)
	respond(c, j, err)
}

func (h *Handler) consumeJob(c *gin.Context) {
	j, ok := h.loadJob(c, "")
	if !ok || !h.check(c, PermSubmit, j.ARN(), submitParents(j.SiteID, j.ProjectID)...) {
		return
	}
	name := ""
	if d, err := h.Devices.Load(c.Request.Context(), j.DeviceID); err == nil {
		name = d.Name
	}
	j, err := h.Jobs.Consume(c.Request.Context(), j, name)
	respond(c, j, err)
}

// respond writes v or fails.
func respond[T any](c *gin.Context, v T, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}
