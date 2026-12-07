package rpc

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/mfa"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// StepUpIssuer is the only service principal allowed to run step-up verifications.
const StepUpIssuer = "gateway"

// StepUpper runs step-up challenges and verifications (mfa.Service).
type StepUpper interface {
	Challenge(ctx context.Context, userID string) (mfa.Challenge, error)
	Verify(ctx context.Context, userID string, p mfa.Proof) error
}

// gateway authenticates the gateway service principal and returns a context acting as it.
func (h *Handler) gateway(ctx context.Context, token, userID string) (context.Context, error) {
	p, ctx, err := h.principal(ctx, token)
	if err != nil {
		return ctx, err
	}
	if p.Kind != principal.KindService || p.ID != StepUpIssuer {
		return ctx, connect.NewError(connect.CodePermissionDenied, errors.New("gateway principal required"))
	}
	if userID == "" {
		return ctx, connect.NewError(connect.CodeInvalidArgument, errors.New("user_id is required"))
	}
	return ctx, nil
}

// StepUpChallenge implements AuthzService.StepUpChallenge (gateway only).
func (h *Handler) StepUpChallenge(ctx context.Context, req *connect.Request[authzv1.StepUpChallengeRequest]) (*connect.Response[authzv1.StepUpChallengeResponse], error) {
	ctx, err := h.gateway(ctx, req.Msg.GetPrincipalToken(), req.Msg.GetUserId())
	if err != nil {
		return nil, err
	}
	c, err := h.MFA.Challenge(ctx, req.Msg.GetUserId())
	if err != nil {
		return nil, unavailable(err)
	}
	return connect.NewResponse(&authzv1.StepUpChallengeResponse{
		HasFactors: c.HasFactors, Totp: c.TOTP, WebauthnChallengeId: c.WebAuthnID, WebauthnOptionsJson: string(c.WebAuthnOptions),
	}), nil
}

// StepUpVerify implements AuthzService.StepUpVerify (gateway only).
func (h *Handler) StepUpVerify(ctx context.Context, req *connect.Request[authzv1.StepUpVerifyRequest]) (*connect.Response[authzv1.StepUpVerifyResponse], error) {
	m := req.Msg
	ctx, err := h.gateway(ctx, m.GetPrincipalToken(), m.GetUserId())
	if err != nil {
		return nil, err
	}
	err = h.MFA.Verify(ctx, m.GetUserId(), mfa.Proof{
		Kind: model.FactorKind(m.GetKind()), ChallengeID: m.GetChallengeId(), Credential: []byte(m.GetCredentialJson()), Code: m.GetCode(),
	})
	switch {
	case err == nil:
		return connect.NewResponse(&authzv1.StepUpVerifyResponse{Ok: true}), nil
	case errors.Is(err, mfa.ErrInvalid):
		return connect.NewResponse(&authzv1.StepUpVerifyResponse{}), nil
	case errors.Is(err, mfa.ErrLocked):
		return nil, connect.NewError(connect.CodeResourceExhausted, err)
	case errors.Is(err, mfa.ErrNotEnrolled):
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, mfa.ErrKind):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	return nil, unavailable(err)
}
