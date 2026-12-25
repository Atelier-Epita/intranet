package payment

import (
	"cmp"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Bank transaction statuses. A suggested transaction is provisionally matched to its best
// suggestion until a treasurer confirms or corrects it.
const (
	TxNew        = "new"
	TxSuggested  = "suggested"
	TxReconciled = "matched"
	TxIgnored    = "ignored"
)

// openTx is the condition on the status of the transactions not handled yet.
var openTx = bson.D{{Key: "$in", Value: bson.A{TxNew, TxSuggested}}}

// Statuses of the documents settled by outgoing payments (see packages purchase and expense).
const (
	purchaseInvoiced = "invoiced"
	expenseApproved  = "approved"
)

// Suggestion is a candidate document for a bank transaction.
type Suggestion struct {
	Kind        string `bson:"kind" json:"kind"`
	ID          string `bson:"id" json:"id"`
	Reference   string `bson:"reference" json:"reference"`
	AmountCents int64  `bson:"amount_cents" json:"amount_cents"`
	Score       int    `bson:"score" json:"score"`
	Reason      string `bson:"reason" json:"reason"`
	// CategoryHint is the category the document suggests for the transaction.
	CategoryHint string `bson:"category_hint,omitempty" json:"-"`
}

// Transaction is a bank transaction imported from bank-sync. Category is the effective category:
// the most probable one until a treasurer reviews it (CategoryReviewed). Counterparty and Remittance are
// sealed at rest, CounterpartyKey is a keyed hash.
type Transaction struct {
	ID                  string                `bson:"_id" json:"id"`
	AccountID           string                `bson:"account_id" json:"account_id"`
	SiteID              string                `bson:"site_id" json:"site_id"`
	AmountCents         int64                 `bson:"amount_cents" json:"amount_cents"`
	Currency            string                `bson:"currency" json:"currency"`
	BookingDate         string                `bson:"booking_date" json:"booking_date"`
	Counterparty        string                `bson:"counterparty" json:"counterparty"`
	CounterpartyKey     string                `bson:"counterparty_key,omitempty" json:"-"`
	Remittance          string                `bson:"remittance" json:"remittance"`
	Status              string                `bson:"status" json:"status"`
	Suggestions         []Suggestion          `bson:"suggestions" json:"suggestions"`
	Category            string                `bson:"category,omitempty" json:"category,omitempty"`
	CategorySuggestions []category.Suggestion `bson:"category_suggestions" json:"category_suggestions"`
	CategoryReviewed    bool                  `bson:"category_reviewed" json:"category_reviewed"`
	CategoryReviewedBy  string                `bson:"category_reviewed_by,omitempty" json:"category_reviewed_by,omitempty"`
	PaymentID           string                `bson:"payment_id,omitempty" json:"payment_id,omitempty"`
	ImportedAt          time.Time             `bson:"imported_at" json:"imported_at"`
}

// Ingest stores a bank transaction once (idempotent on its ID) with its suggested matches and
// categories.
func (s *Service) Ingest(ctx context.Context, t Transaction) error {
	if _, found, err := mongox.Get[Transaction](ctx, s.Store.Transactions, mongox.ByID(t.ID)); err != nil || found {
		return err
	}
	t.CounterpartyKey = counterpartyKey(s.Store, t.Counterparty)
	sg, err := s.Suggest(ctx, t)
	if err != nil {
		return err
	}
	t.Suggestions, t.Status, t.ImportedAt = sg, TxNew, s.Clock.Now()
	if len(sg) > 0 {
		t.Status = TxSuggested
	}
	if t.CategorySuggestions, err = s.classify(ctx, t); err != nil {
		return err
	}
	if len(t.CategorySuggestions) > 0 {
		t.Category = t.CategorySuggestions[0].ID
	}
	if t, err = s.sealTexts(ctx, t); err != nil {
		return err
	}
	_, err = s.Store.Transactions.InsertOne(ctx, t)
	if mongox.IsDuplicate(err) {
		return nil
	}
	return err
}

var errTxNotFound = problem.NotFound("transaction_not_found", "bank transaction not found")

var errTxNotOpen = problem.Conflict("transaction_not_open", "the bank transaction is unknown, on another site or already handled")

// reconcile marks the transaction of p as reconciled by it (within the payment transaction). The payment must be
// what the bank moved: same direction, amount and date, in euros as the whole ledger.
func reconcile(ctx context.Context, st *store.Store, p Payment) error {
	open := bson.D{{Key: "_id", Value: p.BankTransactionID}, {Key: "site_id", Value: p.SiteID}, {Key: "status", Value: openTx}}
	t, found, err := mongox.Get[Transaction](ctx, st.Transactions, open)
	moved := p.AmountCents
	if !p.Incoming {
		moved = -moved
	}
	switch {
	case err != nil:
		return err
	case !found:
		return errTxNotOpen
	case t.Currency != "EUR":
		return problem.Conflict("currency_not_supported", "only transactions in euros can be reconciled")
	case t.AmountCents != moved || t.BookingDate != p.Date:
		return problem.Conflict("transaction_mismatch", "the payment differs from the amount, direction or date of the bank transaction")
	}
	res, err := st.Transactions.UpdateOne(ctx, open,
		bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: TxReconciled}, {Key: "payment_id", Value: p.ID}}}})
	if err == nil && res.MatchedCount == 0 {
		err = errTxNotOpen
	}
	return err
}

