package payment

import (
	"context"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Bank transaction statuses.
const (
	TxNew        = "nouveau"
	TxSuggested  = "suggere"
	TxReconciled = "rapproche"
	TxIgnored    = "ignore"
)

// Statuses of the documents settled by outgoing payments (see packages purchase and expense).
const (
	purchaseInvoiced = "facturee"
	expenseApproved  = "approuvee"
)

// Suggestion is a candidate document for a bank transaction.
type Suggestion struct {
	Kind        string `bson:"kind" json:"kind"`
	ID          string `bson:"id" json:"id"`
	Reference   string `bson:"reference" json:"reference"`
	AmountCents int64  `bson:"amount_cents" json:"amount_cents"`
	Score       int    `bson:"score" json:"score"`
	Reason      string `bson:"reason" json:"reason"`
}

// Transaction is a bank transaction imported from bank-sync.
type Transaction struct {
	ID           string       `bson:"_id" json:"id"`
	AccountID    string       `bson:"account_id" json:"account_id"`
	SiteID       string       `bson:"site_id" json:"site_id"`
	AmountCents  int64        `bson:"amount_cents" json:"amount_cents"`
	Currency     string       `bson:"currency" json:"currency"`
	BookingDate  string       `bson:"booking_date" json:"booking_date"`
	Counterparty string       `bson:"counterparty" json:"counterparty"`
	Remittance   string       `bson:"remittance" json:"remittance"`
	Status       string       `bson:"status" json:"status"`
	Suggestions  []Suggestion `bson:"suggestions" json:"suggestions"`
	PaymentID    string       `bson:"payment_id,omitempty" json:"payment_id,omitempty"`
	ImportedAt   time.Time    `bson:"imported_at" json:"imported_at"`
}

var numberRe = regexp.MustCompile(`^([FA])-?([A-Z0-9_-]+?)-?(20\d{2})-?(\d{4,6})`)

// invoiceNumbers extracts the invoice numbers a remittance text may quote, normalised. Spaces
// are dropped, so every F or A is tried as a start (bounded to 20 candidates).
func invoiceNumbers(remittance string) []string {
	s := strings.ToUpper(strings.ReplaceAll(remittance, " ", ""))
	out := []string{}
	for i := 0; i < len(s) && len(out) < 20; i++ {
		if s[i] != 'F' && s[i] != 'A' {
			continue
		}
		if m := numberRe.FindStringSubmatch(s[i:]); m != nil {
			out = append(out, m[1]+"-"+m[2]+"-"+m[3]+"-"+m[4])
		}
	}
	return out
}

// Suggest returns candidate documents for t: issued invoices whose amount due equals an incoming
// amount or whose number appears in the remittance text; for outgoing amounts, invoiced
// purchases and approved expense claims of the same amount.
func (s *Service) Suggest(ctx context.Context, t Transaction) ([]Suggestion, error) {
	out := []Suggestion{}
	if t.Currency != "EUR" || t.AmountCents == 0 {
		return out, nil
	}
	if t.AmountCents < 0 {
		return s.suggestOutgoing(ctx, t, -t.AmountCents)
	}
	nums := invoiceNumbers(t.Remittance)
	f := bson.D{{Key: "site_id", Value: t.SiteID}, {Key: "kind", Value: invoice.KindInvoice},
		{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{invoice.StatusIssued, invoice.StatusPartiallyPaid}}}},
		{Key: "$or", Value: bson.A{bson.D{{Key: "gross_cents", Value: t.AmountCents}}, bson.D{{Key: "number", Value: bson.D{{Key: "$in", Value: nums}}}}}}}
	invs, err := store.Find[invoice.Invoice](ctx, s.Store.Invoices, f, options.Find().SetLimit(20))
	if err != nil {
		return nil, err
	}
	for _, inv := range invs {
		sg := Suggestion{Kind: KindInvoice, ID: inv.ID, Reference: inv.Number, AmountCents: min(inv.DueCents(), t.AmountCents)}
		if inv.DueCents() == t.AmountCents {
			sg.Score, sg.Reason = 50, "montant"
		}
		for _, n := range nums {
			if n == inv.Number {
				sg.Score, sg.Reason = sg.Score+50, strings.TrimPrefix(sg.Reason+"+numero", "+")
			}
		}
		if sg.Score > 0 && sg.AmountCents > 0 {
			out = append(out, sg)
		}
	}
	sortSuggestions(out)
	return out, nil
}

