package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

func (h *Handler) completeOnboarding(c *gin.Context) {
	uid := sessionUser(c)
	if uid == "" {
		httpx.Fail(c, problem.Forbidden("only signed-in users can fill their onboarding form"))
		return
	}
	var in member.Onboarding
	if httpx.BindJSON(c, &in) {
		reply(c, http.StatusOK)(h.Members.CompleteOnboarding(c.Request.Context(), uid, in))
	}
}

func (h *Handler) requestOnboarding(c *gin.Context) {
	if m, ok := h.loadMember(c, PermUpdate, false); ok {
		reply(c, http.StatusOK)(h.Members.RequestOnboarding(c.Request.Context(), m.ID))
	}
}

type attachmentRequest struct {
	Owner  string `json:"owner" binding:"required,max=256"`
	Action string `json:"action" binding:"required,oneof=read write"`
}

// authorizeAttachment answers the files service for profile photos: users write their own and,
// like the directory, any signed-in user may read them; an API key needs members.member.read.
// Documents to sign follow authorizeDocument.
func (h *Handler) authorizeAttachment(c *gin.Context) {
	var in attachmentRequest
	if !httpx.BindJSON(c, &in) {
		return
	}
	o, err := arn.Parse(in.Owner)
	if err == nil && h.authorizeDocument(c, o, in.Action == "write") {
		return
	}
	if err != nil || len(o.Path) != 1 || o.String() != member.ARN(o.Leaf().ID).String() {
		httpx.Fail(c, problem.NotFound("owner_not_found", "unknown attachment owner"))
		return
	}
	id, read := o.Leaf().ID, in.Action == "read"
	switch {
	case isSelf(c, id), read && sessionUser(c) != "":
	case read && principal.FromContext(c.Request.Context()).Kind == principal.KindAPIKey:
		if _, ok := h.readMember(c, id); !ok {
			return
		}
	default:
		httpx.Fail(c, problem.Forbidden("permission denied"))
		return
	}
	c.Status(http.StatusNoContent)
}
