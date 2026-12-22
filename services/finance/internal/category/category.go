// Package category holds the transaction categories of a French association: system categories
// seeded from Defaults (grouped for manual correction), custom categories created by treasurers,
// and the keyword rules that suggest a category for a bank transaction.
package category

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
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
	Clock clock.Func
}

// Seed inserts the missing system categories; existing ones (possibly renamed) are kept.
func (s *Service) Seed(ctx context.Context) error {
	now := s.Clock.Now()
	models := make([]mongo.WriteModel, 0, len(Defaults))
	for _, d := range Defaults {
		doc := Category{ID: d.ID, Group: d.Group, Name: d.Name, Direction: d.Direction, System: true, CreatedAt: now}
		models = append(models, mongo.NewUpdateOneModel().SetFilter(mongox.ByID(d.ID)).
			SetUpdate(bson.D{{Key: "$setOnInsert", Value: doc}}).SetUpsert(true))
	}
	_, err := s.Store.Categories.BulkWrite(ctx, models)
	return store.Problem(err, "")
}

// List returns every category, grouped order first.
func (s *Service) List(ctx context.Context) ([]Category, error) {
	out, err := mongox.Find[Category](ctx, s.Store.Categories, bson.D{}, options.Find().SetSort(bson.D{{Key: "group", Value: 1}, {Key: "name", Value: 1}}))
	return out, store.Problem(err, "")
}

// Exists tells whether id is a known category.
func (s *Service) Exists(ctx context.Context, id string) (bool, error) {
	_, found, err := mongox.Get[Category](ctx, s.Store.Categories, mongox.ByID(id))
	return found, store.Problem(err, "")
}

// Create adds a custom category.
func (s *Service) Create(ctx context.Context, in Input) (Category, error) {
	in.Group, in.Name = strings.TrimSpace(in.Group), strings.TrimSpace(in.Name)
	f := valid.Fields{}
	f.Check(valid.Required(in.Name, 100), "name", "required, at most 100 characters")
	f.Check(valid.Required(in.Group, 100), "group", "required, at most 100 characters")
	f.Check(in.Direction == Debit || in.Direction == Credit || in.Direction == Both, "direction", "oneof")
	if err := f.Err(); err != nil {
		return Category{}, err
	}
	c := Category{ID: ids.New(), Group: in.Group, Name: in.Name, Direction: in.Direction,
		CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now()}
	rec := s.Store.Record(ctx, "finance.category.create", "atl:finance:*:category/"+c.ID)
	err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		dup, err := s.Store.Categories.CountDocuments(ctx, bson.D{{Key: "group", Value: c.Group}, {Key: "name", Value: c.Name}})
		if err != nil {
			return err
		}
		if dup > 0 {
			return problem.Conflict("category_exists", "a category with this name exists in the group")
		}
		_, err = s.Store.Categories.InsertOne(ctx, c)
		return err
	})
	return c, store.Problem(err, "")
}
