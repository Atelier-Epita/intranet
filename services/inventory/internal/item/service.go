package item

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/text"
)

// Locations resolves location nodes.
type Locations interface {
	Get(ctx context.Context, id string) (location.Location, error)
}

// Alerts tells whether low-stock alerts are enabled on a site.
type Alerts interface {
	LowStockAlerts(ctx context.Context, site string) (bool, error)
}

// Service handles item commands and queries.
type Service struct {
	Store      *store.Store
	Locations  Locations
	Alerts     Alerts
	PurgeDelay time.Duration
	// PublicURL is the base of QR code URLs ("https://atelier-maker.fr").
	PublicURL string
	Log       *slog.Logger
	Now       func() time.Time
	// Codes generates short codes (tests); nil uses NewCode.
	Codes func() string
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

var (
	errNotFound   = problem.NotFound("item_not_found", "item not found")
	errDeleted    = problem.Conflict("item_deleted", "item is deleted")
	errConcurrent = problem.Conflict("concurrent_modification", "item was modified concurrently, retry")
	errVersion    = problem.Conflict("version_mismatch", "item version does not match")
)

func unavailable(err error) error { return problem.Unavailable("item store unavailable").Wrap(err) }

// Load returns the item state or a not found problem.
func (s *Service) Load(ctx context.Context, id string) (Item, error) {
	it, found, err := store.Get[Item](ctx, s.Store.Items, id)
	switch {
	case err != nil:
		return it, unavailable(err)
	case !found:
		return it, errNotFound
	}
	return it, nil
}

// loadLive loads an item that is not deleted.
func (s *Service) loadLive(ctx context.Context, id string) (Item, error) {
	it, err := s.Load(ctx, id)
	if err == nil && it.DeletedAt != nil {
		return it, errDeleted
	}
	return it, err
}

func searchTerms(it *Item) []string {
	return text.Terms(it.Name, it.Brand, it.Model, it.Serial, it.ShortCode, strings.Join(it.Tags, " "))
}

// save commits events and the new state; it.Version is updated. A bare action is prefixed
// with "inventory.item.".
func (s *Service) save(ctx context.Context, it *Item, expected int64, action string, changes ...eventstore.Change) error {
	it.UpdatedAt = s.now()
	it.SearchTerms = searchTerms(it)
	it.Tags, it.Photos = nonNil(it.Tags), nonNil(it.Photos)
	it.RequiredTrainingTypeIDs = nonNil(it.RequiredTrainingTypeIDs)
	if !strings.Contains(action, ".") {
		action = "inventory.item." + action
	}
	rec := store.Record(ctx, action, it.ARN().String())
	if it.ProjectID != "" {
		rec = rec.WithRef("project", Parents(it.SiteID, it.ProjectID)[1].String())
	}
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: "item", AggregateID: it.ID, Site: it.SiteID, ExpectedVersion: expected, Changes: changes,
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
func retry(fn func() error) error {
	var err error
	for range 3 {
		if err = fn(); !errors.Is(err, errConcurrent) {
			return err
		}
	}
	return err
}

// location resolves a location of site; an empty ID means "no location".
func (s *Service) location(ctx context.Context, site, id string) (location.Location, error) {
	if id == "" {
		return location.Location{}, nil
	}
	l, err := s.Locations.Get(ctx, id)
	if p := problem.From(err); err != nil && p.Status == 404 || err == nil && l.SiteID != site {
		return l, problem.Validation(map[string]string{"location_id": "not_found"})
	}
	return l, err
}

// QRURL returns the URL encoded in the QR code of a label.
func (s *Service) QRURL(code string) string {
	return strings.TrimRight(s.PublicURL, "/") + "/q/" + code
}
