package item

import (
	"context"
	"math"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// MovementView is a recorded stock movement (the ID is the event ID).
type MovementView struct {
	ID      string    `json:"id"`
	At      time.Time `json:"at"`
	ActorID string    `json:"actor_id,omitempty"`
	StockMovedData
}

// Movements returns up to limit movements of an item, newest first, before the given ID.
func (s *Service) Movements(ctx context.Context, itemID, before string, limit int) ([]MovementView, error) {
	evs, err := mongox.PageDesc[eventstore.Event](ctx, s.Store.EventLog,
		bson.D{{Key: "aggregate_id", Value: itemID}, {Key: "type", Value: EventStockMoved}}, before, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	out := make([]MovementView, 0, len(evs))
	for _, e := range evs {
		v := MovementView{ID: e.ID, At: e.OccurredAt, ActorID: e.Meta.ActorID}
		if err := e.Decode(&v.StockMovedData); err != nil {
			return nil, unavailable(err)
		}
		out = append(out, v)
	}
	return out, nil
}

// CostLine is the consumption of one consumable by a project.
type CostLine struct {
	ItemID   string   `bson:"_id" json:"item_id"`
	Name     string   `bson:"-" json:"name,omitempty"`
	Unit     string   `bson:"unit" json:"unit"`
	Quantity float64  `bson:"quantity" json:"quantity"`
	Cost     *float64 `bson:"cost" json:"cost,omitempty"`
	// SiteID is the site of the last movement.
	SiteID string `bson:"site_id" json:"-"`
}

// Costs is the consumables cost of a project: Σ out × unit cost at movement time.
type Costs struct {
	ProjectID string     `json:"project_id"`
	Currency  string     `json:"currency"`
	Total     float64    `json:"total"`
	Lines     []CostLine `json:"lines"`
}

// ProjectCosts sums the "out" movements of a project visible in scope.
func (s *Service) ProjectCosts(ctx context.Context, projectID string, scope authzclient.Scope) (Costs, error) {
	match := bson.D{{Key: "type", Value: EventStockMoved}, {Key: "data.project_id", Value: projectID}, {Key: "data.type", Value: MoveOut}}
	match = store.InScope(match, scope, "data.site_id", "data.project_id", "aggregate_id")
	pipeline := bson.A{
		bson.D{{Key: "$match", Value: match}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$aggregate_id"},
			{Key: "site_id", Value: bson.D{{Key: "$last", Value: "$data.site_id"}}},
			{Key: "unit", Value: bson.D{{Key: "$last", Value: "$data.unit"}}},
			{Key: "quantity", Value: bson.D{{Key: "$sum", Value: "$data.quantity"}}},
			{Key: "cost", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$multiply", Value: bson.A{
				"$data.quantity", bson.D{{Key: "$ifNull", Value: bson.A{"$data.unit_cost", 0}}}}}}}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "cost", Value: -1}, {Key: "_id", Value: 1}}}},
		bson.D{{Key: "$limit", Value: 1000}},
	}
	cur, err := s.Store.EventLog.Aggregate(ctx, pipeline)
	if err != nil {
		return Costs{}, unavailable(err)
	}
	out := Costs{ProjectID: projectID, Currency: "EUR", Lines: []CostLine{}}
	if err := cur.All(ctx, &out.Lines); err != nil {
		return out, unavailable(err)
	}
	names, err := s.names(ctx, out.Lines)
	if err != nil {
		return out, err
	}
	for i := range out.Lines {
		l := &out.Lines[i]
		cost := math.Round(*l.Cost*100) / 100
		l.Cost, l.Quantity, l.Name = &cost, round(l.Quantity), names[l.ItemID]
		out.Total += cost
	}
	out.Total = math.Round(out.Total*100) / 100
	return out, nil
}

func (s *Service) names(ctx context.Context, lines []CostLine) (map[string]string, error) {
	itemIDs := make([]string, len(lines))
	for i, l := range lines {
		itemIDs[i] = l.ItemID
	}
	items, err := mongox.Find[Item](ctx, s.Store.Items, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: itemIDs}}}},
		options.Find().SetProjection(bson.D{{Key: "name", Value: 1}}))
	out := make(map[string]string, len(items))
	for _, it := range items {
		out[it.ID] = it.Name
	}
	return out, unavailable(err)
}
