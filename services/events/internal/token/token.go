// Package token manages the per-user calendar feed tokens.
//
// A token is 256 random bits, shown once to its owner; only its SHA-256 hash is stored.
// Each user holds at most one token: issuing a new one revokes the previous one. The token of a
// soft-deleted member is suspended, not revoked: it works again when the member is restored.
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
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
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
	Clock     clock.Func
}

var (
	tokenRe     = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	errNotFound = problem.NotFound("calendar_token_not_found", "no calendar token")
)

func unavailable(err error) error { return problem.Unavailable("token store unavailable").Wrap(err) }

// Hash returns the stored form of a token.
func Hash(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:])
}

// suspendedID is the ID of the marker suspending the token of userID, present or future. It is also the
// hash of the marker (hashes are unique), which no token can have.
func suspendedID(userID string) string { return "suspended:" + userID }

func resource(userID string) string {
	return arn.New("events", arn.Wildcard, "calendar_token", userID).String()
}

// Issue creates or replaces the token of userID.
func (s *Service) Issue(ctx context.Context, userID string) (Issued, error) {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw) // crypto/rand never fails on supported platforms.
	tok := base64.RawURLEncoding.EncodeToString(raw)
	t := Token{UserID: userID, Hash: Hash(tok), CreatedAt: s.Clock.Now()}
	err := s.Store.Tx(ctx, []audit.Record{s.Store.Record(ctx, "events.calendar_token.issue", resource(userID))},
		func(ctx context.Context) error {
			_, err := s.Store.Tokens.ReplaceOne(ctx, mongox.ByID(userID), t, options.Replace().SetUpsert(true))
			return err
		})
	if err != nil {
		return Issued{}, unavailable(err)
	}
	return Issued{Token: tok, URL: s.PublicURL + "/v1/public/calendar/" + tok + ".ics", CreatedAt: t.CreatedAt}, nil
}

// Get returns the token metadata of userID.
func (s *Service) Get(ctx context.Context, userID string) (Token, error) {
	t, found, err := mongox.Get[Token](ctx, s.Store.Tokens, mongox.ByID(userID))
	switch {
	case err != nil:
		return t, unavailable(err)
	case !found:
		return t, errNotFound
	}
	return t, nil
}

// Revoke deletes the token of userID.
func (s *Service) Revoke(ctx context.Context, userID string) error {
	err := s.Store.Tx(ctx, []audit.Record{s.Store.Record(ctx, "events.calendar_token.revoke", resource(userID))},
		func(ctx context.Context) error {
			res, err := s.Store.Tokens.DeleteOne(ctx, mongox.ByID(userID))
			if err == nil && res.DeletedCount == 0 {
				return errNotFound
			}
			return err
		})
	switch {
	case errors.Is(err, errNotFound):
		return errNotFound
	case err != nil:
		return unavailable(err)
	}
	return nil
}

// Resolve returns the owner of a raw token, or a not found problem.
func (s *Service) Resolve(ctx context.Context, tok string) (string, error) {
	if !tokenRe.MatchString(tok) {
		return "", errNotFound
	}
	t, found, err := mongox.Get[Token](ctx, s.Store.Tokens, bson.D{{Key: "hash", Value: Hash(tok)}})
	switch {
	case err != nil:
		return "", unavailable(err)
	case !found:
		return "", errNotFound
	}
	_, suspended, err := mongox.Get[Token](ctx, s.Store.Tokens, mongox.ByID(suspendedID(t.UserID)))
	switch {
	case err != nil:
		return "", unavailable(err)
	case suspended:
		return "", errNotFound
	}
	return t.UserID, nil
}

// Suspend refuses the token of userID, present or future, until Resume (member deletion); it is idempotent.
func (s *Service) Suspend(ctx context.Context, userID string) error {
	id := suspendedID(userID)
	return s.mark(ctx, "suspend", userID, func(ctx context.Context) error {
		_, err := s.Store.Tokens.ReplaceOne(ctx, mongox.ByID(id), Token{UserID: id, Hash: id, CreatedAt: s.Clock.Now()},
			options.Replace().SetUpsert(true))
		return err
	})
}

// Resume reverts Suspend (member restoration); it is idempotent.
func (s *Service) Resume(ctx context.Context, userID string) error {
	return s.mark(ctx, "resume", userID, func(ctx context.Context) error { return s.unmark(ctx, userID) })
}

func (s *Service) unmark(ctx context.Context, userID string) error {
	_, err := s.Store.Tokens.DeleteOne(ctx, mongox.ByID(suspendedID(userID)))
	return err
}

func (s *Service) mark(ctx context.Context, action, userID string, fn func(ctx context.Context) error) error {
	recs := []audit.Record{s.Store.Record(ctx, "events.calendar_token."+action, resource(userID))}
	if err := s.Store.Tx(ctx, recs, fn); err != nil {
		return unavailable(err)
	}
	return nil
}

// Erase revokes the token of userID if any, then forgets its suspension (member erasure); it is idempotent.
func (s *Service) Erase(ctx context.Context, userID string) error {
	if err := s.Revoke(ctx, userID); err != nil && !errors.Is(err, errNotFound) {
		return err
	}
	if err := s.unmark(ctx, userID); err != nil {
		return unavailable(err)
	}
	return nil
}
