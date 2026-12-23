package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/agreement"
	"github.com/Atelier-Epita/intranet/services/members/internal/history"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

func (h *Handler) history(c *gin.Context) {
	p, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	id, ok := h.requireSelfOrRead(c)
	if !ok {
		return
	}
	es, err := h.History.History(c.Request.Context(), id, p.After, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, pagination.NewPage(es, p.Limit, history.CursorOf))
}

// gdprExportLimit bounds each section of the export.
const gdprExportLimit = 10000

// Export is the GDPR export of the requester: only their own data.
type Export struct {
	GeneratedAt time.Time                 `json:"generated_at"`
	Profile     member.View               `json:"profile"`
	Terms       []membership.Term         `json:"membership_terms"`
	Mandates    []membership.Mandate      `json:"mandates"`
	Trainings   []training.ValidationView `json:"trainings"`
	Documents   []agreement.Signature     `json:"signed_documents"`
	History     []history.Entry           `json:"history"`
}

func (h *Handler) gdprExport(c *gin.Context) {
	ctx := c.Request.Context()
	uid := sessionUser(c)
	if uid == "" {
		httpx.Fail(c, problem.Forbidden("only signed-in users can export their data"))
		return
	}
	exp, err := h.buildExport(ctx, uid)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := h.Members.AuditRead(ctx, "members.member.gdpr_export", member.ARN(uid).String()); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="my-data.json"`)
	c.JSON(http.StatusOK, exp)
}

func (h *Handler) buildExport(ctx context.Context, id string) (Export, error) {
	m, err := h.Members.Load(ctx, id)
	if err != nil {
		return Export{}, err
	}
	e := Export{GeneratedAt: time.Now().UTC()}
	if e.Profile, err = h.Members.PrivateView(ctx, m); err != nil { //nolint:forbidigo // the caller's own data
		return e, err
	}
	if e.Terms, err = h.Membership.ListTerms(ctx, id, "", gdprExportLimit); err != nil {
		return e, err
	}
	if e.Mandates, err = h.Membership.ListMandates(ctx, id, "", gdprExportLimit); err != nil {
		return e, err
	}
	if e.Trainings, err = h.Trainings.ListForMember(ctx, id, "", gdprExportLimit); err != nil {
		return e, err
	}
	for i := range e.Trainings { // other members' identifiers are not the requester's data
		e.Trainings[i].ValidatedBy, e.Trainings[i].RevokedBy = "", ""
	}
	if e.Documents, err = h.Documents.Export(ctx, id, gdprExportLimit); err != nil {
		return e, err
	}
	e.History, err = h.History.History(ctx, id, nil, gdprExportLimit)
	return e, err
}
