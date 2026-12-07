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
	p, ok := s.Providers.Get(in.Provider)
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
	if len(fields) > 0 {
		return nil, problem.Validation(fields)
	}
	return p, nil
}

func newState(id string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return id + "." + base64.RawURLEncoding.EncodeToString(b), nil
}

func hashState(state string) string {
	h := sha256.Sum256([]byte(state))
	return hex.EncodeToString(h[:])
}

// Create starts a connection: token providers are active at once, redirect providers stay pending
// until the callback. The state embeds the connection ID ("<id>.<random>") so the web callback page
// can find the connection.
func (s *Service) Create(ctx context.Context, in Input) (Connection, error) {
	p, err := s.validate(&in)
	if err != nil {
		return Connection{}, err
	}
	now := s.now()
	c := Connection{ID: ids.New(), SiteID: in.SiteID, Provider: p.Name(), Name: in.Name, Institution: in.Institution,
		CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now, UpdatedAt: now}
	state, err := newState(c.ID)
	if err != nil {
		return c, problem.Internal(err)
	}
	start := provider.Start{ConnectionID: c.ID, State: state, RedirectURL: s.Settings.RedirectURL, Token: in.Token,
		ValidUntil: now.Add(s.Settings.ConsentDuration)}
	if in.Institution != nil {
		start.Institution = *in.Institution
	}
	started, err := p.Start(ctx, start)
	if err != nil {
		return c, providerErr(err)
	}
	if started.Session != nil {
		if err := s.activate(ctx, &c, *started.Session); err != nil {
			return c, err
		}
	} else {
		exp := now.Add(s.Settings.StateTTL)
		c.Status, c.AuthURL, c.StateHash, c.StateExpiresAt = StatusPending, started.AuthURL, hashState(state), &exp
	}
	if err := s.saveConn(ctx, c, true, EventCreated, "bank.connection.create"); err != nil {
		_ = s.Keys.Shred(context.WithoutCancel(ctx), c.ID)
		return c, err
	}
	return c, nil
}

// activate seals the session secret and marks c active.
func (s *Service) activate(ctx context.Context, c *Connection, sess provider.Session) error {
	sealed, err := s.Keys.SealString(ctx, c.ID, sess.Secret)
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
	p, ok := s.Providers.Get(c.Provider)
	if !ok {
		return c, problem.Conflict("provider_disabled", "the provider of this connection is disabled")
	}
	state, err := newState(c.ID)
	if err != nil {
		return c, problem.Internal(err)
	}
	now := s.now()
	started, err := p.Start(ctx, provider.Start{ConnectionID: c.ID, State: state, RedirectURL: s.Settings.RedirectURL,
		Institution: *c.Institution, ValidUntil: now.Add(s.Settings.ConsentDuration)})
	if err != nil {
		return c, providerErr(err)
	}
	exp := now.Add(s.Settings.StateTTL)
	c.AuthURL, c.StateHash, c.StateExpiresAt, c.UpdatedAt = started.AuthURL, hashState(state), &exp, now
	return c, s.saveConn(ctx, c, false, "", "bank.connection.reconnect")
}

// Callback completes a pending consent flow (creation or reconnection) after checking the state.
func (s *Service) Callback(ctx context.Context, c Connection, code, state string) (Connection, error) {
	if c.StateHash == "" {
		return c, problem.Conflict("not_pending", "the connection is not waiting for a consent")
	}
	ok := subtle.ConstantTimeCompare([]byte(hashState(state)), []byte(c.StateHash)) == 1
	if !ok || c.StateExpiresAt == nil || s.now().After(*c.StateExpiresAt) {
		return c, problem.BadRequest("invalid_state", "the consent state is invalid or expired")
	}
	p, found := s.Providers.Get(c.Provider)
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
	c.UpdatedAt = s.now()
	if err := s.saveConn(ctx, c, false, EventAuthorized, "bank.connection.authorize"); err != nil {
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
	if p, ok := s.Providers.Get(c.Provider); ok && c.Secret != "" {
		if sess, err := s.session(ctx, c); err == nil {
			if err := p.Revoke(ctx, sess); err != nil {
				s.Log.WarnContext(ctx, "provider session not revoked", "connection", c.ID, "err", err)
			}
		}
	}
	if err := s.Keys.Shred(ctx, c.ID); err != nil {
		return unavailable(err)
	}
	now := s.now()
	c.Status, c.DeletedAt, c.UpdatedAt = StatusDeleted, &now, now
	c.Secret, c.AuthURL, c.StateHash, c.StateExpiresAt = "", "", "", nil
	return s.saveConn(ctx, c, false, EventDeleted, "bank.connection.delete", func(ctx context.Context) error {
		_, err := s.Store.Accounts.UpdateMany(ctx, bson.D{{Key: "connection_id", Value: c.ID}},
			bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: AccountDisconnected}, {Key: "updated_at", Value: now}}}})
		return err
	})
}
