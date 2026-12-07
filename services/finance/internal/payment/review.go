package payment

import (
	"context"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

const (
	historyScore  = 90
	documentScore = 70
	// minCategoryScore is the lowest score of a category that becomes effective on its own.
	minCategoryScore = 40
)

// classify ranks the categories of t: the one a treasurer already chose for the same counterparty
// (strongest), the one suggested by the best matching document, then the keyword rules.
func (s *Service) classify(ctx context.Context, t Transaction) ([]category.Suggestion, error) {
	incoming := t.AmountCents > 0
	best := map[string]category.Suggestion{}
	keep := func(sg category.Suggestion) {
		if cur, ok := best[sg.ID]; !ok || sg.Score > cur.Score {
			best[sg.ID] = sg
		}
	}
	for _, sg := range category.Classify(t.Counterparty, t.Remittance, incoming) {
		keep(sg)
	}
	if len(t.Suggestions) > 0 && t.Suggestions[0].CategoryHint != "" {
		keep(category.Suggestion{ID: t.Suggestions[0].CategoryHint, Score: documentScore, Reason: "document:" + t.Suggestions[0].Kind})
	}
	if t.CounterpartyKey != "" {
		prev, err := store.Find[struct {
			Category string `bson:"category"`
		}](ctx, s.Store.Transactions, bson.D{{Key: "site_id", Value: t.SiteID}, {Key: "counterparty_key", Value: t.CounterpartyKey},
			{Key: "category_reviewed", Value: true}, {Key: "category", Value: bson.D{{Key: "$ne", Value: ""}}}},
			options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(1).SetProjection(bson.D{{Key: "category", Value: 1}}))
		if err != nil {
			return nil, err
		}
		if len(prev) == 1 {
			keep(category.Suggestion{ID: prev[0].Category, Score: historyScore, Reason: "history"})
		}
	}
	out := make([]category.Suggestion, 0, len(best))
	for _, sg := range best {
		out = append(out, sg)
	}
	slices.SortStableFunc(out, func(a, b category.Suggestion) int {
		if a.Score != b.Score {
			return b.Score - a.Score
		}
		return len(a.ID) - len(b.ID)
	})
	out = out[:min(len(out), category.MaxSuggestions)]
	return slices.DeleteFunc(out, func(sg category.Suggestion) bool { return sg.Score < minCategoryScore }), nil
}

// SetCategory records the reviewed category of t, which replaces the provisional one.
func (s *Service) SetCategory(ctx context.Context, t Transaction, categoryID string) error {
	ok, err := s.Categories.Exists(ctx, categoryID)
	switch {
	case err != nil:
		return err
	case !ok:
		return problem.Validation(map[string]string{"category": "unknown"})
	}
	err = s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		_, err := s.Store.Transactions.UpdateOne(ctx, store.ByID(t.ID), bson.D{{Key: "$set", Value: bson.D{
			{Key: "category", Value: categoryID}, {Key: "category_reviewed", Value: true},
			{Key: "category_reviewed_by", Value: principal.FromContext(ctx).ID}}}})
		return store.Effects{Audit: []audit.Record{store.Record(ctx, "finance.payment.categorize_transaction",
			access.ARN("account", t.SiteID, t.AccountID).String()).WithRef("category", categoryID)}}, err
	})
	if err != nil {
		return unavailable(err)
	}
	return nil
}
