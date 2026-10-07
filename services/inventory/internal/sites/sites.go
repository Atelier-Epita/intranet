// Package sites stores per-site inventory settings (low-stock alerts are disabled by default).
package sites

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Settings are the inventory settings of a site.
type Settings struct {
	SiteID         string    `bson:"_id" json:"site_id"`
	LowStockAlerts bool      `bson:"low_stock_alerts" json:"low_stock_alerts"`
	UpdatedAt      time.Time `bson:"updated_at" json:"updated_at,omitzero"`
}

// Service reads and writes site settings.
type Service struct {
	Store *store.Store
}

// ARN is the collection authorizing settings changes on a site (inventory.item.update at site level).
func ARN(site string) arn.ARN { return arn.New("inventory", site, "item", arn.Wildcard) }

// Get returns the settings of a site (defaults when never written).
func (s *Service) Get(ctx context.Context, site string) (Settings, error) {
	v, found, err := store.Get[Settings](ctx, s.Store.SiteSettings, site)
	if err != nil {
		return v, problem.Unavailable("settings store unavailable").Wrap(err)
	}
	if !found {
		return Settings{SiteID: site}, nil
	}
	return v, nil
}

// LowStockAlerts reports whether low-stock alerts are enabled on a site.
func (s *Service) LowStockAlerts(ctx context.Context, site string) (bool, error) {
	v, err := s.Get(ctx, site)
	return v.LowStockAlerts, err
}

// Put replaces the settings of a site.
func (s *Service) Put(ctx context.Context, v Settings) (Settings, error) {
	v.UpdatedAt = time.Now().UTC()
	rec := store.Record(ctx, "inventory.settings.update", ARN(v.SiteID).String())
	err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		_, err := s.Store.SiteSettings.ReplaceOne(ctx, bson.D{{Key: "_id", Value: v.SiteID}}, v, options.Replace().SetUpsert(true))
		return err
	})
	if err != nil {
		return v, problem.Unavailable("settings store unavailable").Wrap(err)
	}
	return v, nil
}
