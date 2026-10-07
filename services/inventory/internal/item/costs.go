package item

import (
	"context"
	"math"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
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
	f := bson.D{{Key: "aggregate_id", Value: itemID}, {Key: "type", Value: EventStockMoved}}
	if before != "" {
		f = append(f, bson.E{Key: "_id", Value: bson.D{{Key: "$lt", Value: before}}})
	}
	cur, err := s.Store.EventLog.Find(ctx, f, options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, unavailable(err)
	}
	var evs []eventstore.Event
	if err := cur.All(ctx, &evs); err != nil {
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
	ItemID   string  `bson:"_id" json:"item_id"`
	Name     string  `bson:"-" json:"name,omitempty"`
	Unit     string  `bson:"unit" json:"unit"`
	Quantity float64 `bson:"quantity" json:"quantity"`
	Cost     float64 `bson:"cost" json:"cost"`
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
	if e := ScopeFilter(scope, "data.site_id", "data.project_id", "aggregate_id"); e.Key != "" {
		match = append(match, e)
	}
	pipeline := bson.A{
		bson.D{{Key: "$match", Value: match}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$aggregate_id"},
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
		out.Lines[i].Cost = math.Round(out.Lines[i].Cost*100) / 100
		out.Lines[i].Quantity = round(out.Lines[i].Quantity)
		out.Lines[i].Name = names[out.Lines[i].ItemID]
		out.Total += out.Lines[i].Cost
	}
	out.Total = math.Round(out.Total*100) / 100
	return out, nil
}

func (s *Service) names(ctx context.Context, lines []CostLine) (map[string]string, error) {
	idList := make([]string, len(lines))
	for i, l := range lines {
		idList[i] = l.ItemID
	}
	cur, err := s.Store.Items.Find(ctx, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: idList}}}},
		options.Find().SetProjection(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return nil, unavailable(err)
	}
	var docs []struct {
		ID   string `bson:"_id"`
		Name string `bson:"name"`
	}
	if err := cur.All(ctx, &docs); err != nil {
		return nil, unavailable(err)
	}
	out := map[string]string{}
	for _, d := range docs {
		out[d.ID] = d.Name
	}
	return out, nil
}
