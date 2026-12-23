package store

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// LegacyLimit is the default size of a page of legacy documents.
const LegacyLimit = 200

// LegacyItem locates a production item stored by sales before projects owned them.
type LegacyItem struct {
	ID        string `bson:"_id"`
	SiteID    string `bson:"site_id"`
	ProjectID string `bson:"project_id"`
}

// LegacyItem returns the former item id.
func (s *Store) LegacyItem(ctx context.Context, id string) (LegacyItem, error) {
	return Load[LegacyItem](ctx, s.Legacy[LegacyItems], mongox.ByID(id), problem.NotFound("item_not_found", "item not found"))
}

// LegacyPage returns the documents of a legacy collection after an ID, as stored with their ID also
// under "id", and the ID to continue from ("" at the end).
func (s *Store) LegacyPage(ctx context.Context, collection, after string, limit int) ([]bson.M, string, error) {
	docs, err := Page[bson.M](ctx, s.Legacy[collection], bson.D{}, after, limit+1)
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(docs) > limit {
		docs = docs[:limit]
		next, _ = docs[limit-1]["_id"].(string)
	}
	for _, d := range docs {
		d["id"] = d["_id"]
	}
	return docs, next, nil
}
