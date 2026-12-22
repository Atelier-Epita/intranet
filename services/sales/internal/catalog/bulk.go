package catalog

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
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

// PurgeDue hard-deletes the products (with their assets) and categories whose purge date has
// passed, one transaction per document, and returns how many were purged.
func (s *Service) PurgeDue(ctx context.Context) (int, error) {
	n := 0
	for typ, coll := range map[string]*mongo.Collection{TypeProduct: s.Store.Products, TypeCategory: s.Store.Categories} {
		due, err := store.Find[struct {
			ID string `bson:"_id"`
		}](ctx, coll, s.purgeable())
		if err != nil {
			return n, err
		}
		for _, d := range due {
			if err := s.purge(ctx, coll, typ, d.ID); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

func (s *Service) purgeable() bson.D { return store.By("purge_at", store.By("$lte", s.Clock.Now())) }

func (s *Service) purge(ctx context.Context, coll *mongo.Collection, typ, id string) error {
	return s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		res, err := coll.DeleteOne(ctx, append(mongox.ByID(id), s.purgeable()...))
		if err != nil || res.DeletedCount == 0 {
			return docstore.Effects{}, err
		}
		if typ == TypeProduct {
			if _, err := s.Store.Assets.DeleteMany(ctx, assetsOf(id)); err != nil {
				return docstore.Effects{}, err
			}
		}
		return s.effects(ctx, typ, id, actionPurge, map[string]string{"id": id}), nil
	})
}
