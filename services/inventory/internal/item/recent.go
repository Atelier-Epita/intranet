package item

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// RecentUsage sorts by latest checkout, return or consumption; unused items follow by descending ID.
const RecentUsage = "recent_usage"

// RecentCursor includes both sort fields, so equal timestamps and unused items paginate correctly.
func RecentCursor(it Item) pagination.Cursor {
	key := "recent:never"
	if it.LastUsedAt != nil {
		key = "recent:" + it.LastUsedAt.UTC().Format(time.RFC3339Nano)
	}
	return pagination.Cursor{ID: it.ID, Key: key}
}

// ListRecent returns a permission-filtered page ordered by recorded usage.
func (s *Service) ListRecent(ctx context.Context, f Filter, after *pagination.Cursor, limit int) ([]Item, error) {
	d, err := s.Bson(ctx, f)
	if err != nil {
		return nil, err
	}
	if after != nil {
		predicate, err := afterRecent(after)
		if err != nil {
			return nil, err
		}
		d = bson.D{{Key: "$and", Value: bson.A{d, predicate}}}
	}
	items, err := mongox.Find[Item](ctx, s.Store.Items, d, options.Find().SetSort(bson.D{
		{Key: "last_used_at", Value: -1}, {Key: "_id", Value: -1},
	}).SetLimit(int64(limit)))
	return items, unavailable(err)
}

func afterRecent(c *pagination.Cursor) (bson.D, error) {
	id := bson.E{Key: "_id", Value: bson.D{{Key: "$lt", Value: c.ID}}}
	if c.Key == "recent:never" {
		return bson.D{{Key: "last_used_at", Value: nil}, id}, nil
	}
	raw, ok := strings.CutPrefix(c.Key, "recent:")
	at, err := time.Parse(time.RFC3339Nano, raw)
	if !ok || err != nil {
		return nil, problem.BadRequest("invalid_cursor", "cursor does not match recent usage sorting")
	}
	return bson.D{{Key: "$or", Value: bson.A{
		bson.D{{Key: "last_used_at", Value: bson.D{{Key: "$lt", Value: at}}}},
		bson.D{{Key: "last_used_at", Value: at}, id},
		bson.D{{Key: "last_used_at", Value: nil}},
	}}}, nil
}
