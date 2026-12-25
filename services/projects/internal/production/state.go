package production

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// Order statuses production depends on.
const (
	orderDraft     = "draft"
	orderDelivered = "delivered"
	orderClosed    = "closed"
	orderCancelled = "cancelled"
)

// Order is what a project knows of its sales order.
type Order struct {
	ID           string `bson:"id" json:"id"`
	Number       string `bson:"number" json:"number"`
	Status       string `bson:"status" json:"status"`
	Revision     int    `bson:"revision" json:"revision"`
	DeliveryDate string `bson:"delivery_date,omitempty" json:"delivery_date,omitempty"`
}

func (o Order) locked() bool { return o.Status == orderClosed || o.Status == orderCancelled }

// State is the production of one project: the order as last seen, the lines of the last sync, and a
// counter incremented by every change. As every change writes it, changes of a project never overlap.
type State struct {
	ID      string `bson:"_id"` // the project
	SiteID  string `bson:"site_id"`
	OrderID string `bson:"order_id"`
	Order   Order  `bson:"order"`
	// OrderEventAt is the time of the last order event applied; older ones are ignored.
	OrderEventAt   *time.Time `bson:"order_event_at,omitempty"`
	SyncedRevision int        `bson:"synced_revision"`
	SyncedAt       *time.Time `bson:"synced_at,omitempty"`
	Lines          []Line     `bson:"lines"`
	Sequence       int64      `bson:"sequence"`
	UpdatedAt      time.Time  `bson:"updated_at"`
}

// Locked reports whether the order is closed or cancelled: its production cannot change any more.
func (st State) Locked() bool {
	return st.Order.locked()
}

// Outdated reports whether the order changed since the last sync, or was never synced.
func (st State) Outdated() bool {
	return st.SyncedAt == nil || st.Order.Revision > st.SyncedRevision
}

// unread reports whether no plan of the order was stored yet: whoever asked may not have been allowed
// to read it, so what its events brought is not shown.
func (st State) unread() bool { return st.SyncedAt == nil && len(st.Lines) == 0 }

func noProduction() error {
	return problem.Conflict("no_production", "the project has no production yet, sync it with its order first")
}

func orderLocked() error {
	return problem.Conflict("order_locked", "the production of closed or cancelled orders cannot change")
}

// state reads the state of p; a project never synced has an empty one.
func (s *Service) state(ctx context.Context, p project.Project) (State, error) {
	st, _, err := s.findState(ctx, p)
	return st, err
}

// findState is state, and whether it is stored.
func (s *Service) findState(ctx context.Context, p project.Project) (State, bool, error) {
	st, found, err := mongox.Get[State](ctx, s.Store.Production, mongox.ByID(p.ID))
	if err == nil && !found {
		st = State{ID: p.ID, SiteID: p.SiteID, OrderID: p.OrderID, Order: Order{ID: p.OrderID}, Lines: []Line{}}
	}
	return st, found, store.Unavailable(err)
}

// ensureState creates the state of p when it is missing, so that the order events received while its
// plan is read are not lost.
func (s *Service) ensureState(ctx context.Context, p project.Project) (State, error) {
	_, err := s.Store.Production.UpdateOne(ctx, mongox.ByID(p.ID), store.By("$setOnInsert", bson.D{
		{Key: "site_id", Value: p.SiteID}, {Key: "order_id", Value: p.OrderID}, {Key: "order", Value: Order{ID: p.OrderID}},
		{Key: "synced_revision", Value: 0}, {Key: "lines", Value: []Line{}}, {Key: "sequence", Value: int64(0)},
		{Key: "updated_at", Value: s.Clock.Now()},
	}), options.UpdateOne().SetUpsert(true))
	if err != nil && !mongox.IsDuplicate(err) {
		return State{}, store.Unavailable(err)
	}
	return s.state(ctx, p)
}

// lock counts one more change in the state of a project, within the transaction in ctx. A concurrent
// change of the same project makes one of the two transactions start again. Lines are not returned.
func (s *Service) lock(ctx context.Context, projectID string) (State, error) {
	var st State
	err := s.Store.Production.FindOneAndUpdate(ctx, mongox.ByID(projectID), bson.D{
		{Key: "$inc", Value: store.By("sequence", 1)}, {Key: "$set", Value: store.By("updated_at", s.Clock.Now())},
	}, options.FindOneAndUpdate().SetReturnDocument(options.After).SetProjection(store.By("lines", 0))).Decode(&st)
	if mongox.IsNotFound(err) {
		return st, noProduction()
	}
	return st, store.Unavailable(err)
}

// OrderEvent is the part of the sales.order.* events production follows.
type OrderEvent struct {
	OrderID  string    `json:"order_id"`
	Number   string    `json:"number"`
	Status   string    `json:"status"`
	Revision int       `json:"revision"`
	At       time.Time `json:"-"`
}

// OrderChanged records the status and revision of an order in the projects made from it. Events
// delivered again are ignored; revisions never go down.
func (s *Service) OrderChanged(ctx context.Context, e OrderEvent) error {
	if e.OrderID == "" || e.Status == "" {
		return nil
	}
	at := e.At.UTC()
	set := bson.D{{Key: "order.status", Value: e.Status}, {Key: "order_event_at", Value: at}}
	if e.Number != "" {
		set = append(set, bson.E{Key: "order.number", Value: e.Number})
	}
	_, err := s.Store.Production.UpdateMany(ctx, bson.D{{Key: "order_id", Value: e.OrderID}, {Key: "$or", Value: bson.A{
		store.By("order_event_at", nil), store.By("order_event_at", store.By("$lte", at)),
	}}}, bson.D{{Key: "$set", Value: set}, {Key: "$max", Value: store.By("order.revision", e.Revision)}})
	return store.Unavailable(err)
}
