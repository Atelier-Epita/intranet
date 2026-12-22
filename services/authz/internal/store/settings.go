package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

const organizationID = "organization"

type organizationDoc struct {
	ID                 string `bson:"_id"`
	model.Organization `bson:",inline"`
}

// Organization returns the organization settings; found is false before seeding.
func (s *Store) Organization(ctx context.Context) (model.Organization, bool, error) {
	d, found, err := mongox.Get[organizationDoc](ctx, s.Settings, mongox.ByID(organizationID))
	return d.Organization, found, err
}

// PutOrganization replaces the organization settings with an audit record.
func (s *Store) PutOrganization(ctx context.Context, o model.Organization) error {
	recs := []audit.Record{s.Record(ctx, "settings.organization.update", model.OrganizationARN.String())}
	return s.Tx(ctx, recs, func(ctx context.Context) error {
		_, err := s.Settings.ReplaceOne(ctx, mongox.ByID(organizationID),
			organizationDoc{ID: organizationID, Organization: o}, options.Replace().SetUpsert(true))
		return err
	})
}

// Site returns a site by ID.
func (s *Store) Site(ctx context.Context, id string) (model.Site, bool, error) {
	return mongox.Get[model.Site](ctx, s.Sites, mongox.ByID(id))
}

// ListSites returns a page of sites.
func (s *Store) ListSites(ctx context.Context, after string, limit int) ([]model.Site, error) {
	return mongox.Page[model.Site](ctx, s.Sites, bson.D{}, after, limit)
}

// AllSites returns every site, sorted by ID.
func (s *Store) AllSites(ctx context.Context) ([]model.Site, error) {
	return mongox.Find[model.Site](ctx, s.Sites, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
}

// PutSite creates or replaces a site with an audit record.
func (s *Store) PutSite(ctx context.Context, site model.Site) error {
	recs := []audit.Record{s.Record(ctx, "settings.site.manage", arn.Site(site.ID).String())}
	return s.Tx(ctx, recs, func(ctx context.Context) error {
		_, err := s.Sites.ReplaceOne(ctx, mongox.ByID(site.ID), site, options.Replace().SetUpsert(true))
		return err
	})
}

// DeleteSite removes a site with an audit record.
func (s *Store) DeleteSite(ctx context.Context, id string) error {
	recs := []audit.Record{s.Record(ctx, "settings.site.delete", arn.Site(id).String())}
	return s.Tx(ctx, recs, func(ctx context.Context) error {
		_, err := s.Sites.DeleteOne(ctx, mongox.ByID(id))
		return err
	})
}
