package store

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// maxParties bounds the customers or suppliers whose documents a search query matches by name.
const maxParties = 500

// Terms returns the blind index terms of a document (number, subject, references); nil without index.
func (s *Store) Terms(texts ...string) []string {
	if s.Index == nil {
		return nil
	}
	return s.Index.Terms(texts...)
}

// SearchFilter returns the filter matching documents whose own terms contain every token of q,
// or whose party (field partyField, e.g. "customer_id") has a name matching q in parties. A query
// without tokens matches nothing.
func (s *Store) SearchFilter(ctx context.Context, q string, parties *mongo.Collection, partyField string) (bson.D, error) {
	if s.Index == nil {
		return bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: bson.A{}}}}}, nil
	}
	terms := s.Index.Query(q)
	if len(terms) == 0 {
		return bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: bson.A{}}}}}, nil
	}
	all := bson.D{{Key: "$all", Value: terms}}
	or := bson.A{bson.D{{Key: "search_terms", Value: all}}}
	if parties != nil {
		cur, err := parties.Find(ctx, bson.D{{Key: "search_terms", Value: all}, {Key: "deleted_at", Value: nil}},
			options.Find().SetProjection(bson.D{{Key: "_id", Value: 1}}).SetLimit(maxParties))
		if err != nil {
			return nil, fmt.Errorf("store: search %s: %w", parties.Name(), err)
		}
		var found []struct {
			ID string `bson:"_id"`
		}
		if err := cur.All(ctx, &found); err != nil {
			return nil, fmt.Errorf("store: search %s: %w", parties.Name(), err)
		}
		if len(found) > 0 {
			ids := make([]string, len(found))
			for i, f := range found {
				ids[i] = f.ID
			}
			or = append(or, bson.D{{Key: partyField, Value: bson.D{{Key: "$in", Value: ids}}}})
		}
	}
	return bson.D{{Key: "$or", Value: or}}, nil
}

// searchable lists the collections with document terms and the fields they are built from.
func (s *Store) searchable() []struct {
	c      *mongo.Collection
	fields []string
} {
	return []struct {
		c      *mongo.Collection
		fields []string
	}{
		{s.Quotes, []string{"number", "subject"}},
		{s.Invoices, []string{"number", "subject", "credited_number"}},
		{s.Purchases, []string{"title", "supplier_invoice_ref"}},
	}
}

// BackfillSearch computes the terms of the documents stored before they existed (derived data:
// versions are unchanged). It returns the number of documents updated.
func (s *Store) BackfillSearch(ctx context.Context) (int, error) {
	if s.Index == nil {
		return 0, nil
	}
	n := 0
	for _, set := range s.searchable() {
		proj := bson.D{}
		for _, f := range set.fields {
			proj = append(proj, bson.E{Key: f, Value: 1})
		}
		cur, err := set.c.Find(ctx, bson.D{{Key: "search_terms", Value: bson.D{{Key: "$exists", Value: false}}}},
			options.Find().SetProjection(proj))
		if err != nil {
			return n, fmt.Errorf("store: backfill %s: %w", set.c.Name(), err)
		}
		var docs []bson.M
		if err := cur.All(ctx, &docs); err != nil {
			return n, fmt.Errorf("store: backfill %s: %w", set.c.Name(), err)
		}
		for _, d := range docs {
			texts := []string{}
			for _, f := range set.fields {
				if v, ok := d[f].(string); ok {
					texts = append(texts, v)
				}
			}
			_, err := set.c.UpdateOne(ctx, ByID(fmt.Sprint(d["_id"])),
				bson.D{{Key: "$set", Value: bson.D{{Key: "search_terms", Value: s.Index.Terms(texts...)}}}})
			if err != nil {
				return n, fmt.Errorf("store: backfill %s: %w", set.c.Name(), err)
			}
			n++
		}
	}
	return n, nil
}
