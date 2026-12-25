package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
)

// MaxExportRows bounds a CSV export.
const MaxExportRows = 50000

// submit sends a draft to its borrower for electronic signature.
func (h *Handler) submit(c *gin.Context) {
	sh, ok := h.loadSheet(c, PermUpdate)
	if !ok {
		return
	}
	sh, err := h.Sheets.RequestSignature(c.Request.Context(), sh.ID)
	h.reply(c, sh, err)
}

// signing returns the signing session (bearer token of the borrower) of a sheet awaiting
// signature, to embed the signing page or show it as a QR code. Whoever holds it can sign: having
// created the sheet of a member is not enough, only the member and the staff running the counter get it.
func (h *Handler) signing(c *gin.Context) {
	sh, ok := h.loadSheet(c, PermUpdate)
	if !ok {
		return
	}
	member := sh.Borrower.Kind == sheet.KindMember
	if member && sh.Borrower.MemberID != principal.FromContext(c.Request.Context()).SessionUserID() &&
		!h.check(c, PermUpdate, sh.ARN(), sh.Parents()...) {
		return
	}
	s, err := h.Sheets.Session(c.Request.Context(), sh)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	noStore(c)
	c.JSON(http.StatusOK, s)
}

// refreshSigning applies the signature outcome now instead of waiting for the event.
func (h *Handler) refreshSigning(c *gin.Context) {
	sh, ok := h.loadSheet(c, PermRead)
	if !ok {
		return
	}
	sh, err := h.Sheets.Refresh(c.Request.Context(), sh.ID)
	h.reply(c, sh, err)
}

// withdrawSigning cancels the signature request and puts the sheet back in draft.
func (h *Handler) withdrawSigning(c *gin.Context) {
	sh, ok := h.loadSheet(c, PermUpdate)
	if !ok {
		return
	}
	sh, err := h.Sheets.Withdraw(c.Request.Context(), sh.ID)
	h.reply(c, sh, err)
}

// approve checks the items out. Approvers are members holding borrowing.sheet.approve;
// a member borrower may approve their own sheet.
func (h *Handler) approve(c *gin.Context) {
	ctx := c.Request.Context()
	sh, err := h.Sheets.Load(ctx, c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if principal.FromContext(ctx).UserID() == "" { //nolint:forbidigo // refuses project keys and services
		httpx.Fail(c, problem.Forbidden("sheets are approved by a member"))
		return
	}
	self := sh.Borrower.Kind == sheet.KindMember && sh.Borrower.MemberID == principal.FromContext(ctx).SessionUserID()
	if !self && !h.check(c, PermApprove, sh.ARN(), sh.Parents()...) {
		return
	}
	sh, err = h.Sheets.Approve(ctx, sh.ID)
	h.reply(c, sh, err)
}

func (h *Handler) cancel(c *gin.Context) {
	sh, ok := h.loadSheet(c, PermUpdate)
	if !ok {
		return
	}
	sh, err := h.Sheets.Cancel(c.Request.Context(), sh.ID)
	h.reply(c, sh, err)
}

func (h *Handler) returnItems(c *gin.Context) {
	var in sheet.ReturnInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	sh, ok := h.loadSheet(c, PermUpdate)
	if !ok {
		return
	}
	sh, err := h.Sheets.Return(c.Request.Context(), sh.ID, in)
	h.reply(c, sh, err)
}

// detect finds QR codes in sheet photos and suggests the matching items.
func (h *Handler) detect(c *gin.Context) {
	var in struct {
		FileIDs []string `json:"file_ids"`
	}
	if !httpx.BindJSON(c, &in) {
		return
	}
	sh, ok := h.loadSheet(c, PermUpdate)
	if !ok {
		return
	}
	if err := sheet.CheckDetectable(sh); err != nil {
		httpx.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	imgs, err := h.Sheets.Images(ctx, sh, in.FileIDs)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	d, err := h.Sheets.Detect(ctx, sh, imgs)
	httpx.Write(c, http.StatusOK, d, err)
}

func stamp(t time.Time) string { return t.Format(time.RFC3339) }

var exportColumns = []csvx.Column[sheet.View]{
	{Name: "id", Get: func(v sheet.View) string { return v.ID }},
	{Name: "site", Get: func(v sheet.View) string { return v.SiteID }},
	{Name: "project_id", Get: func(v sheet.View) string { return v.ProjectID }},
	{Name: "status", Get: func(v sheet.View) string { return v.Status }},
	{Name: "borrower_kind", Get: func(v sheet.View) string { return v.Borrower.Kind }},
	{Name: "borrower_id", Get: func(v sheet.View) string { return v.Borrower.MemberID + v.Borrower.PersonID }},
	{Name: "borrower_name", Get: func(v sheet.View) string { return v.Borrower.DisplayName }},
	{Name: "item_ids", Get: func(v sheet.View) string {
		out := make([]string, len(v.Lines))
		for i, l := range v.Lines {
			out[i] = l.ItemID
		}
		return strings.Join(out, "|")
	}},
	{Name: "due_at", Get: func(v sheet.View) string { return stamp(v.DueAt) }},
	{Name: "created_at", Get: func(v sheet.View) string { return stamp(v.CreatedAt) }},
	{Name: "returned_at", Get: func(v sheet.View) string {
		if v.ReturnedAt == nil {
			return ""
		}
		return stamp(*v.ReturnedAt)
	}},
}

// exportSheets writes the matching sheets as CSV (read_all, elevated); the export is audited.
func (h *Handler) exportSheets(c *gin.Context) {
	if !h.check(c, PermReadAll, SheetCollection) {
		return
	}
	f, ok := h.sheetFilter(c)
	if !ok {
		return
	}
	f.Scope.All = true
	ctx := c.Request.Context()
	var rows []sheet.View
	err := h.Sheets.Each(ctx, f, func(v sheet.View) error {
		if len(rows) >= MaxExportRows {
			return problem.BadRequest("export_too_large", "narrow the export with filters")
		}
		rows = append(rows, v)
		return nil
	})
	if err == nil {
		err = h.Sheets.Store.Audit(ctx, h.Sheets.Store.Record(ctx, "borrowing.sheet.export", SheetCollection.String()))
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	noStore(c)
	c.Header("Content-Disposition", `attachment; filename="borrowing-sheets.csv"`)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Status(http.StatusOK)
	_ = csvx.Write(c.Writer, exportColumns, rows)
}
