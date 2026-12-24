package order

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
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
	return store.Load[Order](ctx, s.Store.Orders, mongox.NotDeleted(mongox.ByID(id)), notFound())
}

// Delete soft-deletes a draft order without documents.
func (s *Service) Delete(ctx context.Context, o Order) error {
	switch {
	case o.Status != StatusDraft:
		return problem.Conflict("order_not_draft", "only draft orders can be deleted, cancel it instead")
	case len(o.Live()) > 0:
		return problem.Conflict("order_has_documents", "delete the quotes and invoices of the order first")
	}
	o.DeletedAt = new(s.Clock.Now())
	o.Version++
	return s.put(ctx, &o, write{action: "delete", event: "deleted"})
}

// Sorts are the sort orders of the order list.
var Sorts = pagination.Sortable{
	"date":     {Key: "created_at"},
	"delivery": {Key: "delivery_date"},
	"number":   {Key: "number"},
	"site":     {Key: "site_id"},
	"status":   {Key: "status"},
	"total":    {Key: "totals.gross_cents"},
}

// Filter narrows an order list.
type Filter struct {
	Order    *pagination.Order
	Scope    authzclient.Scope
	Site     string
	Customer string
	Statuses []string
	Query    string
}

// List returns a page of live orders within the scope, newest last (ULID order).
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Order, error) {
	d := mongox.NotDeleted(store.Where("site_id", f.Site, "customer_id", f.Customer))
	if len(f.Statuses) > 0 {
		d = append(d, bson.E{Key: "status", Value: store.In(f.Statuses)})
	}
	if m := text.Match(f.Query); m != nil {
		d = append(d, bson.E{Key: "search_terms", Value: m})
	}
	return store.PageBy[Order](ctx, s.Store.Orders, store.InScope(d, f.Scope, false), f.Order, after, limit)
}

// Revisions returns the revisions of an order, latest first.
func (s *Service) Revisions(ctx context.Context, o Order) ([]Revision, error) {
	return store.Find[Revision](ctx, s.Store.Revisions, store.By("order_id", o.ID),
		options.Find().SetSort(store.By("revision", -1)).SetLimit(200))
}
