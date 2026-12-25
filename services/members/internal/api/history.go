package api

import (
	"context"
	"math"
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
	"github.com/Atelier-Epita/intranet/services/members/internal/owndata"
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

// Export is the GDPR export of the requester: only their own data.
type Export struct {
	GeneratedAt time.Time                 `json:"generated_at"`
	Profile     member.View               `json:"profile"`
	Terms       []membership.Term         `json:"membership_terms"`
	Mandates    []membership.Mandate      `json:"mandates"`
	Trainings   []training.ValidationView `json:"trainings"`
	Documents   []agreement.Signature     `json:"signed_documents"`
	History     []history.Entry           `json:"history"`
	// Services holds what the other services know, by section; NotIncluded what they cannot give yet.
	Services    map[string]owndata.Section `json:"services"`
	NotIncluded []string                   `json:"not_included"`
}

// exportPage is the number of items read at once.
const exportPage = 500

// all reads every item of a list sorted by ID.
func all[T any](page func(after string, limit int) ([]T, error), id func(T) string) ([]T, error) {
	out := []T{}
	for after := ""; ; {
		items, err := page(after, exportPage)
		if err != nil {
			return nil, err
		}
		out = append(out, items...)
		if len(items) < exportPage {
			return out, nil
		}
		after = id(items[len(items)-1])
	}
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
	if e.Terms, err = all(func(after string, n int) ([]membership.Term, error) {
		return h.Membership.ListTerms(ctx, id, after, n)
	}, func(t membership.Term) string { return t.ID }); err != nil {
		return e, err
	}
	if e.Mandates, err = all(func(after string, n int) ([]membership.Mandate, error) {
		return h.Membership.ListMandates(ctx, id, after, n)
	}, func(m membership.Mandate) string { return m.ID }); err != nil {
		return e, err
	}
	if e.Trainings, err = all(func(after string, n int) ([]training.ValidationView, error) {
		return h.Trainings.ListForMember(ctx, id, after, n)
	}, func(v training.ValidationView) string { return v.ID }); err != nil {
		return e, err
	}
	for i := range e.Trainings { // other members' identifiers are not the requester's data
		e.Trainings[i].ValidatedBy, e.Trainings[i].RevokedBy = "", ""
	}
	if e.Documents, err = all(func(after string, n int) ([]agreement.Signature, error) {
		return h.Documents.Export(ctx, id, after, n)
	}, func(s agreement.Signature) string { return s.ID }); err != nil {
		return e, err
	}
	if e.History, err = h.History.History(ctx, id, nil, math.MaxInt); err != nil {
		return e, err
	}
	e.Services, e.NotIncluded = h.OwnData.Read(ctx, id), owndata.NotIncluded
	return e, nil
}
