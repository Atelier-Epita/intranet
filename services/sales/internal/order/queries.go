package order

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
	"github.com/Atelier-Epita/intranet/services/sales/internal/text"
)

// Revision is the state of an order before an amendment.
type Revision struct {
	ID        string    `bson:"_id" json:"id"`
	OrderID   string    `bson:"order_id" json:"order_id"`
	Revision  int       `bson:"revision" json:"revision"`
	Reason    string    `bson:"reason" json:"reason"`
	Order     Order     `bson:"order" json:"order"`
	CreatedBy string    `bson:"created_by" json:"created_by"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

// Load reads a live order.
func (s *Service) Load(ctx context.Context, id string) (Order, error) {
	if !ids.Valid(id) {
		return Order{}, notFound()
	}
	o, found, err := store.Get[Order](ctx, s.Store.Orders, bson.D{{Key: "_id", Value: id}, {Key: "deleted_at", Value: nil}})
	switch {
	case err != nil:
		return o, store.Unavailable(err)
	case !found:
		return o, notFound()
	}
	return o, nil
}

// Delete soft-deletes a draft order without documents.
func (s *Service) Delete(ctx context.Context, o Order) error {
	switch {
	case o.Status != StatusDraft:
		return problem.Conflict("order_not_draft", "only draft orders can be deleted, cancel it instead")
	case len(o.Live()) > 0:
		return problem.Conflict("order_has_documents", "delete the quotes and invoices of the order first")
	}
	now := s.now()
	o.DeletedAt = &now
	o.Version++
	return s.put(ctx, &o, write{action: "delete", event: "deleted"})
}

// Filter narrows an order list.
type Filter struct {
	Scope    authzclient.Scope
	Site     string
	Customer string
	Statuses []string
	Query    string
}

// scopeFilter restricts the orders to a Lookup scope (nil: no restriction).
func scopeFilter(sc authzclient.Scope) bson.D {
	if sc.All {
		return nil
	}
	or := bson.A{}
	if len(sc.Sites) > 0 {
		or = append(or, bson.D{{Key: "site_id", Value: bson.D{{Key: "$in", Value: sc.Sites}}}})
	}
	if len(sc.IDs) > 0 {
		or = append(or, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: sc.IDs}}}})
	}
	if len(or) == 0 {
		return bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: bson.A{}}}}}
	}
	return bson.D{{Key: "$or", Value: or}}
}

// List returns a page of live orders within the scope, newest last (ULID order).
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Order, error) {
	d := bson.D{{Key: "deleted_at", Value: nil}}
	if f.Site != "" {
		d = append(d, bson.E{Key: "site_id", Value: f.Site})
	}
	if f.Customer != "" {
		d = append(d, bson.E{Key: "customer_id", Value: f.Customer})
	}
	if len(f.Statuses) > 0 {
		d = append(d, bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: f.Statuses}}})
	}
	if m := text.Match(f.Query); m != nil {
		d = append(d, bson.E{Key: "search_terms", Value: m})
	}
	if sc := scopeFilter(f.Scope); sc != nil {
		d = bson.D{{Key: "$and", Value: bson.A{d, sc}}}
	}
	os, err := store.Page[Order](ctx, s.Store.Orders, d, after, limit)
	if err != nil {
		return nil, store.Unavailable(err)
	}
	return os, nil
}

// Revisions returns the revisions of an order, latest first.
func (s *Service) Revisions(ctx context.Context, o Order) ([]Revision, error) {
	rs, err := store.Find[Revision](ctx, s.Store.Revisions, bson.D{{Key: "order_id", Value: o.ID}},
		options.Find().SetSort(bson.D{{Key: "revision", Value: -1}}).SetLimit(200))
	if err != nil {
		return nil, store.Unavailable(err)
	}
	return rs, nil
}
