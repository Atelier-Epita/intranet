package store

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

const organizationID = "organization"

type organizationDoc struct {
	ID                 string `bson:"_id"`
	model.Organization `bson:",inline"`
}

// Organization returns the organization settings; found is false before seeding.
func (s *Store) Organization(ctx context.Context) (model.Organization, bool, error) {
	d, found, err := findOne[organizationDoc](ctx, s.Settings, bson.D{{Key: "_id", Value: organizationID}})
	return d.Organization, found, err
}

// PutOrganization replaces the organization settings with an audit record.
func (s *Store) PutOrganization(ctx context.Context, o model.Organization, rec audit.Record) error {
	return s.Audited(ctx, func(ctx context.Context) error {
		_, err := s.Settings.ReplaceOne(ctx, bson.D{{Key: "_id", Value: organizationID}},
			organizationDoc{ID: organizationID, Organization: o}, options.Replace().SetUpsert(true))
		if err != nil {
			return fmt.Errorf("store: put organization: %w", err)
		}
		return nil
	}, rec)
}

// Site returns a site by ID.
func (s *Store) Site(ctx context.Context, id string) (model.Site, bool, error) {
	return findOne[model.Site](ctx, s.Sites, bson.D{{Key: "_id", Value: id}})
}

// ListSites returns a page of sites.
func (s *Store) ListSites(ctx context.Context, after string, limit int) ([]model.Site, error) {
	return page[model.Site](ctx, s.Sites, bson.D{}, after, limit)
}

// AllSites returns every site, sorted by ID.
func (s *Store) AllSites(ctx context.Context) ([]model.Site, error) {
	return findAll[model.Site](ctx, s.Sites, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
}

// PutSite creates or replaces a site with an audit record.
func (s *Store) PutSite(ctx context.Context, site model.Site, rec audit.Record) error {
	return s.Audited(ctx, func(ctx context.Context) error {
		_, err := s.Sites.ReplaceOne(ctx, bson.D{{Key: "_id", Value: site.ID}}, site, options.Replace().SetUpsert(true))
		if err != nil {
			return fmt.Errorf("store: put site: %w", err)
		}
		return nil
	}, rec)
}

// DeleteSite removes a site with an audit record; found is false when it did not exist.
func (s *Store) DeleteSite(ctx context.Context, id string, rec audit.Record) (bool, error) {
	var found bool
	err := s.Audited(ctx, func(ctx context.Context) error {
		res, err := s.Sites.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}})
		if err != nil {
			return fmt.Errorf("store: delete site: %w", err)
		}
		found = res.DeletedCount > 0
		return nil
	}, rec)
	return found, err
}
