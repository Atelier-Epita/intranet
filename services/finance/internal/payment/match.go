package payment

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

const (
	// minScore is the lowest score of a suggestion worth keeping.
	minScore = 40
	// candidateLimit bounds the open invoices scored per transaction.
	candidateLimit = 200
	// maxInstallments is the largest instalment count recognised from an amount.
	maxInstallments = 12
	maxSuggestions  = 5
)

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

// isInstallment tells whether amount is 1/n of the invoice total or of what is left to pay
// (cent rounding tolerated), the shape of a payment in several times.
func isInstallment(inv invoice.Invoice, amount int64) bool {
	for n := int64(2); n <= maxInstallments; n++ {
		for _, base := range []int64{inv.GrossCents, inv.DueCents()} {
			if d := amount*n - base; d >= -n && d <= n {
				return true
			}
		}
	}
	return false
}

// nameMatches tells whether the buyer name of inv appears in the transaction text; sealed
// (individual) buyers cannot be compared.
func nameMatches(inv invoice.Invoice, text string) bool {
	if inv.Buyer == nil || inv.Buyer.Sealed {
		return false
	}
	name := category.Normalize(inv.Buyer.Name)
	return len(name) >= 3 && strings.Contains(" "+text+" ", " "+name+" ")
}

// knownCustomers returns the customers whose invoices were already settled by a transaction of
// the same counterparty: the strongest hint for installments paid under a bare bank label.
func (s *Service) knownCustomers(ctx context.Context, t Transaction) (map[string]bool, error) {
	known := map[string]bool{}
	if t.CounterpartyKey == "" {
		return known, nil
	}
	txs, err := store.Find[struct {
		PaymentID string `bson:"payment_id"`
	}](ctx, s.Store.Transactions, bson.D{{Key: "site_id", Value: t.SiteID}, {Key: "counterparty_key", Value: t.CounterpartyKey},
		{Key: "status", Value: TxReconciled}}, options.Find().SetProjection(bson.D{{Key: "payment_id", Value: 1}}).SetLimit(20))
	if err != nil || len(txs) == 0 {
		return known, err
	}
	pids := make([]string, 0, len(txs))
	for _, x := range txs {
		pids = append(pids, x.PaymentID)
	}
	pays, err := store.Find[Payment](ctx, s.Store.Payments, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: pids}}}})
	if err != nil {
		return known, err
	}
	var docs []string
	for _, p := range pays {
		for _, a := range p.Allocations {
			if a.Kind == KindInvoice {
				docs = append(docs, a.ID)
			}
		}
	}
	invs, err := store.Find[invoice.Invoice](ctx, s.Store.Invoices, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: docs}}}})
	for _, inv := range invs {
		known[inv.CustomerID] = true
	}
	return known, err
}

// openInvoices returns the open invoices of the site that may match: the latest ones plus those
// whose number the remittance quotes.
func (s *Service) openInvoices(ctx context.Context, t Transaction, nums []string) ([]invoice.Invoice, error) {
	open := bson.D{{Key: "site_id", Value: t.SiteID}, {Key: "kind", Value: invoice.KindInvoice},
		{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{invoice.StatusIssued, invoice.StatusPartiallyPaid}}}}}
	invs, err := store.Find[invoice.Invoice](ctx, s.Store.Invoices, open, options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(candidateLimit))
	if err != nil || len(nums) == 0 {
		return invs, err
	}
	quoted, err := store.Find[invoice.Invoice](ctx, s.Store.Invoices, append(slices.Clone(open), bson.E{Key: "number", Value: bson.D{{Key: "$in", Value: nums}}}))
	for _, q := range quoted {
		if !slices.ContainsFunc(invs, func(i invoice.Invoice) bool { return i.ID == q.ID }) {
			invs = append(invs, q)
		}
	}
	return invs, err
}

func invoiceHint(inv invoice.Invoice) string {
	if inv.OperationCategory == "goods" {
		return "vente-marchandises"
	}
	return "prestations-bnc"
}

// Suggest returns the candidate documents for t, best first. Incoming amounts are scored
// against the open invoices from every available signal: the quoted number, the exact amount,
// an instalment fraction of the invoice, the buyer name and the customers already paid by the
// same counterparty. Outgoing amounts match invoiced purchases and approved expense claims.
func (s *Service) Suggest(ctx context.Context, t Transaction) ([]Suggestion, error) {
	out := []Suggestion{}
	if t.Currency != "EUR" || t.AmountCents == 0 {
		return out, nil
	}
	if t.AmountCents < 0 {
		return s.suggestOutgoing(ctx, t, -t.AmountCents)
	}
	nums := invoiceNumbers(t.Remittance)
	invs, err := s.openInvoices(ctx, t, nums)
	if err != nil {
		return nil, err
	}
	known, err := s.knownCustomers(ctx, t)
	if err != nil {
		return nil, err
	}
	text := category.Normalize(t.Counterparty + " " + t.Remittance)
	for _, inv := range invs {
		due := inv.DueCents()
		if due <= 0 {
			continue
		}
		var reasons []string
		score := 0
		add := func(points int, reason string) { score, reasons = score+points, append(reasons, reason) }
		if slices.Contains(nums, inv.Number) {
			add(50, "number")
		}
		switch {
		case t.AmountCents == due:
			add(50, "amount")
		case t.AmountCents < due && isInstallment(inv, t.AmountCents):
			add(25, "installment")
		}
		if known[inv.CustomerID] {
			add(30, "customer")
		}
		if nameMatches(inv, text) {
			add(30, "name")
		}
		if inv.IssueDate != "" && t.BookingDate < inv.IssueDate {
			score -= 20
		}
		if score >= minScore {
			out = append(out, Suggestion{Kind: KindInvoice, ID: inv.ID, Reference: inv.Number, AmountCents: min(due, t.AmountCents),
				Score: score, Reason: strings.Join(reasons, "+"), CategoryHint: invoiceHint(inv)})
		}
	}
	sortSuggestions(out)
	return out[:min(len(out), maxSuggestions)], nil
}

var expenseHints = map[string]string{"supplies": "petit-materiel", "equipment": "materiel-equipement-travaux", "travel": "frais-deplacement",
	"meals": "repas-hors-domicile", "accommodation": "frais-deplacement", "other": "frais-divers"}

func (s *Service) suggestOutgoing(ctx context.Context, t Transaction, amount int64) ([]Suggestion, error) {
	type doc struct {
		ID       string `bson:"_id"`
		Title    string `bson:"title"`
		Category string `bson:"category"`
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
			sg := Suggestion{Kind: q.kind, ID: d.ID, Reference: d.Title, AmountCents: amount, Score: 50, Reason: "amount"}
			if q.kind == KindExpense {
				sg.CategoryHint = expenseHints[d.Category]
			}
			out = append(out, sg)
		}
	}
	return out, nil
}

func sortSuggestions(s []Suggestion) {
	slices.SortStableFunc(s, func(a, b Suggestion) int { return b.Score - a.Score })
}
