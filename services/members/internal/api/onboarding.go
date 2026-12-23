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
// like the directory, any user may read them. Documents to sign follow authorizeDocument.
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
	uid := principal.FromContext(c.Request.Context()).UserID() //nolint:forbidigo // photos are readable by anyone signed in, writes check isSelf
	if uid == "" || (in.Action == "write" && !isSelf(c, o.Leaf().ID)) {
		httpx.Fail(c, problem.Forbidden("permission denied"))
		return
	}
	c.Status(http.StatusNoContent)
}
