package item

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/sites"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Service handles item commands and queries.
type Service struct {
	Store      *store.Store
	Locations  *location.Service
	Sites      *sites.Service
	PurgeDelay time.Duration
	// PublicURL is the base of QR code URLs ("https://atelier-maker.fr").
	PublicURL string
	Log       *slog.Logger
	Clock     clock.Func
	// Codes generates short codes (tests); nil uses NewCode.
	Codes func() string
}

var (
	errNotFound   = problem.NotFound("item_not_found", "item not found")
	errDeleted    = problem.Conflict("item_deleted", "item is deleted")
	errConcurrent = problem.Conflict("concurrent_modification", "item was modified concurrently, retry")
	errVersion    = problem.Conflict("version_mismatch", "item version does not match")
)

// unavailable converts a store error (nil stays nil).
func unavailable(err error) error {
	if err == nil {
		return nil
	}
	return problem.Unavailable("item store unavailable").Wrap(err)
}

// Load returns the item state or a not found problem.
func (s *Service) Load(ctx context.Context, id string) (Item, error) {
	return store.Load[Item](ctx, s.Store.Items, mongox.ByID(id), errNotFound, unavailable)
}

// loadLive loads an item that is not deleted.
func (s *Service) loadLive(ctx context.Context, id string) (Item, error) {
	it, err := s.Load(ctx, id)
	if err == nil && it.DeletedAt != nil {
		return it, errDeleted
	}
	return it, err
}

// save commits events and the new state against the version of it, then updates that version. A bare
// action is prefixed with "inventory.item.".
func (s *Service) save(ctx context.Context, it *Item, action string, changes ...eventstore.Change) error {
	it.UpdatedAt = s.Clock.Now()
	it.SearchTerms = text.Terms(it.Name, it.Brand, it.Model, it.Serial, it.ShortCode, strings.Join(it.Tags, " "))
	it.Tags, it.Photos = nonNil(it.Tags), nonNil(it.Photos)
	it.RequiredTrainingTypeIDs = nonNil(it.RequiredTrainingTypeIDs)
	if !strings.Contains(action, ".") {
		action = "inventory.item." + action
	}
	rec := s.Store.Record(ctx, action, it.ARN().String())
	if parents := it.Parents(); len(parents) > 1 {
		rec = rec.WithRef("project", parents[1].String())
	}
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: "item", AggregateID: it.ID, Site: it.SiteID, ExpectedVersion: it.Version, Changes: changes,
		State: it, StateColl: s.Store.Items, Audit: []audit.Record{rec},
	})
	if errors.Is(err, eventstore.ErrConcurrency) {
		return errConcurrent
	}
	if err != nil {
		return unavailable(err)
	}
	it.Version = v
	return nil
}

// retry runs fn again (up to 3 times) when it reports a concurrent modification.
func retry[T any](fn func() (T, error)) (v T, err error) {
	for range 3 {
		if v, err = fn(); !errors.Is(err, errConcurrent) {
			return v, err
		}
	}
	return v, err
}

// location resolves a location of site; an empty ID means "no location".
func (s *Service) location(ctx context.Context, site, id string) (location.Location, error) {
	if id == "" {
		return location.Location{}, nil
	}
	l, err := s.Locations.Get(ctx, id)
	if err != nil && problem.From(err).Status == http.StatusNotFound || err == nil && l.SiteID != site {
		return l, problem.Validation(map[string]string{"location_id": "not_found"})
	}
	return l, err
}

// QRURL returns the URL encoded in the QR code of a label.
func (s *Service) QRURL(code string) string {
	return strings.TrimRight(s.PublicURL, "/") + "/q/" + code
}