func (s *Service) suggestOutgoing(ctx context.Context, t Transaction, amount int64) ([]Suggestion, error) {
	type doc struct {
		ID    string `bson:"_id"`
		Title string `bson:"title"`
	}
	out := []Suggestion{}
	for _, q := range []struct {
		kind, status, field string
	}{{kind: KindPurchase, status: purchaseInvoiced, field: "gross_cents"}, {kind: KindExpense, status: expenseApproved, field: "amount_cents"}} {
		c := s.Store.Purchases
		if q.kind == KindExpense {
			c = s.Store.Expenses
		}
		docs, err := store.Find[doc](ctx, c, mongox.NotDeleted(bson.D{{Key: "site_id", Value: t.SiteID}, {Key: "status", Value: q.status},
			{Key: q.field, Value: amount}}), options.Find().SetLimit(10))
		if err != nil {
			return nil, err
		}
		for _, d := range docs {
			out = append(out, Suggestion{Kind: q.kind, ID: d.ID, Reference: d.Title, AmountCents: amount, Score: 50, Reason: "montant"})
		}
	}
	return out, nil
}

func sortSuggestions(s []Suggestion) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j].Score > s[j-1].Score; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// Ingest stores a bank transaction once (idempotent on its ID) with its suggestions.
func (s *Service) Ingest(ctx context.Context, t Transaction) error {
	if _, found, err := store.Get[Transaction](ctx, s.Store.Transactions, store.ByID(t.ID)); err != nil || found {
		return err
	}
	sg, err := s.Suggest(ctx, t)
	if err != nil {
		return err
	}
	t.Suggestions, t.Status, t.ImportedAt = sg, TxNew, s.now()
	if len(sg) > 0 {
		t.Status = TxSuggested
	}
	if _, err := s.Store.Transactions.InsertOne(ctx, t); err != nil && !mongox.IsDuplicate(err) {
		return err
	}
	return nil
}

var errTxNotFound = problem.NotFound("transaction_not_found", "bank transaction not found")

// reconcile marks a transaction as reconciled by a payment (within the payment transaction).
func reconcile(ctx context.Context, st *store.Store, id, paymentID, site string) error {
	res, err := st.Transactions.UpdateOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "site_id", Value: site},
		{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{TxNew, TxSuggested}}}}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: TxReconciled}, {Key: "payment_id", Value: paymentID}}}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return problem.Conflict("transaction_not_open", "the bank transaction is unknown, on another site or already handled")
	}
	return nil
}

// LoadTransaction returns a bank transaction.
func (s *Service) LoadTransaction(ctx context.Context, id string) (Transaction, error) {
	t, found, err := store.Get[Transaction](ctx, s.Store.Transactions, store.ByID(id))
	switch {
	case err != nil:
		return t, unavailable(err)
	case !found:
		return t, errTxNotFound
	}
	return t, nil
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
	if method == "" {
		method = "virement"
	}
	amount := t.AmountCents
	if amount < 0 {
		amount = -amount
	}
	var fees int64
	if t.AmountCents > 0 {
		var total int64
		for _, a := range allocations {
			total += a.AmountCents
		}
		fees = max(0, total-amount) // grouped payouts: the difference is the provider commission
	}
	return s.Record(ctx, Input{SiteID: t.SiteID, Date: t.BookingDate, Method: method, Incoming: t.AmountCents > 0,
		AmountCents: amount, FeesCents: fees, Reference: t.ID, BankTransactionID: t.ID, Allocations: allocations})
}

// Ignore marks t as not to be reconciled (internal transfer, bank fees...).
func (s *Service) Ignore(ctx context.Context, t Transaction) error {
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		res, err := s.Store.Transactions.UpdateOne(ctx, bson.D{{Key: "_id", Value: t.ID},
			{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{TxNew, TxSuggested}}}}},
			bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: TxIgnored}}}})
		if err == nil && res.MatchedCount == 0 {
			err = problem.Conflict("transaction_not_open", "the bank transaction is already handled")
		}
		return store.Effects{Audit: []audit.Record{store.Record(ctx, "finance.payment.ignore_transaction",
			access.ARN("account", t.SiteID, t.AccountID).String())}}, err
	})
	if err != nil {
		return unavailable(err)
	}
	return nil
}

// ListTransactions returns a page of transactions of the given sites (nil: all) and status.
func (s *Service) ListTransactions(ctx context.Context, sites []string, status, after string, limit int) ([]Transaction, error) {
	d := bson.D{}
	if sites != nil {
		d = append(d, bson.E{Key: "site_id", Value: bson.D{{Key: "$in", Value: sites}}})
	}
	if status != "" {
		d = append(d, bson.E{Key: "status", Value: status})
	}
	out, err := store.Page[Transaction](ctx, s.Store.Transactions, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}
