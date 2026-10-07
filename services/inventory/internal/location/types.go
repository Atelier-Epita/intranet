package location

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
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
	{Key: "salle", Name: "Salle", Order: 10},
	{Key: "meuble", Name: "Meuble", Order: 20},
	{Key: "etagere", Name: "Étagère", Order: 30},
	{Key: "bac", Name: "Bac", Order: 40},
}

var (
	errTypeNotFound = problem.NotFound("location_type_not_found", "location type not found")
	errTypeUsed     = problem.Conflict("location_type_in_use", "location type is used by locations")
	errTypeExists   = problem.Conflict("location_type_exists", "location type already exists")
)

// TypesARN is the collection ARN used to authorize node type management on a site.
func TypesARN(site string) string { return ARN(site, "*").String() }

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
	cur, err := s.Store.LocationTypes.Find(ctx, bson.D{{Key: "site_id", Value: site}},
		options.Find().SetSort(bson.D{{Key: "order", Value: 1}}).SetLimit(200))
	if err != nil {
		return nil, unavailable(err)
	}
	out := []Type{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, unavailable(err)
	}
	return out, nil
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
	f := fieldErrors{}
	f.check(keyRe.MatchString(in.Key), "key", "required")
	f.check(strings.TrimSpace(in.Name) != "" && len([]rune(in.Name)) <= 64, "name", "required")
	f.check(in.Order >= 0 && in.Order <= 10000, "order", "range")
	return f.err()
}

func typeRecord(ctx context.Context, action string, t Type) audit.Record {
	return store.Record(ctx, "inventory.location."+action, TypesARN(t.SiteID)).WithRef("location_type", t.ID)
}

// CreateType adds a node type to a site.
func (s *Service) CreateType(ctx context.Context, site string, in TypeInput) (Type, error) {
	if err := in.validate(); err != nil {
		return Type{}, err
	}
	if !SiteRe.MatchString(site) {
		return Type{}, problem.Validation(map[string]string{"site_id": "site"})
	}
	t := Type{ID: ids.New(), SiteID: site, Key: in.Key, Name: strings.TrimSpace(in.Name), Order: in.Order}
	err := s.Store.Tx(ctx, []audit.Record{typeRecord(ctx, "type_create", t)}, func(ctx context.Context) error {
		_, err := s.Store.LocationTypes.InsertOne(ctx, t)
		return err
	})
	if mongox.IsDuplicate(err) {
		return t, errTypeExists
	}
	return t, writeErr(err)
}

func (s *Service) getType(ctx context.Context, id string) (Type, error) {
	t, found, err := store.Get[Type](ctx, s.Store.LocationTypes, id)
	switch {
	case err != nil:
		return t, unavailable(err)
	case !found:
		return t, errTypeNotFound
	}
	return t, nil
}

// TypeSite returns the site of a node type.
func (s *Service) TypeSite(ctx context.Context, id string) (string, error) {
	t, err := s.getType(ctx, id)
	return t.SiteID, err
}

// UpdateType renames or reorders a node type (its key is immutable).
func (s *Service) UpdateType(ctx context.Context, id string, in TypeInput) (Type, error) {
	t, err := s.getType(ctx, id)
	if err != nil {
		return t, err
	}
	in.Key = t.Key
	if err := in.validate(); err != nil {
		return t, err
	}
	t.Name, t.Order = strings.TrimSpace(in.Name), in.Order
	err = s.Store.Tx(ctx, []audit.Record{typeRecord(ctx, "type_update", t)}, func(ctx context.Context) error {
		_, err := s.Store.LocationTypes.ReplaceOne(ctx, bson.D{{Key: "_id", Value: id}}, t)
		return err
	})
	return t, writeErr(err)
}

// DeleteType removes an unused node type.
func (s *Service) DeleteType(ctx context.Context, id string) error {
	t, err := s.getType(ctx, id)
	if err != nil {
		return err
	}
	err = s.Store.Tx(ctx, []audit.Record{typeRecord(ctx, "type_delete", t)}, func(ctx context.Context) error {
		n, err := s.Store.Locations.CountDocuments(ctx, bson.D{{Key: "site_id", Value: t.SiteID}, {Key: "type", Value: t.Key}},
			options.Count().SetLimit(1))
		if err != nil || n > 0 {
			if err == nil {
				err = errTypeUsed
			}
			return err
		}
		_, err = s.Store.LocationTypes.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}})
		return err
	})
	return writeErr(err)
}
