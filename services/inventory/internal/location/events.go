package location

import (
	"context"
	"regexp"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Event types published on inventory.location.v1 (subject = location ID).
const (
	EventCreated = "inventory.location.created"
	EventUpdated = "inventory.location.updated"
	EventMoved   = "inventory.location.moved"
	EventDeleted = "inventory.location.deleted"
)

// ChangedAncestors marks a descendant of a renamed node in UpdatedData.Changed.
const ChangedAncestors = "ancestors"

// CreatedData is the payload of inventory.location.created.
type CreatedData struct {
	ID       string `json:"id"`
	SiteID   string `json:"site_id"`
	ParentID string `json:"parent_id,omitempty"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Depth    int    `json:"depth"`
}

// UpdatedData is the payload of inventory.location.updated: the changed field names and the new values.
type UpdatedData struct {
	ID      string   `json:"id"`
	SiteID  string   `json:"site_id"`
	Changed []string `json:"changed"`
	Type    string   `json:"type"`
	Name    string   `json:"name"`
}

// MovedData is the payload of inventory.location.moved, published for every node of a moved subtree.
// RootID is the moved node; the parents are those of the root.
type MovedData struct {
	ID           string `json:"id"`
	SiteID       string `json:"site_id"`
	RootID       string `json:"root_id"`
	FromParentID string `json:"from_parent_id,omitempty"`
	ToParentID   string `json:"to_parent_id,omitempty"`
	Depth        int    `json:"depth"`
}

// DeletedData is the payload of inventory.location.deleted.
type DeletedData struct {
	ID       string `json:"id"`
	SiteID   string `json:"site_id"`
	ParentID string `json:"parent_id,omitempty"`
}

// publish enqueues location events; call it with a transaction context.
func (s *Service) publish(ctx context.Context, typ string, ls []Location, data func(Location) any) error {
	msgs := make([]outbox.Message, 0, len(ls))
	for _, l := range ls {
		m, err := store.Message(ctx, typ, l.ID, l.SiteID, data(l))
		if err != nil {
			return err
		}
		msgs = append(msgs, m)
	}
	return s.Store.Enqueue(ctx, msgs...)
}

// descendants returns the nodes strictly under path.
func (s *Service) descendants(ctx context.Context, path string) ([]Location, error) {
	cur, err := s.Store.Locations.Find(ctx, bson.D{{Key: "path", Value: bson.Regex{Pattern: "^" + regexp.QuoteMeta(path) + "."}}},
		options.Find().SetSort(bson.D{{Key: "depth", Value: 1}, {Key: "_id", Value: 1}}).
			SetProjection(bson.D{{Key: "site_id", Value: 1}, {Key: "type", Value: 1}, {Key: "name", Value: 1}, {Key: "depth", Value: 1}}))
	if err != nil {
		return nil, err
	}
	out := []Location{}
	return out, cur.All(ctx, &out)
}

// changes lists the fields of next that differ from prev.
func changes(prev, next Location) []string {
	out := []string{}
	if prev.Name != next.Name {
		out = append(out, "name")
	}
	if prev.Type != next.Type {
		out = append(out, "type")
	}
	if prev.Description != next.Description {
		out = append(out, "description")
	}
	return out
}

func updated(changed []string) func(Location) any {
	return func(l Location) any {
		return UpdatedData{ID: l.ID, SiteID: l.SiteID, Changed: changed, Type: l.Type, Name: l.Name}
	}
}
