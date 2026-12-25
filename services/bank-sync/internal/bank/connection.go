package bank

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

// Input creates a connection.
type Input struct {
	SiteID   string `json:"site_id"`
	Provider string `json:"provider"`
	Name     string `json:"name"`
	// Token is the API token of token providers (Wise); never stored in clear.
	Token       string                `json:"token"`
	Institution *provider.Institution `json:"institution"`
}

var siteRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

func (s *Service) validate(in *Input) (provider.Provider, error) {
	in.Name = strings.TrimSpace(in.Name)
	fields := map[string]string{}
	if !siteRe.MatchString(in.SiteID) {
		fields["site_id"] = "invalid"
	}
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 100 {
		fields["name"] = "required, at most 100 characters"
	}
	p, ok := s.Providers[in.Provider]
	if !ok {
		fields["provider"] = "unknown or disabled provider"
	}
	if in.Institution != nil {
		in.Institution.Name = strings.TrimSpace(in.Institution.Name)
		in.Institution.Country = strings.ToUpper(strings.TrimSpace(in.Institution.Country))
		if in.Institution.Name == "" || len(in.Institution.Country) != 2 {
			fields["institution"] = "name and 2-letter country required"
		}
	}
	return p, problem.Invalid(fields)
}

func hashState(state string) string {
	h := sha256.Sum256([]byte(state))
	return hex.EncodeToString(h[:])
}

// start begins a consent for c. Token providers return a session at once; for the others c waits
// for the callback. The state embeds the connection ID ("<id>.<random>") so the web callback page
// can find the connection.
func (s *Service) start(ctx context.Context, p provider.Provider, c *Connection, token string) (*provider.Session, error) {
	random := make([]byte, 32)
	_, _ = rand.Read(random) // never fails
	state, now := c.ID+"."+base64.RawURLEncoding.EncodeToString(random), s.Clock.Now()
	in := provider.Start{ConnectionID: c.ID, State: state, RedirectURL: s.Settings.RedirectURL, Token: token,
		ValidUntil: now.Add(s.Settings.ConsentDuration)}
	if c.Institution != nil {
		in.Institution = *c.Institution
	}
	started, err := p.Start(ctx, in)
	if err != nil {
		return nil, providerErr(err)
	}
	if started.Session == nil {
		c.AuthURL, c.StateHash, c.StateExpiresAt = started.AuthURL, hashState(state), new(now.Add(s.Settings.StateTTL))
	}
	return started.Session, nil
}

// Create starts a connection: token providers are active at once, redirect providers stay pending
// until the callback.
func (s *Service) Create(ctx context.Context, in Input) (Connection, error) {
	p, err := s.validate(&in)
	if err != nil {
		return Connection{}, err
	}
	now := s.Clock.Now()
	c := Connection{ID: ids.New(), SiteID: in.SiteID, Provider: p.Name(), Name: in.Name, Institution: in.Institution,
		Status: StatusPending, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now, UpdatedAt: now}
	sess, err := s.start(ctx, p, &c, in.Token)
	if err == nil && sess != nil {
		err = s.activate(ctx, &c, *sess)
	}
	if err != nil {
		return c, err
	}
	err = s.save(ctx, c, EventCreated, "bank.connection.create", func(ctx context.Context) error {
		_, err := s.Store.Connections.InsertOne(ctx, c)
		return err
	})
	if err != nil {
		_ = s.Keys.Shred(context.WithoutCancel(ctx), c.ID)
	}
	return c, err
}

// secretField names the credential of a connection in the keyring.
const secretField = "secret"

// activate seals the session secret and marks c active.
func (s *Service) activate(ctx context.Context, c *Connection, sess provider.Session) error {
	sealed, err := s.Keys.SealField(ctx, c.ID, secretField, sess.Secret)
	if err != nil {
		return unavailable(err)
	}
	c.Secret, c.Status, c.ExpiresAt = sealed, StatusActive, sess.ExpiresAt
	c.AuthURL, c.StateHash, c.StateExpiresAt, c.ExpiringNotifiedAt, c.LastSyncError = "", "", nil, nil, ""
	return nil
}

