package history

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Action is one thing a user did. It leaves out the details of the event, which hold costs and what the
// stock is for.
type Action struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Type        string    `json:"type"`
	At          time.Time `json:"at"`
	SiteID      string    `json:"site_id,omitempty"`
	AggregateID string    `json:"aggregate_id"`
	ItemID      string    `json:"item_id,omitempty"`
	// Quantity and Unit are those of a stock movement.
	Quantity float64 `json:"quantity,omitempty"`
	Unit     string  `json:"unit,omitempty"`
}

// OfUser returns up to limit actions of a user, newest first, before the given event ID.
func (s *Service) OfUser(ctx context.Context, userID, before string, limit int) ([]Action, error) {
	evs, err := mongox.PageDesc[eventstore.Event](ctx, s.Store.EventLog, bson.D{{Key: "meta.actor_id", Value: userID}}, before, limit)
	if err != nil {
		return nil, problem.Unavailable("history unavailable").Wrap(err)
	}
	out := make([]Action, 0, len(evs))
	for _, e := range evs {
		data, err := decode(e.Data)
		if err != nil {
			return nil, problem.Internal(err)
		}
		a := Action{ID: e.ID, Kind: kindOf(e.Type, data), Type: e.Type, At: e.OccurredAt, SiteID: e.Meta.Site, AggregateID: e.AggregateID}
		if a.ItemID, _ = data["item_id"].(string); a.ItemID == "" && e.AggregateType == "item" {
			a.ItemID = e.AggregateID
		}
		if a.Kind == KindStock {
			a.Quantity, _ = data["quantity"].(float64)
			a.Unit, _ = data["unit"].(string)
		}
		out = append(out, a)
	}
	return out, nil
}
