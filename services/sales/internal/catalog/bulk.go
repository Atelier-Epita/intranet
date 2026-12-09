package catalog

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Bulk actions on products.
const (
	BulkActivate    = "activate"
	BulkDeactivate  = "deactivate"
	BulkDelete      = "delete"
	BulkRestore     = "restore"
	BulkSetCategory = "set_category"
)

// MaxBulk bounds the products of one bulk request.
const MaxBulk = 200

// BulkInput applies one action to many products.
type BulkInput struct {
	IDs        []string `json:"ids" binding:"required,min=1,max=200,dive,max=26"`
	Action     string   `json:"action" binding:"required,oneof=activate deactivate delete restore set_category"`
	CategoryID string   `json:"category_id" binding:"max=26"`
}

// Destructive reports whether the action needs the delete permission (update otherwise).
func (in BulkInput) Destructive() bool { return in.Action == BulkDelete || in.Action == BulkRestore }

// BulkResult is the outcome of one product of a bulk request.
type BulkResult struct {
	ID     string `json:"id"`
	OK     bool   `json:"ok"`
	Code   string `json:"code,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// BulkProducts applies in to each product in its own transaction and reports every outcome.
func (s *Service) BulkProducts(ctx context.Context, in BulkInput) []BulkResult {
	out := make([]BulkResult, 0, len(in.IDs))
	for _, id := range in.IDs {
		err := s.bulkOne(ctx, in, id)
		r := BulkResult{ID: id, OK: err == nil}
		if err != nil {
			p := problem.From(err)
			r.Code, r.Detail = p.Code, p.Detail
		}
		out = append(out, r)
	}
	return out
}

func (s *Service) bulkOne(ctx context.Context, in BulkInput, id string) error {
	if in.Action == BulkRestore {
		p, err := s.LoadDeletedProduct(ctx, id)
		if err == nil {
			_, err = s.RestoreProduct(ctx, p)
		}
		return err
	}
	p, err := s.LoadProduct(ctx, id)
	if err != nil {
		return err
	}
	if in.Action == BulkDelete {
		return s.DeleteProduct(ctx, p)
	}
	edit := p.Input()
	switch in.Action {
	case BulkActivate, BulkDeactivate:
		edit.Active = in.Action == BulkActivate
	case BulkSetCategory:
		edit.CategoryID = in.CategoryID
	}
	_, err = s.UpdateProduct(ctx, p, edit)
	return err
}

// LoadDeletedCategory returns a soft-deleted category.
func (s *Service) LoadDeletedCategory(ctx context.Context, id string) (Category, error) {
	c, err := load[Category](ctx, s.Store.Categories, TypeCategory, id, true)
	if err == nil && c.DeletedAt == nil {
		err = notFound(TypeCategory)
	}
	return c, err
}

// RestoreCategory brings back a soft-deleted category (fails when its name was reused).
func (s *Service) RestoreCategory(ctx context.Context, c Category) (Category, error) {
	c.DeletedAt, c.PurgeAt = nil, nil
	c.apply(CategoryInput{Name: c.Name, Description: c.Description, Attributes: c.Attributes})
	c.Version++
	return c, s.putCategory(ctx, c, actionRestore)
}

// PurgeDue hard-deletes the products (with their assets) and categories whose purge date has
// passed, one transaction per document, and returns how many were purged.
func (s *Service) PurgeDue(ctx context.Context) (int, error) {
	n := 0
	for _, c := range []struct {
		coll *mongo.Collection
		typ  string
	}{{s.Store.Products, TypeProduct}, {s.Store.Categories, TypeCategory}} {
		due, err := store.Find[idDoc](ctx, c.coll, bson.D{{Key: "purge_at", Value: bson.D{{Key: "$lte", Value: s.now()}}}})
		if err != nil {
			return n, err
		}
		for _, d := range due {
			if err := s.purge(ctx, c.coll, c.typ, d.ID); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

type idDoc struct {
	ID string `bson:"_id"`
}

func (s *Service) purge(ctx context.Context, coll *mongo.Collection, typ, id string) error {
	return s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		filter := bson.D{{Key: "_id", Value: id}, {Key: "purge_at", Value: bson.D{{Key: "$lte", Value: s.now()}}}}
		res, err := coll.DeleteOne(ctx, filter)
		if err != nil || res.DeletedCount == 0 {
			return store.Effects{}, err
		}
		if typ == TypeProduct {
			if _, err := s.Store.Assets.DeleteMany(ctx, ownerFilter(TypeProduct, id)); err != nil {
				return store.Effects{}, err
			}
		}
		return store.Effects{
			Events: []store.Event{{Type: store.Service + "." + typ + "." + pastTense[actionPurge], Subject: id, Site: arn.Wildcard,
				Data: map[string]string{"id": id}}},
			Audit: []audit.Record{store.Record(ctx, store.Service+"."+typ+"."+actionPurge, ARN(typ, id).String())},
		}, nil
	})
}
