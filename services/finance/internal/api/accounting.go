package api

import (
	"bytes"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// exportQuery reads the site and fiscal year of an accounting request and checks that the caller
// holds perm on the journal of the site. It returns the audit record of the access.
func (h *Handler) exportQuery(c *gin.Context, perm, action string) (site string, year int, rec audit.Record, ok bool) {
	if site, ok = siteParam(c); !ok {
		return site, 0, rec, false
	}
	year, err := strconv.Atoi(c.Query("year"))
	if err != nil || year < 2000 || year > 2200 {
		httpx.Fail(c, problem.Validation(map[string]string{"year": "required"}))
		return site, 0, rec, false
	}
	ctx := c.Request.Context()
	if err := h.authz(ctx).Check(ctx, perm, access.Collection(access.TypeJournal, site)); err != nil {
		httpx.Fail(c, err)
		return site, 0, rec, false
	}
	rec = h.Store.Record(ctx, action, access.Collection(access.TypeJournal, auditSite(site)).String())
	return site, year, rec.WithRef("fiscal_year", strconv.Itoa(year)), true
}

// journal lists the entries of a site and fiscal year.
func (h *Handler) journal(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	site, year, rec, ok := h.exportQuery(c, access.ExportRun, "finance.journal.list")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	f := append(store.Where([2]string{"site_id", site}, [2]string{"journal", c.Query("journal")}), bson.E{Key: "fiscal_year", Value: year})
	items, err := store.Page[ledger.Entry](ctx, h.Store.Journal, f, after, limit+1)
	httpx.WritePage(c, items, h.audited(ctx, err, rec), limit, func(e ledger.Entry) string { return e.ID })
}

// closing tells whether a fiscal year of a site is closed, or can be.
func (h *Handler) closing(c *gin.Context) {
	site, year, rec, ok := h.exportQuery(c, access.ExportRun, "finance.journal.read_closing")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	cfg, err := h.Settings.Get(ctx)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out, err := ledger.ClosingOf(ctx, h.Store, site, year, cfg.FiscalYearStartMonth, h.Invoices.Today())
	httpx.Write(c, http.StatusOK, out, h.audited(ctx, store.Problem(err, ""), rec))
}

// closeYear closes a fiscal year of a site for good (finance.journal.close, sensitive).
func (h *Handler) closeYear(c *gin.Context) {
	site, year, _, ok := h.exportQuery(c, access.JournalClose, "")
	if !ok {
		return
	}
	if !arn.ValidSlug(site) {
		httpx.Fail(c, problem.Validation(map[string]string{"site": "invalid"}))
		return
	}
	ctx := c.Request.Context()
	cfg, err := h.Settings.Get(ctx)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out, err := ledger.Close(ctx, h.Store, site, year, cfg.FiscalYearStartMonth, h.Invoices.Clock.Now().In(h.Invoices.TZ))
	httpx.Write(c, http.StatusOK, out, err)
}

// fec exports the FEC file of a site and fiscal year.
func (h *Handler) fec(c *gin.Context) {
	site, year, rec, ok := h.exportQuery(c, access.ExportRun, "finance.export.run")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	cfg, err := h.Settings.Get(ctx)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var buf bytes.Buffer
	n, err := ledger.ExportFEC(ctx, h.Store, site, year, h.Invoices.TZ, &buf)
	if err := h.audited(ctx, store.Problem(err, ""), rec); err != nil {
		httpx.Fail(c, err)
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
