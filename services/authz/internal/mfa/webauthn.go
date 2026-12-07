package mfa

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// user adapts a user and its security keys to webauthn.User. The handle is the Keycloak ID; no
// name or e-mail is known here, so the authenticator shows the factor name.
type user struct {
	id, name string
	creds    []webauthn.Credential
}

func (u user) WebAuthnID() []byte                         { return []byte(u.id) }
func (u user) WebAuthnName() string                       { return u.name }
func (u user) WebAuthnDisplayName() string                { return u.name }
func (u user) WebAuthnCredentials() []webauthn.Credential { return u.creds }

// credentials decodes the WebAuthn credentials of factors.
func credentials(factors []model.Factor) ([]webauthn.Credential, error) {
	var out []webauthn.Credential
	for _, f := range factors {
		if f.Kind != model.FactorWebAuthn {
			continue
		}
		var c webauthn.Credential
		if err := json.Unmarshal([]byte(f.Credential), &c); err != nil {
			return nil, fmt.Errorf("mfa: decode credential %s: %w", f.ID, err)
		}
		out = append(out, c)
	}
	return out, nil
}

func credentialID(id []byte) string { return base64.RawURLEncoding.EncodeToString(id) }

// saveCeremony stores a ceremony session and returns its ID.
func (s *Service) saveCeremony(ctx context.Context, userID, purpose, name string, sess *webauthn.SessionData) (string, error) {
	raw, err := json.Marshal(sess)
	if err != nil {
		return "", err
	}
	c := model.Ceremony{ID: ids.New(), UserID: userID, Purpose: purpose, Name: name, Session: string(raw), ExpiresAt: s.now().Add(CeremonyTTL)}
	return c.ID, s.st.InsertCeremony(ctx, c)
}

// takeCeremony consumes a live ceremony and decodes its session.
func (s *Service) takeCeremony(ctx context.Context, userID, id, purpose string) (model.Ceremony, webauthn.SessionData, bool, error) {
	var sess webauthn.SessionData
	c, found, err := s.st.TakeCeremony(ctx, id, userID, purpose, s.now())
	if err != nil || !found {
		return c, sess, false, err
	}
	err = json.Unmarshal([]byte(c.Session), &sess)
	return c, sess, err == nil, err
}

// BeginWebAuthn starts the registration of a security key and returns the ceremony ID with the
// PublicKeyCredentialCreationOptions for navigator.credentials.create.
func (s *Service) BeginWebAuthn(ctx context.Context, userID, name string) (string, protocol.PublicKeyCredentialCreationOptions, error) {
	var none protocol.PublicKeyCredentialCreationOptions
	if err := s.checkName(ctx, userID, &name); err != nil {
		return "", none, err
	}
	factors, err := s.st.FindFactors(ctx, userID)
	if err != nil {
		return "", none, problem.Internal(err)
	}
	creds, err := credentials(factors)
	if err != nil {
		return "", none, problem.Internal(err)
	}
	creation, sess, err := s.wa.BeginRegistration(user{id: userID, name: name, creds: creds},
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{UserVerification: protocol.VerificationPreferred}),
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementPreferred),
		webauthn.WithExclusions(webauthn.Credentials(creds).CredentialDescriptors()))
	if err != nil {
		return "", none, problem.Internal(err)
	}
	id, err := s.saveCeremony(ctx, userID, model.CeremonyRegister, name, sess)
	if err != nil {
		return "", none, problem.Internal(err)
	}
	return id, creation.Response, nil
}

// FinishWebAuthn verifies the browser RegistrationResponseJSON and stores the security key.
func (s *Service) FinishWebAuthn(ctx context.Context, userID, challengeID string, response []byte) (model.Factor, error) {
	c, sess, found, err := s.takeCeremony(ctx, userID, challengeID, model.CeremonyRegister)
	switch {
	case err != nil:
		return model.Factor{}, problem.Internal(err)
	case !found:
		return model.Factor{}, problem.NotFound("mfa_challenge_not_found", "registration expired or unknown, start again")
	}
	invalid := problem.Validation(map[string]string{"credential": "invalid"})
	parsed, err := protocol.ParseCredentialCreationResponseBytes(response)
	if err != nil {
		return model.Factor{}, invalid.Wrap(err)
	}
	cred, err := s.wa.CreateCredential(user{id: userID, name: c.Name}, sess, parsed)
	if err != nil {
		return model.Factor{}, invalid.Wrap(err)
	}
	raw, err := json.Marshal(cred)
	if err != nil {
		return model.Factor{}, problem.Internal(err)
	}
	f := model.Factor{ID: ids.New(), UserID: userID, Kind: model.FactorWebAuthn, Name: c.Name, CreatedAt: s.now(),
		CredentialID: credentialID(cred.ID), Credential: string(raw)}
	err = s.st.Audited(ctx, func(ctx context.Context) error { return s.st.InsertFactor(ctx, f) },
		record(ctx, "create", userID, f.ID, f.Kind, audit.Success))
	switch {
	case mongox.IsDuplicate(err):
		return f, problem.Conflict("mfa_factor_exists", "this security key is already registered")
	case err != nil:
		return f, problem.Internal(err)
	}
	return f, nil
}
