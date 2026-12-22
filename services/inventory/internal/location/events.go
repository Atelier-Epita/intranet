package location

import (
	"context"
	"regexp"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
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

// events returns one event of type typ per location.
func events(typ string, ls []Location, data func(Location) any) []docstore.Event {
	out := make([]docstore.Event, len(ls))
	for i, l := range ls {
		out[i] = docstore.Event{Type: typ, Subject: l.ID, Site: l.SiteID, Data: data(l)}
	}
	return out
}

// descendants returns the nodes strictly under path.
func (s *Service) descendants(ctx context.Context, path string) ([]Location, error) {
	return mongox.Find[Location](ctx, s.Store.Locations, bson.D{{Key: "path", Value: bson.Regex{Pattern: "^" + regexp.QuoteMeta(path) + "."}}},
		options.Find().SetSort(bson.D{{Key: "depth", Value: 1}, {Key: "_id", Value: 1}}).
			SetProjection(bson.D{{Key: "site_id", Value: 1}, {Key: "type", Value: 1}, {Key: "name", Value: 1}, {Key: "depth", Value: 1}}))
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
