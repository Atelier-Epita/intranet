package payment

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Reclassify recomputes, oldest first, the categories of the transactions of a site whose category
// nobody reviewed, and the match suggestions of those still open: the way to classify a history
// imported before the classification existed, or after the rules or the invoices changed. It reads
// limit+1 transactions and handles the first limit; the extra one only tells that another page exists.
func (s *Service) Reclassify(ctx context.Context, site, after string, limit int) ([]Transaction, error) {
	txs, err := store.Page[Transaction](ctx, s.Store.Transactions,
		bson.D{{Key: "site_id", Value: site}, {Key: "category_reviewed", Value: bson.D{{Key: "$ne", Value: true}}}}, after, limit+1)
	if err != nil {
		return nil, err
	}
	if err := s.openAll(ctx, txs); err != nil {
		return nil, err
	}
	for _, t := range txs[:min(len(txs), limit)] {
		if err := s.reclassify(ctx, t); err != nil {
			return nil, store.Problem(err, settled)
		}
	}
	rec := s.Store.Record(ctx, "finance.payment.reclassify", access.Collection(access.TypePayment, site).String())
	if err := s.Store.Enqueue(ctx, docstore.Effects{Audit: []audit.Record{rec}}); err != nil {
		return nil, store.Problem(err, settled)
	}
	return txs, nil
}

func (s *Service) reclassify(ctx context.Context, t Transaction) error {
	t.CounterpartyKey = counterpartyKey(s.Store, t.Counterparty)
	set := bson.D{{Key: "counterparty_key", Value: t.CounterpartyKey}}
	// A transaction confirmed or ignored since t was read is skipped.
	before := bson.D{{Key: "$eq", Value: t.Status}}
	if t.Status == TxNew || t.Status == TxSuggested {
		before = openTx
		sg, err := s.Suggest(ctx, t)
		if err != nil {
			return err
		}
		t.Suggestions, t.Status = sg, TxNew
		if len(sg) > 0 {
			t.Status = TxSuggested
		}
		set = append(set, bson.E{Key: "suggestions", Value: sg}, bson.E{Key: "status", Value: t.Status})
	}
	cats, err := s.classify(ctx, t)
	if err != nil {
		return err
	}
	effective := ""
	if len(cats) > 0 {
		effective = cats[0].ID
	}
	set = append(set, bson.E{Key: "category_suggestions", Value: cats}, bson.E{Key: "category", Value: effective})
	_, err = s.Store.Transactions.UpdateOne(ctx, bson.D{{Key: "_id", Value: t.ID}, {Key: "status", Value: before},
		{Key: "category_reviewed", Value: bson.D{{Key: "$ne", Value: true}}}}, bson.D{{Key: "$set", Value: set}})
	return err
}

// Provisional returns, per invoice, the amount its provisionally matched bank transactions (the best
// suggestion of a suggested transaction) would settle once confirmed. Nothing is recorded for them.
func (s *Service) Provisional(ctx context.Context, invoiceIDs []string) (map[string]int64, error) {
	out := map[string]int64{}
	if len(invoiceIDs) == 0 {
		return out, nil
	}
	txs, err := mongox.Find[Transaction](ctx, s.Store.Transactions, bson.D{{Key: "status", Value: TxSuggested},
		{Key: "suggestions.0.kind", Value: KindInvoice}, {Key: "suggestions.0.id", Value: bson.D{{Key: "$in", Value: invoiceIDs}}}},
		options.Find().SetProjection(bson.D{{Key: "suggestions", Value: bson.D{{Key: "$slice", Value: 1}}}}))
	if err != nil {
		return nil, store.Problem(err, settled)
	}
	for _, t := range txs {
		out[t.Suggestions[0].ID] += t.Suggestions[0].AmountCents
	}
	return out, nil
}
