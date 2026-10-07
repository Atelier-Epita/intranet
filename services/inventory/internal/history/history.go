// Package history merges the timeline of an item from the event store: edits, moves, status
// changes (borrowing custody), stock movements, maintenance and issues.
package history

import (
	"bytes"
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Entry kinds.
const (
	KindBorrow      = "borrow"
	KindMaintenance = "maintenance"
	KindIssue       = "issue"
	KindMove        = "move"
	KindEdit        = "edit"
	KindStatus      = "status"
	KindStock       = "stock"
	KindLifecycle   = "lifecycle"
)

// Entry is one timeline item.
type Entry struct {
	ID          string         `json:"id"`
	Kind        string         `json:"kind"`
	Type        string         `json:"type"`
	At          time.Time      `json:"at"`
	ActorID     string         `json:"actor_id,omitempty"`
	AggregateID string         `json:"aggregate_id"`
	Data        map[string]any `json:"data,omitempty"`
}

// Service reads item timelines.
type Service struct {
	Store *store.Store
}

// kindOf classifies an event type.
func kindOf(typ string, data map[string]any) string {
	parts := strings.SplitN(typ, ".", 3)
	if len(parts) != 3 {
		return KindLifecycle
	}
	switch {
	case parts[1] == "maintenance":
		return KindMaintenance
	case parts[1] == "issue":
		return KindIssue
	case parts[1] == "stock":
		return KindStock
	case parts[2] == "moved":
		return KindMove
	case parts[2] == "updated":
		return KindEdit
	case parts[2] == "status_changed" && data["sheet_id"] != nil:
		return KindBorrow
	case parts[2] == "status_changed":
		return KindStatus
	}
	return KindLifecycle
}

func decode(raw bson.Raw) (map[string]any, error) {
	out := map[string]any{}
	if len(raw) == 0 {
		return out, nil
	}
	dec := bson.NewDecoder(bson.NewDocumentReader(bytes.NewReader(raw)))
	dec.DefaultDocumentM()
	return out, dec.Decode(&out)
}

// Item returns up to limit entries of an item, newest first, before the given event ID.
func (s *Service) Item(ctx context.Context, itemID, before string, limit int) ([]Entry, error) {
	f := bson.D{{Key: "$or", Value: bson.A{
		bson.D{{Key: "aggregate_id", Value: itemID}},
		bson.D{{Key: "data.item_id", Value: itemID}},
	}}}
	if before != "" {
		f = append(f, bson.E{Key: "_id", Value: bson.D{{Key: "$lt", Value: before}}})
	}
	cur, err := s.Store.EventLog.Find(ctx, f, options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, problem.Unavailable("history unavailable").Wrap(err)
	}
	var evs []eventstore.Event
	if err := cur.All(ctx, &evs); err != nil {
		return nil, problem.Unavailable("history unavailable").Wrap(err)
	}
	out := make([]Entry, 0, len(evs))
	for _, e := range evs {
		data, err := decode(e.Data)
		if err != nil {
			return nil, problem.Internal(err)
		}
		out = append(out, Entry{ID: e.ID, Kind: kindOf(e.Type, data), Type: e.Type, At: e.OccurredAt,
			ActorID: e.Meta.ActorID, AggregateID: e.AggregateID, Data: data})
	}
	return out, nil
}
