// Package link creates and resolves short links: random URL-safe base64 IDs pointing to an intranet
// path, kept for a fixed lifetime renewed whenever the same path is shared again.
package link

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/store"
)

// Audit actions.
const (
	ActionCreate = "shortlinks.link.create"
	ActionRenew  = "shortlinks.link.renew"
)

// attemptsPerLength is how many colliding IDs of one length are drawn before the length grows.
const attemptsPerLength = 4

// MaxLength bounds the ID length (132 random bits).
const MaxLength = 22

// ErrNotFound is returned for an unknown or expired link.
var ErrNotFound = problem.NotFound("link_not_found", "short link not found or expired")

// errNoReuse aborts the reuse transaction when no live link has the path.
var errNoReuse = errors.New("link: nothing to reuse")

// Link is a short link.
type Link struct {
	ID        string    `json:"id" bson:"_id"`
	Path      string    `json:"path" bson:"path"`
	PathHash  string    `json:"-" bson:"path_hash"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	ExpiresAt time.Time `json:"expires_at" bson:"expires_at"`
	// URL is the shareable address, <public web URL>/s/<id>.
	URL string `json:"url" bson:"-"`
}

// ARN returns the link's resource identifier.
func ARN(id string) arn.ARN { return arn.New(store.Service, arn.Wildcard, "link", id) }

// Service creates and resolves links.
type Service struct {
	Store *store.Store
	// PublicWebURL is the web origin of the shareable URL.
	PublicWebURL string
	TTL          time.Duration
	// MinLength is the length of a new ID.
	MinLength int
	// Rand is the ID entropy source (crypto/rand by default).
	Rand  io.Reader
	Clock clock.Func
}

func (s *Service) rand() io.Reader {
	if s.Rand != nil {
		return s.Rand
	}
	return rand.Reader
}

func (s *Service) view(l Link) Link {
	l.URL = strings.TrimRight(s.PublicWebURL, "/") + "/s/" + l.ID
	return l
}

func hashPath(p string) string {
	h := sha256.Sum256([]byte(p))
	return hex.EncodeToString(h[:])
}

// Create returns a link to rawPath. A live link to the same path is reused and its lifetime
// renewed, so sharing a page twice gives the same short URL.
func (s *Service) Create(ctx context.Context, rawPath string) (Link, error) {
	p, err := NormalizePath(rawPath)
	if err != nil {
		return Link{}, err
	}
	now := s.Clock.Now()
	l, reused, err := s.renew(ctx, p, now)
	if err != nil || reused {
		return s.view(l), err
	}
	l, err = s.insert(ctx, p, now)
	return s.view(l), err
}

// renew extends the lifetime of the live link to p, if any.
func (s *Service) renew(ctx context.Context, p string, now time.Time) (Link, bool, error) {
	var l Link
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		var eff docstore.Effects
		filter := bson.D{{Key: "path_hash", Value: hashPath(p)}, {Key: "path", Value: p}, {Key: "expires_at", Value: bson.D{{Key: "$gt", Value: now}}}}
		update := bson.D{{Key: "$set", Value: bson.D{{Key: "expires_at", Value: now.Add(s.TTL)}}}}
		opts := options.FindOneAndUpdate().SetReturnDocument(options.After).SetSort(bson.D{{Key: "expires_at", Value: -1}})
		err := s.Store.Links.FindOneAndUpdate(ctx, filter, update, opts).Decode(&l)
		switch {
		case mongox.IsNotFound(err):
			return eff, errNoReuse
		case err != nil:
			return eff, fmt.Errorf("link: renew: %w", err)
		}
		eff.Audit = []audit.Record{s.Store.Record(ctx, ActionRenew, ARN(l.ID).String())}
		return eff, nil
	})
	if errors.Is(err, errNoReuse) {
		return Link{}, false, nil
	}
	return l, err == nil, err
}

// insert stores a link under the shortest free random ID: each colliding draw is retried, and the
// length grows by one character after attemptsPerLength collisions. An expired ID not yet purged
// by the TTL index counts as free and is taken over.
func (s *Service) insert(ctx context.Context, p string, now time.Time) (Link, error) {
	for n := max(s.MinLength, 1); n <= MaxLength; n++ {
		for range attemptsPerLength {
			id, err := newID(s.rand(), n)
			if err != nil {
				return Link{}, problem.Internal(err)
			}
			l := Link{ID: id, Path: p, PathHash: hashPath(p), CreatedAt: now, ExpiresAt: now.Add(s.TTL)}
			recs := []audit.Record{s.Store.Record(ctx, ActionCreate, ARN(id).String())}
			err = s.Store.Tx(ctx, recs, func(ctx context.Context) error {
				filter := append(mongox.ByID(id), bson.E{Key: "expires_at", Value: bson.D{{Key: "$lte", Value: now}}})
				_, err := s.Store.Links.ReplaceOne(ctx, filter, l, options.Replace().SetUpsert(true))
				return err
			})
			switch {
			case err == nil:
				return l, nil
			case !mongox.IsDuplicate(err):
				return Link{}, fmt.Errorf("link: insert: %w", err)
			}
		}
	}
	return Link{}, problem.Unavailable("no free short link id")
}

// Get resolves a live link.
func (s *Service) Get(ctx context.Context, id string) (Link, error) {
	if !ValidID(id) {
		return Link{}, ErrNotFound
	}
	filter := append(mongox.ByID(id), bson.E{Key: "expires_at", Value: bson.D{{Key: "$gt", Value: s.Clock.Now()}}})
	l, found, err := mongox.Get[Link](ctx, s.Store.Links, filter)
	switch {
	case err != nil:
		return Link{}, err
	case !found:
		return Link{}, ErrNotFound
	}
	return s.view(l), nil
}