// Reconnect starts a new consent for a redirect connection whose consent expired, was rejected or
// is about to end. The current session keeps serving until the callback replaces it; accounts and
// their history are kept.
func (s *Service) Reconnect(ctx context.Context, c Connection) (Connection, error) {
	if c.Institution == nil {
		return c, problem.Conflict("not_renewable", "only bank consent connections can be reconnected")
	}
	p, ok := s.Providers[c.Provider]
	if !ok {
		return c, problem.Conflict("provider_disabled", "the provider of this connection is disabled")
	}
	if _, err := s.start(ctx, p, &c, ""); err != nil {
		return c, err
	}
	c.UpdatedAt = s.Clock.Now()
	return c, s.save(ctx, c, "", "bank.connection.reconnect", func(ctx context.Context) error { return s.replace(ctx, c) })
}

// Callback completes a pending consent flow (creation or reconnection) after checking the state.
func (s *Service) Callback(ctx context.Context, c Connection, code, state string) (Connection, error) {
	if c.StateHash == "" {
		return c, problem.Conflict("not_pending", "the connection is not waiting for a consent")
	}
	ok := subtle.ConstantTimeCompare([]byte(hashState(state)), []byte(c.StateHash)) == 1
	if !ok || c.StateExpiresAt == nil || s.Clock.Now().After(*c.StateExpiresAt) {
		return c, problem.BadRequest("invalid_state", "the consent state is invalid or expired")
	}
	p, found := s.Providers[c.Provider]
	if !found {
		return c, problem.Conflict("provider_disabled", "the provider of this connection is disabled")
	}
	sess, err := p.Complete(ctx, code)
	if err != nil {
		return c, providerErr(err)
	}
	old, oldErr := provider.Session{}, errors.New("no previous session")
	if c.Secret != "" {
		old, oldErr = s.session(ctx, c)
	}
	if err := s.activate(ctx, &c, sess); err != nil {
		return c, err
	}
	c.UpdatedAt = s.Clock.Now()
	err = s.save(ctx, c, EventAuthorized, "bank.connection.authorize", func(ctx context.Context) error { return s.replace(ctx, c) })
	if err != nil {
		if oldErr != nil {
			_ = s.Keys.Shred(context.WithoutCancel(ctx), c.ID)
		}
		return c, err
	}
	if oldErr == nil && old.Secret != sess.Secret {
		if err := p.Revoke(ctx, old); err != nil {
			s.Log.WarnContext(ctx, "replaced session not revoked", "connection", c.ID, "err", err)
		}
	}
	return c, nil
}

// Delete revokes the provider session (best effort), crypto-shreds the credential and soft-deletes
// the connection; its accounts are kept as disconnected with their transactions.
func (s *Service) Delete(ctx context.Context, c Connection) error {
	if p, ok := s.Providers[c.Provider]; ok && c.Secret != "" {
		if sess, err := s.session(ctx, c); err == nil {
			if err := p.Revoke(ctx, sess); err != nil {
				s.Log.WarnContext(ctx, "provider session not revoked", "connection", c.ID, "err", err)
			}
		}
	}
	if err := s.Keys.Shred(ctx, c.ID); err != nil {
		return unavailable(err)
	}
	now := s.Clock.Now()
	c.Status, c.DeletedAt, c.UpdatedAt = StatusDeleted, &now, now
	c.Secret, c.AuthURL, c.StateHash, c.StateExpiresAt = "", "", "", nil
	return s.save(ctx, c, EventDeleted, "bank.connection.delete", func(ctx context.Context) error {
		if err := s.replace(ctx, c); err != nil {
			return err
		}
		_, err := s.Store.Accounts.UpdateMany(ctx, bson.D{{Key: "connection_id", Value: c.ID}},
			bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: AccountDisconnected}, {Key: "updated_at", Value: now}}}})
		return err
	})
}
