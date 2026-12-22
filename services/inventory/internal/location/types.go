package location

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/valid"
)

// Type is a configurable node type of a site tree (the site itself is the implicit root).
type Type struct {
	ID     string `bson:"_id" json:"id"`
	SiteID string `bson:"site_id" json:"site_id"`
	Key    string `bson:"key" json:"key"`
	Name   string `bson:"name" json:"name"`
	Order  int    `bson:"order" json:"order"`
}

// TypeInput describes a node type to create or update.
type TypeInput struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Order int    `json:"order"`
}

// DefaultTypes are seeded for every site (French labels).
var DefaultTypes = []TypeInput{
	{Key: "room", Name: "Salle", Order: 10},
	{Key: "furniture", Name: "Meuble", Order: 20},
	{Key: "shelf", Name: "Étagère", Order: 30},
	{Key: "bin", Name: "Bac", Order: 40},
}

var (
	errTypeNotFound = problem.NotFound("location_type_not_found", "location type not found")
	errTypeUsed     = problem.Conflict("location_type_in_use", "location type is used by locations")
	errTypeExists   = problem.Conflict("location_type_exists", "location type already exists")
)

// Seed inserts the default node types of every site lacking them; existing types are kept.
func (s *Service) Seed(ctx context.Context, sites []string) error {
	for _, site := range sites {
		for _, t := range DefaultTypes {
			_, err := s.Store.LocationTypes.UpdateOne(ctx, bson.D{{Key: "site_id", Value: site}, {Key: "key", Value: t.Key}},
				bson.D{{Key: "$setOnInsert", Value: bson.D{{Key: "_id", Value: ids.New()}, {Key: "name", Value: t.Name},
					{Key: "order", Value: t.Order}}}}, options.UpdateOne().SetUpsert(true))
			if err != nil && !mongox.IsDuplicate(err) {
				return unavailable(err)
			}
		}
	}
	return nil
}

// Types lists the node types of a site, ordered.
func (s *Service) Types(ctx context.Context, site string) ([]Type, error) {
	out, err := mongox.Find[Type](ctx, s.Store.LocationTypes, bson.D{{Key: "site_id", Value: site}},
		options.Find().SetSort(bson.D{{Key: "order", Value: 1}}).SetLimit(200))
	return out, unavailable(err)
}

func (s *Service) requireType(ctx context.Context, site, key string) error {
	n, err := s.Store.LocationTypes.CountDocuments(ctx, bson.D{{Key: "site_id", Value: site}, {Key: "key", Value: key}})
	switch {
	case err != nil:
		return unavailable(err)
	case n == 0:
		return problem.Validation(map[string]string{"type": "unknown"})
	}
	return nil
}

func (in TypeInput) validate() error {
	f := valid.Fields{}
	f.Check(keyRe.MatchString(in.Key), "key", "required")
	f.Check(strings.TrimSpace(in.Name) != "" && valid.Max(in.Name, 64), "name", "required")
	f.Check(in.Order >= 0 && in.Order <= 10000, "order", "range")
	return f.Err()
}

// typeTx runs fn with the audit record of a node type write.
func (s *Service) typeTx(ctx context.Context, action string, t Type, fn func(ctx context.Context) error) error {
	rec := s.Store.Record(ctx, "inventory.location."+action, ARN(t.SiteID, arn.Wildcard).String()).WithRef("location_type", t.ID)
	return s.Store.Tx(ctx, []audit.Record{rec}, fn)
}

// CreateType adds a node type to a site.
func (s *Service) CreateType(ctx context.Context, site string, in TypeInput) (Type, error) {
	if err := in.validate(); err != nil {
		return Type{}, err
	}
	t := Type{ID: ids.New(), SiteID: site, Key: in.Key, Name: strings.TrimSpace(in.Name), Order: in.Order}
	err := s.typeTx(ctx, "type_create", t, func(ctx context.Context) error {
		_, err := s.Store.LocationTypes.InsertOne(ctx, t)
		return err
	})
	if mongox.IsDuplicate(err) {
		return t, errTypeExists
	}
	return t, writeErr(err)
}

// GetType returns a node type.
func (s *Service) GetType(ctx context.Context, id string) (Type, error) {
	return store.Load[Type](ctx, s.Store.LocationTypes, mongox.ByID(id), errTypeNotFound, unavailable)
}

// UpdateType renames or reorders a node type (its key is immutable).
func (s *Service) UpdateType(ctx context.Context, id string, in TypeInput) (Type, error) {
	t, err := s.GetType(ctx, id)
	if err != nil {
		return t, err
	}
	in.Key = t.Key
	if err := in.validate(); err != nil {
		return t, err
	}
	t.Name, t.Order = strings.TrimSpace(in.Name), in.Order
	err = s.typeTx(ctx, "type_update", t, func(ctx context.Context) error {
		_, err := s.Store.LocationTypes.ReplaceOne(ctx, mongox.ByID(id), t)
		return err
	})
	return t, writeErr(err)
}

// DeleteType removes an unused node type.
func (s *Service) DeleteType(ctx context.Context, id string) error {
	t, err := s.GetType(ctx, id)
	if err != nil {
		return err
	}
	err = s.typeTx(ctx, "type_delete", t, func(ctx context.Context) error {
		n, err := s.Store.Locations.CountDocuments(ctx, bson.D{{Key: "site_id", Value: t.SiteID}, {Key: "type", Value: t.Key}},
			options.Count().SetLimit(1))
		if err != nil {
			return err
		}
		if n > 0 {
			return errTypeUsed
		}
		_, err = s.Store.LocationTypes.DeleteOne(ctx, mongox.ByID(id))
		return err
	})
	return writeErr(err)
}
