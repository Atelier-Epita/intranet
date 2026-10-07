package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/issue"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

func (h *Handler) registerIssues(g *gin.RouterGroup) {
	g.GET("/issues", h.listIssues)
	g.POST("/issues", h.reportIssue)
	g.GET("/issues/:id", h.getIssue)
	g.PATCH("/issues/:id", h.updateIssue)
	g.PUT("/issues/:id/status", h.setIssueStatus)
}

type issueQuery struct {
	Site    string `form:"site" binding:"max=64"`
	Item    string `form:"item" binding:"max=64"`
	Status  string `form:"status" binding:"omitempty,oneof=ouvert en_cours resolu"`
	Project string `form:"project" binding:"max=64"`
}

func (h *Handler) listIssues(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	var q issueQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	s, ok := h.scope(c, PermRead)
	if !ok {
		return
	}
	f := issue.Filter{Site: q.Site, ItemID: q.Item, Status: q.Status, Project: q.Project, Scope: s}
	is, err := h.Issues.List(c.Request.Context(), f, after, p.Limit+1)
	respond(c, is, err, p.Limit, func(v issue.Issue) string { return v.ID })
}

func (h *Handler) reportIssue(c *gin.Context) {
	var in issue.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	is, err := h.Issues.Prepare(ctx, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if h.check(c, PermIssueReport, is.ARN(), is.Parents()...) {
		reply[issue.Issue](c, http.StatusCreated)(h.Issues.Report(ctx, is))
	}
}

func (h *Handler) loadIssue(c *gin.Context) (issue.Issue, bool) {
	is, err := h.Issues.Load(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
	}
	return is, err == nil
}

func (h *Handler) getIssue(c *gin.Context) {
	is, ok := h.loadIssue(c)
	if ok && h.check(c, PermRead, item.ARN(is.SiteID, is.ItemID), is.Parents()...) {
		c.JSON(http.StatusOK, is)
	}
}

// updateIssue lets the reporter, or anyone handling issues, edit an issue.
func (h *Handler) updateIssue(c *gin.Context) {
	var p issue.Patch
	if !httpx.BindJSON(c, &p) {
		return
	}
	is, ok := h.loadIssue(c)
	if !ok {
		return
	}
	self := is.ReportedBy != "" && is.ReportedBy == principal.FromContext(c.Request.Context()).ID
	if (self && p.AssigneeID == nil) || h.check(c, PermIssueHandle, is.ARN(), is.Parents()...) {
		reply[issue.Issue](c, http.StatusOK)(h.Issues.Update(c.Request.Context(), is.ID, p))
	}
}

type issueStatusBody struct {
	Status     string `json:"status" binding:"required,oneof=ouvert en_cours resolu"`
	Resolution string `json:"resolution" binding:"max=4000"`
}

func (h *Handler) setIssueStatus(c *gin.Context) {
	var b issueStatusBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	is, ok := h.loadIssue(c)
	if ok && h.check(c, PermIssueHandle, is.ARN(), is.Parents()...) {
		reply[issue.Issue](c, http.StatusOK)(h.Issues.SetStatus(c.Request.Context(), is.ID, b.Status, b.Resolution))
	}
}
