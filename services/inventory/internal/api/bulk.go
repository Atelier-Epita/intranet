package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

// Bulk actions.
const (
	bulkUpdate  = "update"
	bulkMove    = "move"
	bulkStatus  = "status"
	bulkDelete  = "delete"
	bulkRestore = "restore"
)

type bulkBody struct {
	IDs        []string    `json:"ids" binding:"required,min=1,max=500,unique,dive,required,max=64"`
	Action     string      `json:"action" binding:"required,oneof=update move status delete restore"`
	Patch      *item.Patch `json:"patch"`
	SiteID     string      `json:"site_id" binding:"max=64"`
	LocationID string      `json:"location_id" binding:"max=64"`
	Status     string      `json:"status" binding:"max=32"`
	Reason     string      `json:"reason" binding:"max=500"`
	// Force purges immediately on delete (admin mode required).
	Force bool `json:"force"`
}

type bulkResult struct {
	ID    string `json:"id"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// validate rejects bodies missing the parameters of their action.
func (b bulkBody) validate(p principal.Principal) error {
	switch {
	case b.Action == bulkUpdate && b.Patch == nil:
		return problem.Validation(map[string]string{"patch": "required"})
	case b.Action == bulkUpdate:
		if b.Patch.Version != nil {
			return problem.Validation(map[string]string{"patch.version": "not_allowed"})
		}
		return b.Patch.Validate()
	case b.Action == bulkStatus && b.Status == "":
		return problem.Validation(map[string]string{"status": "required"})
	case b.Action == bulkDelete && b.Force && !p.AdminMode:
		return problem.Forbidden("admin mode is required").WithCode("admin_mode_required")
	}
	return nil
}

// bulk applies one action to many items; each item is authorized and reported separately.
func (h *Handler) bulk(c *gin.Context) {
	var b bulkBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	if err := b.validate(principal.FromContext(c.Request.Context())); err != nil {
		httpx.Fail(c, err)
		return
	}
	out := make([]bulkResult, 0, len(b.IDs))
	for _, id := range b.IDs {
		err := h.bulkOne(c, id, b)
		r := bulkResult{ID: id, OK: err == nil}
		if err != nil {
			r.Error = problem.From(err).Code
		}
		out = append(out, r)
	}
	c.JSON(http.StatusOK, gin.H{"results": out})
}

func bulkPerm(action string) string {
	switch action {
	case bulkDelete, bulkRestore:
		return PermDelete
	}
	return PermUpdate
}

func (h *Handler) bulkOne(c *gin.Context, id string, b bulkBody) error {
	ctx := c.Request.Context()
	it, err := h.Items.Load(ctx, id)
	if err != nil {
		return err
	}
	if err := h.Authz.Check(ctx, bulkPerm(b.Action), it.ARN(), it.Parents()...); err != nil {
		return err
	}
	switch b.Action {
	case bulkUpdate:
		if p := b.Patch.ProjectID; p != nil && *p != "" && *p != it.ProjectID {
			if err := h.Authz.Check(ctx, PermUpdate, it.ARN(), item.Parents(it.SiteID, *p)...); err != nil {
				return err
			}
		}
		_, err = h.Items.Update(ctx, id, *b.Patch)
	case bulkMove:
		if b.SiteID != "" && b.SiteID != it.SiteID && item.ValidSite(b.SiteID) {
			if err := h.Authz.Check(ctx, PermCreate, item.ARN(b.SiteID, id), item.Parents(b.SiteID, it.ProjectID)...); err != nil {
				return err
			}
		}
		_, err = h.Items.Move(ctx, id, b.SiteID, b.LocationID)
	case bulkStatus:
		_, err = h.Items.ChangeStatus(ctx, id, b.Status, b.Reason)
	case bulkRestore:
		_, err = h.Items.Restore(ctx, id)
	case bulkDelete:
		if b.Force {
			return h.Items.Purge(ctx, id, true)
		}
		_, err = h.Items.Delete(ctx, id)
	}
	return err
}
