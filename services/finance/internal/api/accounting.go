package api

import (
	"bytes"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// yearParam reads a required fiscal year query parameter.
func yearParam(c *gin.Context) (int, bool) {
	y, err := strconv.Atoi(c.Query("year"))
	if err != nil || y < 2000 || y > 2200 {
		httpx.Fail(c, problem.Validation(map[string]string{"year": "required"}))
		return 0, false
	}
	return y, true
}

// journal lists the entries of a site and fiscal year (finance.export.run, sensitive).
func (h *Handler) journal(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	site, ok := siteParam(c)
	if !ok {
		return
	}
	year, ok := yearParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if err := h.authz(ctx).Check(ctx, access.ExportRun, access.Collection(access.TypeJournal, site)); err != nil {
		httpx.Fail(c, err)
		return
	}
	f := bson.D{{Key: "site_id", Value: site}, {Key: "fiscal_year", Value: year}}
	if j := c.Query("journal"); j != "" {
		f = append(f, bson.E{Key: "journal", Value: j})
	}
	items, err := store.Page[ledger.Entry](ctx, h.Store.Journal, f, after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, problem.Unavailable("finance store unavailable").Wrap(err))
		return
	}
	page(c, items, p.Limit, func(e ledger.Entry) string { return e.ID })
}

// fec exports the FEC file of a site and fiscal year (finance.export.run, sensitive, audited).
func (h *Handler) fec(c *gin.Context) {
	site, ok := siteParam(c)
	if !ok {
		return
	}
	year, ok := yearParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	target := access.Collection(access.TypeJournal, site)
	if err := h.authz(ctx).Check(ctx, access.ExportRun, target); err != nil {
		httpx.Fail(c, err)
		return
	}
	cfg, err := h.Settings.Get(ctx)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var buf bytes.Buffer
	n, err := ledger.ExportFEC(ctx, h.Store, site, year, &buf)
	if err != nil {
		httpx.Fail(c, problem.Unavailable("finance store unavailable").Wrap(err))
		return
	}
	rec := store.Record(ctx, "finance.export.run", target.String()).WithRef("fiscal_year", strconv.Itoa(year))
	if err := h.Store.Enqueue(ctx, store.Effects{Audit: []audit.Record{rec}}); err != nil {
		httpx.Fail(c, problem.Unavailable("audit unavailable").Wrap(err))
		return
	}
	siren := ""
	if org, err := h.Invoices.Org.Organization(ctx); err == nil && len(org.SIRET) >= 9 {
		siren = org.SIRET[:9]
	}
	c.Header("Content-Disposition", `attachment; filename="`+ledger.FECFileName(siren, year, cfg.FiscalYearStartMonth)+`"`)
	c.Header("X-Entry-Count", strconv.Itoa(n))
	c.Data(http.StatusOK, "text/plain; charset=iso-8859-15", buf.Bytes())
}