// LoadTransaction returns a bank transaction.
func (s *Service) LoadTransaction(ctx context.Context, id string) (Transaction, error) {
	t, found, err := mongox.Get[Transaction](ctx, s.Store.Transactions, mongox.ByID(id))
	if err == nil && !found {
		err = errTxNotFound
	}
	if err == nil {
		t, err = s.openTexts(ctx, t)
	}
	return t, store.Problem(err, settled)
}

// Confirm records the payment matching t; without allocations the best suggestion is used.
func (s *Service) Confirm(ctx context.Context, t Transaction, allocations []Allocation, method string) (Payment, error) {
	if len(allocations) == 0 {
		if len(t.Suggestions) == 0 {
			return Payment{}, problem.Validation(map[string]string{"allocations": "required"})
		}
		best := t.Suggestions[0]
		allocations = []Allocation{{Kind: best.Kind, ID: best.ID, AmountCents: best.AmountCents}}
	}
	amount := max(t.AmountCents, -t.AmountCents)
	var fees int64
	if t.AmountCents > 0 {
		var total int64
		for _, a := range allocations {
			total += a.AmountCents
		}
		fees = max(0, total-amount) // grouped payouts: the difference is the provider commission
	}
	return s.Record(ctx, Input{SiteID: t.SiteID, Date: t.BookingDate, Method: cmp.Or(method, "transfer"), Incoming: t.AmountCents > 0,
		AmountCents: amount, FeesCents: fees, Reference: t.ID, BankTransactionID: t.ID, Allocations: allocations})
}

// Ignore marks t as not to be reconciled (internal transfer, bank fees...).
func (s *Service) Ignore(ctx context.Context, t Transaction) error {
	err := s.Store.Tx(ctx, []audit.Record{s.TxRecord(ctx, "finance.payment.ignore_transaction", t)}, func(ctx context.Context) error {
		res, err := s.Store.Transactions.UpdateOne(ctx, bson.D{{Key: "_id", Value: t.ID}, {Key: "status", Value: openTx}},
			bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: TxIgnored}}}})
		if err == nil && res.MatchedCount == 0 {
			err = problem.Conflict("transaction_not_open", "the bank transaction is already handled")
		}
		return err
	})
	return store.Problem(err, settled)
}

// TxRecord returns the audit record of an action on t, which targets its bank account.
func (s *Service) TxRecord(ctx context.Context, action string, t Transaction) audit.Record {
	return s.Store.Record(ctx, action, access.ARN("account", t.SiteID, t.AccountID).String())
}

// TxSorts are the sort orders of the bank transaction list.
var TxSorts = pagination.Sortable{
	"amount": {Key: "amount_cents"},
	"date":   {Key: "booking_date"},
}

// TxFilter narrows a transaction list. PendingReview keeps the transactions a treasurer still has
// to look at: not matched yet, or with a category nobody reviewed.
type TxFilter struct {
	Order         *pagination.Order
	Site          string
	Status        string
	PendingReview bool
}

// ListTransactions returns a page of transactions matching f.
func (s *Service) ListTransactions(ctx context.Context, f TxFilter, after string, limit int) ([]Transaction, error) {
	d := store.Where([2]string{"site_id", f.Site}, [2]string{"status", f.Status})
	if f.PendingReview {
		d = append(d, bson.E{Key: "$or", Value: bson.A{
			bson.D{{Key: "category_reviewed", Value: bson.D{{Key: "$ne", Value: true}}}},
			bson.D{{Key: "status", Value: openTx}},
		}})
	}
	txs, err := store.PageBy[Transaction](ctx, s.Store.Transactions, d, f.Order, after, limit)
	if err != nil {
		return nil, err
	}
	return txs, s.openAll(ctx, txs)
}
