package api

import (
    "net/http"

    "github.com/gin-gonic/gin"

    "github.com/Atelier-Epita/intranet/pkg/httpx"
    "github.com/Atelier-Epita/intranet/services/members/internal/member"
)

type blameChange struct {
    Delta int `json:"delta" binding:"required,oneof=-1 1"`
}

// adjustBlames requires an elevated administrator permission, even for self.
func (h *Handler) adjustBlames(c *gin.Context) {
    var in blameChange
    if !httpx.BindJSON(c, &in) {
        return
    }
    m, err := h.Members.Load(c.Request.Context(), c.Param("id"))
    if err != nil {
        httpx.Fail(c, err)
        return
    }
    if !h.check(c, PermBlameManage, member.BlameARN(m.ID), member.SiteParents(m.SiteIDs)...) {
        return
    }
    reply(c, http.StatusOK)(h.Members.AdjustBlames(c.Request.Context(), m.ID, in.Delta))
}
