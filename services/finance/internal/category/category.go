// Package category holds the transaction categories of a French association: system categories
// seeded from Defaults (grouped for manual correction), custom categories created by treasurers,
// and the keyword rules that suggest a category for a bank transaction.
package category

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Directions a category applies to.
const (
	Debit  = "debit"
	Credit = "credit"
	Both   = "both"
)

// Category is a transaction category. System categories have a stable readable ID.
type Category struct {
	ID        string    `bson:"_id" json:"id"`
	Group     string    `bson:"group" json:"group"`
	Name      string    `bson:"name" json:"name"`
	Direction string    `bson:"direction" json:"direction"`
	System    bool      `bson:"system" json:"system"`
	CreatedBy string    `bson:"created_by,omitempty" json:"created_by,omitempty"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

// Input creates a custom category.
type Input struct {
	Group     string `json:"group"`
	Name      string `json:"name"`
	Direction string `json:"direction"`
}

// Service manages categories.
type Service struct {
	Store *store.Store
	Now   func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func unavailable(err error) error { return problem.Unavailable("finance store unavailable").Wrap(err) }

// Seed inserts the missing system categories; existing ones (possibly renamed) are kept.
func (s *Service) Seed(ctx context.Context) error {
	now := s.now()
	models := make([]mongo.WriteModel, 0, len(Defaults))
	for _, d := range Defaults {
		doc := Category{ID: d.ID, Group: d.Group, Name: d.Name, Direction: d.Direction, System: true, CreatedAt: now}
		models = append(models, mongo.NewUpdateOneModel().SetFilter(store.ByID(d.ID)).
			SetUpdate(bson.D{{Key: "$setOnInsert", Value: doc}}).SetUpsert(true))
	}
	if _, err := s.Store.Categories.BulkWrite(ctx, models); err != nil {
		return unavailable(err)
	}
	return nil
}

// List returns every category, grouped order first.
func (s *Service) List(ctx context.Context) ([]Category, error) {
	out, err := store.Find[Category](ctx, s.Store.Categories, bson.D{}, options.Find().SetSort(bson.D{{Key: "group", Value: 1}, {Key: "name", Value: 1}}))
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

// Exists tells whether id is a known category.
func (s *Service) Exists(ctx context.Context, id string) (bool, error) {
	_, found, err := store.Get[Category](ctx, s.Store.Categories, store.ByID(id))
	if err != nil {
		return false, unavailable(err)
	}
	return found, nil
}

// Create adds a custom category.
func (s *Service) Create(ctx context.Context, in Input) (Category, error) {
	in.Group, in.Name = strings.TrimSpace(in.Group), strings.TrimSpace(in.Name)
	f := map[string]string{}
	if n := utf8.RuneCountInString(in.Name); n == 0 || n > 100 {
		f["name"] = "required, at most 100 characters"
	}
	if n := utf8.RuneCountInString(in.Group); n == 0 || n > 100 {
		f["group"] = "required, at most 100 characters"
	}
	if in.Direction != Debit && in.Direction != Credit && in.Direction != Both {
		f["direction"] = "oneof"
	}
	if len(f) > 0 {
		return Category{}, problem.Validation(f)
	}
	c := Category{ID: ids.New(), Group: in.Group, Name: in.Name, Direction: in.Direction,
		CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.now()}
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		dup, err := s.Store.Categories.CountDocuments(ctx, bson.D{{Key: "group", Value: c.Group}, {Key: "name", Value: c.Name}})
		if err != nil || dup > 0 {
			if err == nil {
				err = problem.Conflict("category_exists", "a category with this name exists in the group")
			}
			return store.Effects{}, err
		}
		if _, err := s.Store.Categories.InsertOne(ctx, c); err != nil {
			return store.Effects{}, err
		}
		return store.Effects{Audit: []audit.Record{store.Record(ctx, "finance.category.create", "atl:finance:*:category/"+c.ID)}}, nil
	})
	if err != nil {
		if p := problem.From(err); p.Status != 500 {
			return c, p
		}
		return c, unavailable(err)
	}
	return c, nil
}
