package promotion

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Type is the resource type of promotions (ARN segment, event and audit names).
const Type = "promotion"

// Service handles promotions. They are global (site "*") and soft deleted.
type Service struct {
	Store *store.Store
	Clock clock.Func
}

// ARN returns the identifier of a promotion.
func ARN(id string) arn.ARN { return arn.New(store.Service, arn.Wildcard, Type, id) }

// Collection is the pattern on which the global promotion permissions are checked.
var Collection = arn.New(store.Service, arn.Wildcard, Type, arn.Wildcard)

func notFound() error { return problem.NotFound("promotion_not_found", "promotion not found") }

func (s *Service) put(ctx context.Context, p Promotion, action, event string) error {
	p.UpdatedAt = s.Clock.Now()
	return s.Store.Write(ctx, Type, func(ctx context.Context) (docstore.Effects, error) {
		return s.Store.Effect(ctx, docstore.Event{Type: "sales.promotion." + event, Subject: p.ID, Site: arn.Wildcard, Data: p},
			"sales.promotion."+action, ARN(p.ID).String()), store.Put(ctx, s.Store.Promotions, p.ID, p.Version, p)
	})
}

// Create validates and stores a new promotion.
func (s *Service) Create(ctx context.Context, in Input) (Promotion, error) {
	in, err := in.normalize()
	if err != nil {
		return Promotion{}, err
	}
	p := Promotion{ID: ids.New(), Version: 1, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now()}
	p.apply(in)
	return p, s.put(ctx, p, "create", "created")
}

// Update replaces the editable fields of p.
func (s *Service) Update(ctx context.Context, p Promotion, in Input) (Promotion, error) {
	in, err := in.normalize()
	if err != nil {
		return p, err
	}
	p.apply(in)
	p.Version++
	return p, s.put(ctx, p, "update", "updated")
}

// Delete soft-deletes p and frees its code; orders keep their snapshot.
func (s *Service) Delete(ctx context.Context, p Promotion) error {
	p.DeletedAt, p.CodeKey = new(s.Clock.Now()), ""
	p.Version++
	return s.put(ctx, p, "delete", "deleted")
}

// Restore brings back a deleted promotion; it fails when its code was reused.
func (s *Service) Restore(ctx context.Context, p Promotion) (Promotion, error) {
	p.DeletedAt, p.CodeKey = nil, p.Code
	p.Version++
	return p, s.put(ctx, p, "restore", "restored")
}

// Load reads a promotion; deleted ones only with withDeleted.
func (s *Service) Load(ctx context.Context, id string, withDeleted bool) (Promotion, error) {
	if !ids.Valid(id) {
		return Promotion{}, notFound()
	}
	f := mongox.ByID(id)
	if !withDeleted {
		f = mongox.NotDeleted(f)
	}
	return store.Load[Promotion](ctx, s.Store.Promotions, f, notFound())
}

// ByCode returns the live promotion holding code (case insensitive).
func (s *Service) ByCode(ctx context.Context, code string) (Promotion, error) {
	key := normalizeCode(code)
	if key == "" {
		return Promotion{}, notFound()
	}
	return store.Load[Promotion](ctx, s.Store.Promotions, mongox.NotDeleted(store.By("code_key", key)), notFound())
}

// Sorts are the sort orders of the promotion list.
var Sorts = pagination.Sortable{
	"name":     {Key: "name", Text: true},
	"scope":    {Key: "scope"},
	"stacking": {Key: "stacking"},
	"status":   {Key: "active"},
}

// Filter narrows a promotion list.
type Filter struct {
	Order   *pagination.Order
	Query   string
	Active  *bool
	Deleted bool
}

// List returns a page of promotions.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Promotion, error) {
	d := store.Deleted(f.Deleted)
	if f.Active != nil {
		d = append(d, bson.E{Key: "active", Value: *f.Active})
	}
	if m := text.Match(f.Query); m != nil {
		d = append(d, bson.E{Key: "search_terms", Value: m})
	}
	return store.PageBy[Promotion](ctx, s.Store.Promotions, d, f.Order, after, limit)
}
