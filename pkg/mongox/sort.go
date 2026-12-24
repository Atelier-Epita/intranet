package mongox

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
)

// sortKey holds the compared value while a page is read.
const sortKey = "_sort"

// textCollation ignores case and accents, for the names people read.
var textCollation = &options.Collation{Locale: "fr", Strength: 1}

// PageBy reads a page in the given order, equal values by _id, or is Page when o is nil. limit counts
// one item more than the page: when it is there, o.Next gets the cursor of the next page.
func PageBy[T any](ctx context.Context, c *mongo.Collection, filter bson.D, o *pagination.Order, after string, limit int) ([]T, error) {
	if o == nil {
		return Page[T](ctx, c, filter, after, limit)
	}
	dir, cmp := 1, "$gt"
	if o.Desc {
		dir, cmp = -1, "$lt"
	}
	field := "$" + o.Key
	missing := bson.D{{Key: "$in", Value: bson.A{bson.D{{Key: "$ifNull", Value: bson.A{field, nil}}}, bson.A{nil, ""}}}}
	pipe := mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$set", Value: bson.D{{Key: sortKey, Value: bson.D{{Key: "$cond", Value: bson.A{missing, o.Missing, field}}}}}}},
	}
	if o.After != nil {
		pipe = append(pipe, bson.D{{Key: "$match", Value: seekAfter(o, cmp)}})
	}
	pipe = append(pipe,
		bson.D{{Key: "$sort", Value: bson.D{{Key: sortKey, Value: dir}, {Key: "_id", Value: dir}}}},
		bson.D{{Key: "$limit", Value: int64(limit)}})
	opts := options.Aggregate()
	if o.Text {
		opts.SetCollation(textCollation)
	}
	cur, err := c.Aggregate(ctx, pipe, opts)
	if err != nil {
		return nil, fmt.Errorf("mongox: sort %s: %w", c.Name(), err)
	}
	var docs []bson.Raw
	if err := cur.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("mongox: read %s: %w", c.Name(), err)
	}
	out := make([]T, len(docs))
	for i, d := range docs {
		if err := bson.Unmarshal(d, &out[i]); err != nil {
			return nil, fmt.Errorf("mongox: decode %s: %w", c.Name(), err)
		}
	}
	if o.Next = nil; limit > 1 && len(docs) == limit {
		last := docs[limit-2]
		o.SetNext(last.Lookup("_id").StringValue(), scalar(last.Lookup(sortKey)))
	}
	return out, nil
}

// scalar returns the Go value of a sort value; anything but a scalar counts as null.
func scalar(v bson.RawValue) any {
	switch v.Type {
	case bson.TypeString:
		return v.StringValue()
	case bson.TypeBoolean:
		return v.Boolean()
	case bson.TypeInt32, bson.TypeInt64:
		return v.AsInt64()
	case bson.TypeDouble:
		return v.Double()
	case bson.TypeDateTime:
		return v.Time()
	}
	return nil
}

// seekAfter returns the filter of the documents after the cursor of o. Comparisons only match values
// of the same type, so documents without a value (null, the lowest) are handled apart.
func seekAfter(o *pagination.Order, cmp string) bson.D {
	same := bson.D{{Key: sortKey, Value: bson.D{{Key: "$eq", Value: o.Seek}}}, {Key: "_id", Value: bson.D{{Key: cmp, Value: o.After.ID}}}}
	beyond := bson.D{{Key: sortKey, Value: bson.D{{Key: cmp, Value: o.Seek}}}}
	switch {
	case o.Seek == nil && o.Desc:
		return same
	case o.Seek == nil:
		beyond = bson.D{{Key: sortKey, Value: bson.D{{Key: "$ne", Value: nil}}}}
	}
	or := bson.A{same, beyond}
	if o.Desc {
		or = append(or, bson.D{{Key: sortKey, Value: nil}})
	}
	return bson.D{{Key: "$or", Value: or}}
}
