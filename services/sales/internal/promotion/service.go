package promotion

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
	"github.com/Atelier-Epita/intranet/services/sales/internal/text"
)

// Type is the resource type of promotions (ARN segment, event and audit names).
const Type = "promotion"

// Service handles promotions. They are global (site "*") and soft deleted.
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

// ARN returns the identifier of a promotion.
func ARN(id string) arn.ARN { return arn.New(store.Service, arn.Wildcard, Type, id) }

// Collection is the pattern on which the global promotion permissions are checked.
var Collection = arn.New(store.Service, arn.Wildcard, Type, arn.Wildcard)

func notFound() error { return problem.NotFound("promotion_not_found", "promotion not found") }

func (s *Service) put(ctx context.Context, p Promotion, action, event string) error {
	p.UpdatedAt = s.now()
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		if err := store.Put(ctx, s.Store.Promotions, p.ID, p.Version, p); err != nil {
			return store.Effects{}, err
		}
		return store.Effects{
			Events: []store.Event{{Type: "sales.promotion." + event, Subject: p.ID, Site: arn.Wildcard, Data: p}},
			Audit:  []audit.Record{store.Record(ctx, "sales.promotion."+action, ARN(p.ID).String())},
		}, nil
	})
	return store.WriteError(Type, err)
}

// Create validates and stores a new promotion.
func (s *Service) Create(ctx context.Context, in Input) (Promotion, error) {
	in, err := in.normalize()
	if err != nil {
		return Promotion{}, err
	}
	p := Promotion{ID: ids.New(), Version: 1, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.now()}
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
	now := s.now()
	p.DeletedAt, p.CodeKey = &now, ""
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
	f := store.ByID(id)
	if !withDeleted {
		f = append(f, bson.E{Key: "deleted_at", Value: nil})
	}
	p, found, err := store.Get[Promotion](ctx, s.Store.Promotions, f)
	switch {
	case err != nil:
		return p, store.Unavailable(err)
	case !found:
		return p, notFound()
	}
	return p, nil
}

// ByCode returns the live promotion holding code (case insensitive).
func (s *Service) ByCode(ctx context.Context, code string) (Promotion, error) {
	key := normalizeCode(code)
	if key == "" {
		return Promotion{}, notFound()
	}
	p, found, err := store.Get[Promotion](ctx, s.Store.Promotions, bson.D{{Key: "code_key", Value: key}, {Key: "deleted_at", Value: nil}})
	switch {
	case err != nil:
		return p, store.Unavailable(err)
	case !found:
		return p, notFound()
	}
	return p, nil
}

// Filter narrows a promotion list.
type Filter struct {
	Query   string
	Active  *bool
	Deleted bool
}

// List returns a page of promotions.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Promotion, error) {
	d := bson.D{{Key: "deleted_at", Value: nil}}
	if f.Deleted {
		d = bson.D{{Key: "deleted_at", Value: bson.D{{Key: "$ne", Value: nil}}}}
	}
	if f.Active != nil {
		d = append(d, bson.E{Key: "active", Value: *f.Active})
	}
	if m := text.Match(f.Query); m != nil {
		d = append(d, bson.E{Key: "search_terms", Value: m})
	}
	ps, err := store.Page[Promotion](ctx, s.Store.Promotions, d, after, limit)
	if err != nil {
		return nil, store.Unavailable(err)
	}
	return ps, nil
}
