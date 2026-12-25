package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

func (h *Handler) registerTrainings(g *gin.RouterGroup) {
	g.GET("/training-types", h.listTypes)
	g.POST("/training-types", h.createType)
	g.GET("/training-types/:tid", h.getType)
	g.PUT("/training-types/:tid", h.updateType)
	g.DELETE("/training-types/:tid", h.deleteType)
	g.GET("/trainings/expiring", h.expiring)
}

func (h *Handler) registerValidations(g *gin.RouterGroup) {
	g.GET("/:id/trainings", h.memberTrainings)
	g.POST("/:id/trainings", h.validate)
	g.DELETE("/:id/trainings/:vid", h.revoke)
}

func (h *Handler) listTypes(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ts, err := h.Trainings.ListTypes(c.Request.Context(), after, limit+1)
	httpx.WritePage(c, ts, err, limit, func(t training.Type) string { return t.ID })
}

func (h *Handler) getType(c *gin.Context) {
	reply(c, http.StatusOK)(h.Trainings.GetType(c.Request.Context(), c.Param("tid")))
}

func siteParents(site string) []arn.ARN { return training.Type{Site: site}.Parents() }

func (h *Handler) createType(c *gin.Context) {
	var in training.TypeInput
	if !httpx.BindJSON(c, &in) || !h.check(c, PermTraining, training.ARN(arn.Wildcard), siteParents(in.Site)...) {
		return
	}
	reply(c, http.StatusCreated)(h.Trainings.CreateType(c.Request.Context(), in))
}

// loadType loads :tid and checks perm on it.
func (h *Handler) loadType(c *gin.Context, perm string) (training.Type, bool) {
	t, err := h.Trainings.GetType(c.Request.Context(), c.Param("tid"))
	if err != nil {
		httpx.Fail(c, err)
		return t, false
	}
	return t, h.check(c, perm, training.ARN(t.ID), t.Parents()...)
}

func (h *Handler) updateType(c *gin.Context) {
	var in training.TypeInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	t, ok := h.loadType(c, PermTraining)
	if ok && in.Site != t.Site { // moving it also needs the permission on the target
		ok = h.check(c, PermTraining, training.ARN(t.ID), siteParents(in.Site)...)
	}
	if ok {
		reply(c, http.StatusOK)(h.Trainings.UpdateType(c.Request.Context(), t.ID, in))
	}
}

func (h *Handler) deleteType(c *gin.Context) {
	if t, ok := h.loadType(c, PermTraining); ok {
		httpx.NoContent(c, h.Trainings.DeleteType(c.Request.Context(), t.ID))
	}
}

func (h *Handler) memberTrainings(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	id, ok := h.requireSelfOrRead(c)
	if !ok {
		return
	}
	vs, err := h.Trainings.ListForMember(c.Request.Context(), id, after, limit+1)
	httpx.WritePage(c, vs, err, limit, func(v training.ValidationView) string { return v.ID })
}

type validateBody struct {
	TrainingID  string    `json:"training_id" binding:"required,max=32"`
	ValidatedAt time.Time `json:"validated_at"`
}

func (h *Handler) validate(c *gin.Context) {
	var b validateBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	ctx := c.Request.Context()
	m, err := h.Members.Load(ctx, c.Param("id"))
	if err == nil {
		err = h.hidden(ctx, m)
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if m.DeletedAt != nil {
		httpx.Fail(c, problem.Conflict("member_deleted", "member is deleted"))
		return
	}
	t, err := h.Trainings.GetType(ctx, b.TrainingID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.check(c, PermValidate, training.ARN(t.ID), t.Parents()...) {
		return
	}
	reply(c, http.StatusCreated)(h.Trainings.Validate(ctx, m.ID, t.ID, b.ValidatedAt))
}

func (h *Handler) revoke(c *gin.Context) {
	ctx := c.Request.Context()
	v, err := h.Trainings.GetValidation(ctx, c.Param("id"), c.Param("vid"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	t, _ := h.Trainings.GetType(ctx, v.TrainingID)
	if !h.check(c, PermValidate, training.ARN(v.TrainingID), t.Parents()...) {
		return
	}
	httpx.NoContent(c, h.Trainings.Revoke(ctx, v.MemberID, v.ID))
}

func (h *Handler) expiring(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	within := 30 * 24 * time.Hour
	if q := c.Query("within"); q != "" {
		d, err := time.ParseDuration(q)
		if err != nil || d <= 0 || d > 366*24*time.Hour {
			httpx.Fail(c, problem.BadRequest("invalid_within", "within must be a positive duration such as 720h"))
			return
		}
		within = d
	}
	scope, ok := h.scope(c, PermValidate)
	if !ok {
		return
	}
	vs, err := h.Trainings.Expiring(c.Request.Context(), scope, within, after, limit+1)
	httpx.WritePage(c, vs, err, limit, func(v training.ValidationView) string { return v.ID })
}
