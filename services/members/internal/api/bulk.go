package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

type bulkBody struct {
	IDs     []string  `json:"ids" binding:"required,min=1,max=200,unique,dive,required,max=64"`
	Action  string    `json:"action" binding:"required,oneof=update delete restore"`
	Status  *string   `json:"status" binding:"omitempty,max=32"`
	Poles   *[]string `json:"poles"`
	SiteIDs *[]string `json:"site_ids"`
}

type bulkResult struct {
	ID    string `json:"id"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// bulk applies one action to many members; each member is authorized and reported separately.
func (h *Handler) bulk(c *gin.Context) {
	var b bulkBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	if b.Action == "update" && b.Status == nil && b.Poles == nil && b.SiteIDs == nil {
		httpx.Fail(c, problem.Validation(map[string]string{"action": "nothing_to_update"}))
		return
	}
	patch := member.Patch{Poles: b.Poles, SiteIDs: b.SiteIDs}
	if err := patch.Validate(); err != nil {
		httpx.Fail(c, err)
		return
	}
	out := make([]bulkResult, 0, len(b.IDs))
	for _, id := range b.IDs {
		err := h.bulkOne(c, id, b, patch)
		r := bulkResult{ID: id, OK: err == nil}
		if err != nil {
			r.Error = problem.From(err).Code
		}
		out = append(out, r)
	}
	c.JSON(http.StatusOK, gin.H{"results": out})
}

func (h *Handler) bulkOne(c *gin.Context, id string, b bulkBody, patch member.Patch) error {
	ctx := c.Request.Context()
	m, err := h.Members.Load(ctx, id)
	if err != nil {
		return err
	}
	perm := PermUpdate
	if b.Action != "update" {
		perm = PermDelete
	}
	if err := h.Authz.Check(ctx, perm, member.ARN(id), member.SiteParents(m.SiteIDs)...); err != nil {
		return err
	}
	switch b.Action {
	case "delete":
		_, err = h.Members.Delete(ctx, id)
	case "restore":
		_, err = h.Members.Restore(ctx, id)
	default:
		if err := h.mayAddSites(ctx, m, patch.SiteIDs); err != nil {
			return err
		}
		if patch.Poles != nil || patch.SiteIDs != nil {
			if _, err = h.Members.Update(ctx, id, patch); err != nil {
				return err
			}
		}
		if b.Status != nil {
			_, err = h.Members.ChangeStatus(ctx, id, *b.Status)
		}
	}
	return err
}
