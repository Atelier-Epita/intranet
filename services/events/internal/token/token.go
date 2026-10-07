// Package token manages the per-user calendar feed tokens.
//
// A token is 256 random bits, shown once to its owner; only its SHA-256 hash is stored.
// Each user holds at most one token: issuing a new one revokes the previous one.
package token

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
)

// Token is a stored calendar token; the user ID is the document ID.
type Token struct {
	UserID    string    `bson:"_id" json:"-"`
	Hash      string    `bson:"hash" json:"-"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

// Issued is a freshly issued token with its feed URL (returned once).
type Issued struct {
	Token     string    `json:"token"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

// Service issues, resolves and revokes tokens.
type Service struct {
	Store *store.Store
	// PublicURL is the API base URL used to build feed URLs.
	PublicURL string
	Now       func() time.Time
}

var (
	tokenRe     = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	errNotFound = problem.NotFound("calendar_token_not_found", "no calendar token")
)

// Hash returns the stored form of a token.
func Hash(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:])
}

func resource(userID string) string {
	return arn.New("events", arn.Wildcard, "calendar_token", userID).String()
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// FeedURL returns the feed URL of a token.
func (s *Service) FeedURL(tok string) string {
	return s.PublicURL + "/v1/public/calendar/" + tok + ".ics"
}

// Issue creates or replaces the token of userID.
func (s *Service) Issue(ctx context.Context, userID string) (Issued, error) {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw) // crypto/rand never fails on supported platforms.
	tok := base64.RawURLEncoding.EncodeToString(raw)
	t := Token{UserID: userID, Hash: Hash(tok), CreatedAt: s.now()}
	err := s.Store.Tx(ctx, []audit.Record{store.Record(ctx, "events.calendar_token.issue", resource(userID))},
		func(ctx context.Context) error {
			_, err := s.Store.Tokens.ReplaceOne(ctx, store.ByID(userID), t, options.Replace().SetUpsert(true))
			return err
		})
	if err != nil {
		return Issued{}, problem.Unavailable("token store unavailable").Wrap(err)
	}
	return Issued{Token: tok, URL: s.FeedURL(tok), CreatedAt: t.CreatedAt}, nil
}

// Get returns the token metadata of userID.
func (s *Service) Get(ctx context.Context, userID string) (Token, error) {
	t, found, err := store.Get[Token](ctx, s.Store.Tokens, store.ByID(userID))
	switch {
	case err != nil:
		return t, problem.Unavailable("token store unavailable").Wrap(err)
	case !found:
		return t, errNotFound
	}
	return t, nil
}

// Revoke deletes the token of userID.
func (s *Service) Revoke(ctx context.Context, userID string) error {
	err := s.Store.Tx(ctx, []audit.Record{store.Record(ctx, "events.calendar_token.revoke", resource(userID))},
		func(ctx context.Context) error {
			res, err := s.Store.Tokens.DeleteOne(ctx, store.ByID(userID))
			if err != nil {
				return err
			}
			if res.DeletedCount == 0 {
				return errNotFound
			}
			return nil
		})
	switch {
	case errors.Is(err, errNotFound):
		return errNotFound
	case err != nil:
		return problem.Unavailable("token store unavailable").Wrap(err)
	}
	return nil
}

// Resolve returns the owner of a raw token, or a not found problem.
func (s *Service) Resolve(ctx context.Context, tok string) (string, error) {
	if !tokenRe.MatchString(tok) {
		return "", errNotFound
	}
	t, found, err := store.Get[Token](ctx, s.Store.Tokens, bson.D{{Key: "hash", Value: Hash(tok)}})
	switch {
	case err != nil:
		return "", problem.Unavailable("token store unavailable").Wrap(err)
	case !found:
		return "", errNotFound
	}
	return t.UserID, nil
}

// Erase revokes the token of userID if any (member erasure); it is idempotent.
func (s *Service) Erase(ctx context.Context, userID string) error {
	if err := s.Revoke(ctx, userID); err != nil && !errors.Is(err, errNotFound) {
		return err
	}
	return nil
}
