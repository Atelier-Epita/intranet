package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// StepUp is the step-up requirement of second factor management.
type StepUp struct {
	ACR    string
	MaxAge time.Duration
}

type factorName struct {
	Name string `json:"name" binding:"required,max=200"`
}

type totpCode struct {
	Code string `json:"code" binding:"required,max=16"`
}

type webauthnFinish struct {
	ChallengeID string          `json:"challenge_id" binding:"required,max=64"`
	Credential  json.RawMessage `json:"credential" binding:"required"`
}

type createdTOTP struct {
	ID         string `json:"id"`
	Secret     string `json:"secret"`
	OTPAuthURI string `json:"otpauth_uri"`
}

func (h *Handler) registerMFA(g *gin.RouterGroup) {
	m := g.Group("/me/mfa")
	m.GET("", h.listFactors)
	m.POST("/totp", h.createTOTP)
	m.POST("/totp/:id/confirm", h.confirmTOTP)
	m.POST("/webauthn/begin", h.beginWebAuthn)
	m.POST("/webauthn/finish", h.finishWebAuthn)
	m.DELETE("/:id", h.deleteFactor)
}

func stepUpRequired() *problem.Problem {
	return problem.Forbidden("a recent second factor validation is required").WithCode("step_up_required")
}

// sessionOnly rejects principals that are not users signed in with a browser: a bearer token must not
// enrol, activate or delete the factors protecting the account.
func sessionOnly(c *gin.Context) (principal.Principal, bool) {
	p, ok := userOnly(c)
	if ok && p.Bearer {
		httpx.Fail(c, problem.Forbidden("a browser session is required"))
		return p, false
	}
	return p, ok
}

// enrolling authorizes a factor registration: the first factor only needs a user session, further
// ones a fresh step-up.
func (h *Handler) enrolling(c *gin.Context) (principal.Principal, bool) {
	p, ok := sessionOnly(c)
	if !ok {
		return p, false
	}
	n, err := h.MFA.Count(c.Request.Context(), p.ID)
	if err != nil {
		httpx.Fail(c, err)
		return p, false
	}
	if n > 0 && !p.SteppedUp(h.StepUp.ACR, h.StepUp.MaxAge, time.Now()) {
		httpx.Fail(c, stepUpRequired())
		return p, false
	}
	return p, true
}

func (h *Handler) listFactors(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	p, ok := userOnly(c)
	if !ok {
		return
	}
	fs, err := h.MFA.List(c.Request.Context(), p.ID, after, limit+1)
	httpx.WritePage(c, fs, err, limit, func(f model.Factor) string { return f.ID })
}

func (h *Handler) createTOTP(c *gin.Context) {
	var in factorName
	p, ok := h.enrolling(c)
	if !ok || !httpx.BindJSON(c, &in) {
		return
	}
	t, err := h.MFA.CreateTOTP(c.Request.Context(), p.ID, in.Name)
	httpx.Write(c, http.StatusCreated, createdTOTP{ID: t.Factor.ID, Secret: t.Secret, OTPAuthURI: t.OTPAuthURI}, err)
}

func (h *Handler) confirmTOTP(c *gin.Context) {
	var in totpCode
	p, ok := h.enrolling(c)
	if !ok || !httpx.BindJSON(c, &in) {
		return
	}
	f, err := h.MFA.ConfirmTOTP(c.Request.Context(), p.ID, c.Param("id"), in.Code)
	httpx.Write(c, http.StatusOK, f, err)
}

func (h *Handler) beginWebAuthn(c *gin.Context) {
	var in factorName
	p, ok := h.enrolling(c)
	if !ok || !httpx.BindJSON(c, &in) {
		return
	}
	id, opts, err := h.MFA.BeginWebAuthn(c.Request.Context(), p.ID, in.Name)
	httpx.Write(c, http.StatusOK, gin.H{"challenge_id": id, "options": opts}, err)
}

func (h *Handler) finishWebAuthn(c *gin.Context) {
	var in webauthnFinish
	p, ok := h.enrolling(c)
	if !ok || !httpx.BindJSON(c, &in) {
		return
	}
	f, err := h.MFA.FinishWebAuthn(c.Request.Context(), p.ID, in.ChallengeID, in.Credential)
	httpx.Write(c, http.StatusCreated, f, err)
}

func (h *Handler) deleteFactor(c *gin.Context) {
	p, ok := sessionOnly(c)
	if !ok {
		return
	}
	if !p.SteppedUp(h.StepUp.ACR, h.StepUp.MaxAge, time.Now()) {
		httpx.Fail(c, stepUpRequired())
		return
	}
	httpx.NoContent(c, h.MFA.Delete(c.Request.Context(), p.ID, c.Param("id")))
}
