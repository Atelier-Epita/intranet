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

// maxLength bounds the ID length (132 random bits).
const maxLength = 22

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
	Rand io.Reader
	// Now is the clock (time.Now by default).
	Now func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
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
	now := s.now()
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
	err := s.Store.Tx(ctx, func(ctx context.Context) ([]audit.Record, error) {
		filter := bson.D{{Key: "path_hash", Value: hashPath(p)}, {Key: "path", Value: p}, {Key: "expires_at", Value: bson.D{{Key: "$gt", Value: now}}}}
		update := bson.D{{Key: "$set", Value: bson.D{{Key: "expires_at", Value: now.Add(s.TTL)}}}}
		opts := options.FindOneAndUpdate().SetReturnDocument(options.After).SetSort(bson.D{{Key: "expires_at", Value: -1}})
		err := s.Store.Links.FindOneAndUpdate(ctx, filter, update, opts).Decode(&l)
		switch {
		case mongox.IsNotFound(err):
			return nil, errNoReuse
		case err != nil:
			return nil, fmt.Errorf("link: renew: %w", err)
		}
		return []audit.Record{audit.New(ctx, store.Service, ActionRenew, ARN(l.ID).String(), audit.Success)}, nil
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
	for n := max(s.MinLength, 1); n <= maxLength; n++ {
		for range attemptsPerLength {
			id, err := newID(s.rand(), n)
			if err != nil {
				return Link{}, problem.Internal(err)
			}
			l := Link{ID: id, Path: p, PathHash: hashPath(p), CreatedAt: now, ExpiresAt: now.Add(s.TTL)}
			err = s.Store.Tx(ctx, func(ctx context.Context) ([]audit.Record, error) {
				filter := bson.D{{Key: "_id", Value: id}, {Key: "expires_at", Value: bson.D{{Key: "$lte", Value: now}}}}
				if _, err := s.Store.Links.ReplaceOne(ctx, filter, l, options.Replace().SetUpsert(true)); err != nil {
					return nil, err
				}
				return []audit.Record{audit.New(ctx, store.Service, ActionCreate, ARN(id).String(), audit.Success)}, nil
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
	var l Link
	filter := bson.D{{Key: "_id", Value: id}, {Key: "expires_at", Value: bson.D{{Key: "$gt", Value: s.now()}}}}
	err := mongox.Primary(s.Store.Links).FindOne(ctx, filter).Decode(&l)
	switch {
	case mongox.IsNotFound(err):
		return Link{}, ErrNotFound
	case err != nil:
		return Link{}, fmt.Errorf("link: get: %w", err)
	}
	return s.view(l), nil
}
