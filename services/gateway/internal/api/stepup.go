package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/gin-gonic/gin"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/events"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/session"
)

// ServiceID is the service principal the gateway uses to call authz step-up RPCs.
const ServiceID = "gateway"

// lockRetryAfter is the Retry-After of a locked step-up (the authz failure window).
const lockRetryAfter = "300"

// StepUpChallenge lists the second factors the user can step up with.
type StepUpChallenge struct {
	// Methods is a subset of "webauthn" and "totp".
	Methods  []string           `json:"methods"`
	WebAuthn *WebAuthnChallenge `json:"webauthn,omitempty"`
}

// WebAuthnChallenge is a single-use assertion request for navigator.credentials.get.
type WebAuthnChallenge struct {
	ChallengeID string `json:"challenge_id"`
	// Options is the PublicKeyCredentialRequestOptionsJSON.
	Options json.RawMessage `json:"options"`
}

// StepUpInput is a second factor proof.
type StepUpInput struct {
	Kind        string          `json:"kind" binding:"required,oneof=webauthn totp"`
	ChallengeID string          `json:"challenge_id" binding:"max=64"`
	Credential  json.RawMessage `json:"credential"`
	Code        string          `json:"code" binding:"max=16"`
}

func notEnrolled() *problem.Problem {
	return problem.Conflict("mfa_not_enrolled", "register a second factor first")
}

func noSession() *problem.Problem { return problem.Unauthorized("no active session") }

// activeSession returns the session of the request or fails with 401.
func activeSession(c *gin.Context) *session.Session {
	s := currentSession(c)
	if s == nil {
		httpx.Fail(c, noSession())
	}
	return s
}

// serviceToken signs the gateway service principal for authz step-up calls.
func (g *Gateway) serviceToken(c *gin.Context) (string, bool) {
	tok, err := g.Signer.Sign(principal.Principal{ID: ServiceID, Kind: principal.KindService, RequestID: c.GetString(httpx.RequestIDKey)})
	if err != nil {
		httpx.Fail(c, problem.Internal(err))
		return "", false
	}
	return tok, true
}

// steppedUp sets the step-up ACR and auth time, rotates the session and emits the session event.
func (g *Gateway) steppedUp(c *gin.Context, s *session.Session) bool {
	s.ACR, s.AuthTime = g.Cfg.StepUpACR, time.Now().UTC()
	err := g.Sessions.Rotate(c.Request.Context(), s)
	if errors.Is(err, session.ErrNotFound) { // logged out meanwhile
		httpx.Fail(c, noSession())
		return false
	}
	if err != nil {
		httpx.Fail(c, unavailable("session_unavailable", "session store unavailable", err))
		return false
	}
	g.setSession(c, s)
	g.sessionEvent(c, events.SessionCreated, s.UserID, s.Method, "", true)
	return true
}

// devStepUp steps up a dev login session without second factor (local development only).
func (g *Gateway) devStepUp(c *gin.Context) {
	s := currentSession(c)
	if !g.Cfg.DevLoginEnabled() || s == nil || s.Method != session.MethodDev {
		httpx.Fail(c, problem.NotFound("dev_step_up_disabled", "step-up without second factor needs a dev login session"))
		return
	}
	if g.steppedUp(c, s) {
		c.Redirect(http.StatusFound, g.webURL(SafeRedirect(c.Query("redirect"))))
	}
}

func (g *Gateway) stepUpChallenge(c *gin.Context) {
	s := activeSession(c)
	if s == nil {
		return
	}
	tok, ok := g.serviceToken(c)
	if !ok {
		return
	}
	res, err := g.Authz.StepUpChallenge(c.Request.Context(), connect.NewRequest(&authzv1.StepUpChallengeRequest{
		PrincipalToken: tok, UserId: s.UserID,
	}))
	if err != nil {
		httpx.Fail(c, unavailable("authz_unavailable", "authorization service unavailable", err))
		return
	}
	m := res.Msg
	if !m.GetHasFactors() {
		httpx.Fail(c, notEnrolled())
		return
	}
	out := StepUpChallenge{Methods: []string{}}
	if id := m.GetWebauthnChallengeId(); id != "" {
		out.Methods = append(out.Methods, "webauthn")
		out.WebAuthn = &WebAuthnChallenge{ChallengeID: id, Options: json.RawMessage(m.GetWebauthnOptionsJson())}
	}
	if m.GetTotp() {
		out.Methods = append(out.Methods, "totp")
	}
	c.JSON(http.StatusOK, out)
}

// validate checks the fields required by the proof kind.
func (in StepUpInput) validate() error {
	fields := map[string]string{}
	switch in.Kind {
	case "webauthn":
		if in.ChallengeID == "" {
			fields["challenge_id"] = "required"
		}
		if len(in.Credential) == 0 || bytes.Equal(in.Credential, []byte("null")) {
			fields["credential"] = "required"
		}
	case "totp":
		if in.Code == "" {
			fields["code"] = "required"
		}
	}
	return problem.Invalid(fields)
}

func (g *Gateway) stepUpVerify(c *gin.Context) {
	s := activeSession(c)
	var in StepUpInput
	if s == nil || !httpx.BindJSON(c, &in) {
		return
	}
	if err := in.validate(); err != nil {
		httpx.Fail(c, err)
		return
	}
	tok, ok := g.serviceToken(c)
	if !ok {
		return
	}
	res, err := g.Authz.StepUpVerify(c.Request.Context(), connect.NewRequest(&authzv1.StepUpVerifyRequest{
		PrincipalToken: tok, UserId: s.UserID, Kind: in.Kind, ChallengeId: in.ChallengeID,
		CredentialJson: string(in.Credential), Code: in.Code,
	}))
	switch {
	case connect.CodeOf(err) == connect.CodeResourceExhausted:
		g.sessionEvent(c, events.SessionFailed, s.UserID, s.Method, "step_up_locked", true)
		c.Header("Retry-After", lockRetryAfter)
		httpx.Fail(c, problem.TooManyRequests().WithCode("mfa_locked"))
	case connect.CodeOf(err) == connect.CodeFailedPrecondition:
		httpx.Fail(c, notEnrolled())
	case err != nil:
		httpx.Fail(c, unavailable("authz_unavailable", "authorization service unavailable", err))
	case !res.Msg.GetOk():
		g.sessionEvent(c, events.SessionFailed, s.UserID, s.Method, "step_up_failed", true)
		httpx.Fail(c, problem.Forbidden("second factor verification failed").WithCode("mfa_invalid"))
	case g.steppedUp(c, s):
		c.Status(http.StatusNoContent)
	}
}
