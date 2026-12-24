package api

import (
	"context"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
)

// Statuses lists the sheet statuses accepted by filters.
var Statuses = []string{sheet.StatusDraft, sheet.StatusSigning, sheet.StatusPending, sheet.StatusOngoing, sheet.StatusPartial,
	sheet.StatusReturned, sheet.StatusCancelled}

// own reports whether uid borrowed or created sh.
func own(uid string, sh sheet.Sheet) bool {
	return uid != "" && (sh.Borrower.MemberID == uid || sh.CreatedBy == uid)
}

// authorizeSheet returns nil when the caller may act on sh with perm; its member borrower and
// its creator always pass when signed in (not through an API key). Reads fall back to read_all
// (elevated) and approve (approvers).
func (h *Handler) authorizeSheet(ctx context.Context, sh sheet.Sheet, perm string) error {
	if own(principal.FromContext(ctx).SessionUserID(), sh) {
		return nil
	}
	err := h.Authz.Check(ctx, perm, sh.ARN(), sh.Parents()...)
	if err != nil && perm == PermRead {
		for _, fallback := range []string{PermReadAll, PermApprove} {
			if h.Authz.Check(ctx, fallback, sh.ARN(), sh.Parents()...) == nil {
				return nil
			}
		}
	}
	return err
}

// authorizeFiles answers the files service about the files of a sheet. The member borrower and the
// creator attach files while the sheet accepts them; otherwise borrowing.sheet.update is required.
func (h *Handler) authorizeFiles(ctx context.Context, req attachment.Request) error {
	id, ok := sheet.IDOf(req.Owner)
	if !ok {
		return attachment.ErrUnknownOwner
	}
	sh, err := h.Sheets.Load(ctx, id)
	switch {
	case err != nil:
		return err
	case sh.SiteID != req.Owner.Site:
		return attachment.ErrUnknownOwner
	case !req.Write:
		return h.authorizeSheet(ctx, sh, PermRead)
	case sh.AcceptsFiles():
		return h.authorizeSheet(ctx, sh, PermUpdate)
	}
	return h.Authz.Check(ctx, PermUpdate, sh.ARN(), sh.Parents()...)
}

// loadSheet loads :id and authorizes perm on it (see authorizeSheet).
func (h *Handler) loadSheet(c *gin.Context, perm string) (sheet.Sheet, bool) {
	ctx := c.Request.Context()
	sh, err := h.Sheets.Load(ctx, c.Param("id"))
	if err == nil {
		err = h.authorizeSheet(ctx, sh, perm)
	}
	if err != nil {
		httpx.Fail(c, err)
		return sh, false
	}
	return sh, true
}

// sheetFilter parses the list filters and the caller scope (read, plus read_all in admin mode).
func (h *Handler) sheetFilter(c *gin.Context) (sheet.Filter, bool) {
	ctx := c.Request.Context()
	f := sheet.Filter{
		UserID: principal.FromContext(ctx).SessionUserID(), Status: c.Query("status"), Site: c.Query("site"), ProjectID: c.Query("project_id"),
		BorrowerKind: c.Query("borrower_kind"), MemberID: c.Query("member_id"), PersonID: c.Query("person_id"),
		ItemID: c.Query("item_id"), Query: c.Query("q"), Overdue: c.Query("overdue") == "true",
	}
	bad := map[string]string{}
	check := func(ok bool, field string) {
		if !ok {
			bad[field] = "invalid"
		}
	}
	check(f.Status == "" || slices.Contains(Statuses, f.Status), "status")
	check(f.Site == "" || arn.ValidSlug(f.Site), "site")
	check(f.BorrowerKind == "" || f.BorrowerKind == sheet.KindMember || f.BorrowerKind == sheet.KindExternal, "borrower_kind")
	for field, v := range map[string]string{"project_id": f.ProjectID, "person_id": f.PersonID, "item_id": f.ItemID} {
		check(v == "" || ids.Valid(v), field)
	}
	if len(bad) > 0 {
		httpx.Fail(c, problem.Validation(bad))
		return f, false
	}
	if c.Query("mine") == "true" {
		return f, true
	}
	var err error
	f.Scope, err = h.Authz.Lookup(ctx, PermRead)
	if err == nil && principal.FromContext(ctx).AdminMode {
		var all authzclient.Scope
		all, err = h.Authz.Lookup(ctx, PermReadAll)
		f.Scope = f.Scope.Union(all)
	}
	if err != nil {
		httpx.Fail(c, err)
		return f, false
	}
	return f, true
}

func (h *Handler) listSheets(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, sheet.Sorts)
	if !ok {
		return
	}
	f, ok := h.sheetFilter(c)
	if !ok {
		return
	}
	f.Order = order
	items, err := h.Sheets.List(c.Request.Context(), f, after, limit+1)
	httpx.WriteSorted(c, items, err, limit, order, func(v sheet.View) string { return v.ID })
}

func (h *Handler) createSheet(c *gin.Context) {
	var in sheet.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	if !arn.ValidSlug(in.SiteID) {
		httpx.Fail(c, problem.Validation(map[string]string{"site_id": "site"}))
		return
	}
	if !h.check(c, PermCreate, sheet.ARN(in.SiteID, arn.Wildcard), sheet.Parents(in.SiteID, in.ProjectID)...) {
		return
	}
	ctx := c.Request.Context()
	if in.Borrower.Kind == sheet.KindExternal && ids.Valid(in.Borrower.PersonID) {
		p, err := h.Persons.Load(ctx, in.Borrower.PersonID)
		if err != nil {
			httpx.Fail(c, problem.Validation(map[string]string{"borrower.person_id": "not_found"}))
			return
		}
		if !h.check(c, PermPersonManage, person.ARN(p.ID), p.Parents()...) {
			return
		}
	}
	sh, err := h.Sheets.Create(ctx, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, h.Sheets.View(ctx, sh))
}

func (h *Handler) getSheet(c *gin.Context) {
	sh, ok := h.loadSheet(c, PermRead)
	if !ok {
		return
	}
	h.reply(c, sh, nil)
}

// reply writes the sheet returned by a command or fails.
func (h *Handler) reply(c *gin.Context, sh sheet.Sheet, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, h.Sheets.View(c.Request.Context(), sh))
}

func (h *Handler) updateSheet(c *gin.Context) {
	var p sheet.Patch
	if !httpx.BindJSON(c, &p) {
		return
	}
	sh, ok := h.loadSheet(c, PermUpdate)
	if !ok {
		return
	}
	sh, err := h.Sheets.Update(c.Request.Context(), sh.ID, p)
	h.reply(c, sh, err)
}
