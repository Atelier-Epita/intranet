package store

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// maxParties bounds the customers or suppliers whose documents a search query matches by name.
const maxParties = 500

// SearchFilter returns the condition matching documents whose own terms contain every token of
// q, or whose party (field partyField, e.g. "customer_id") has a name matching q in parties: nil
// when q is empty, matching nothing when q has no token.
func (s *Store) SearchFilter(ctx context.Context, q string, parties *mongo.Collection, partyField string) (bson.D, error) {
	if q == "" {
		return nil, nil
	}
	terms := s.Index.Query(q)
	if len(terms) == 0 {
		return bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: bson.A{}}}}}, nil
	}
	match := bson.E{Key: "search_terms", Value: bson.D{{Key: "$all", Value: terms}}}
	found, err := mongox.Find[struct {
		ID string `bson:"_id"`
	}](ctx, parties, mongox.NotDeleted(bson.D{match}), options.Find().SetProjection(bson.D{{Key: "_id", Value: 1}}).SetLimit(maxParties))
	if err != nil {
		return nil, Problem(err, "")
	}
	ids := make([]string, len(found))
	for i, f := range found {
		ids[i] = f.ID
	}
	return bson.D{{Key: "$or", Value: bson.A{bson.D{match}, bson.D{{Key: partyField, Value: bson.D{{Key: "$in", Value: ids}}}}}}}, nil
}

// BackfillSearch computes the terms of the documents stored before they existed (derived data:
// versions are unchanged). It returns the number of documents updated.
func (s *Store) BackfillSearch(ctx context.Context) (int, error) {
	n := 0
	for c, fields := range map[*mongo.Collection][]string{
		s.Quotes:    {"number", "subject"},
		s.Invoices:  {"number", "subject", "credited_number"},
		s.Purchases: {"title", "supplier_invoice_ref"},
	} {
		proj := bson.D{}
		for _, f := range fields {
			proj = append(proj, bson.E{Key: f, Value: 1})
		}
		docs, err := mongox.Find[bson.M](ctx, c, bson.D{{Key: "search_terms", Value: bson.D{{Key: "$exists", Value: false}}}},
			options.Find().SetProjection(proj))
		if err != nil {
			return n, err
		}
		for _, d := range docs {
			texts := make([]string, len(fields))
			for i, f := range fields {
				texts[i], _ = d[f].(string)
			}
			_, err := c.UpdateOne(ctx, mongox.ByID(fmt.Sprint(d["_id"])),
				bson.D{{Key: "$set", Value: bson.D{{Key: "search_terms", Value: s.Index.Terms(texts...)}}}})
			if err != nil {
				return n, fmt.Errorf("store: backfill %s: %w", c.Name(), err)
			}
			n++
		}
	}
	return n, nil
}
