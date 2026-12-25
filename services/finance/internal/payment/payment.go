// Package payment records payments (manual entries, confirmed bank transaction matches and
// SumUp grouped payouts), settles invoices, purchases and expense claims with them and posts
// the bank journal entries. It also ingests bank-sync transactions and suggests matches.
package payment

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// Allocation kinds.
const (
	KindInvoice  = "invoice"
	KindPurchase = "purchase"
	KindExpense  = "expense"
)

// Methods lists the payment methods.
var Methods = []string{"transfer", "cheque", "cash", "card", "sumup", "direct_debit", "other"}

// EventRecorded is published on finance.payment.v1.
const EventRecorded = "finance.payment.recorded"

// Allocation is the part of a payment settling one document.
type Allocation struct {
	Kind        string `bson:"kind" json:"kind"`
	ID          string `bson:"id" json:"id"`
	AmountCents int64  `bson:"amount_cents" json:"amount_cents"`
}

// Payment is a recorded payment (immutable).
type Payment struct {
	ID     string `bson:"_id" json:"id"`
	SiteID string `bson:"site_id" json:"site_id"`
	// ProjectID is the project shared by every settled document, if any (project read scope).
	ProjectID         string       `bson:"project_id,omitempty" json:"project_id,omitempty"`
	Date              string       `bson:"date" json:"date"`
	Method            string       `bson:"method" json:"method"`
	Incoming          bool         `bson:"incoming" json:"incoming"`
	AmountCents       int64        `bson:"amount_cents" json:"amount_cents"`
	FeesCents         int64        `bson:"fees_cents" json:"fees_cents"`
	Reference         string       `bson:"reference,omitempty" json:"reference,omitempty"`
	BankTransactionID string       `bson:"bank_transaction_id,omitempty" json:"bank_transaction_id,omitempty"`
	Allocations       []Allocation `bson:"allocations" json:"allocations"`
	CreatedBy         string       `bson:"created_by" json:"created_by"`
	CreatedAt         time.Time    `bson:"created_at" json:"created_at"`
}

// ARN returns the identifier of p.
func (p Payment) ARN() arn.ARN { return access.ARN(access.TypePayment, p.SiteID, p.ID) }

// Parents returns the authz parents of p (its site and, when shared, its project).
func (p Payment) Parents() []arn.ARN { return access.Parents(p.SiteID, p.ProjectID) }

// Input describes a payment. For an incoming payment the allocations sum to amount + fees
// (SumUp payouts: gross sales settled, net amount received); outgoing payments have no fees.
type Input struct {
	SiteID            string       `json:"site_id"`
	Date              string       `json:"date"`
	Method            string       `json:"method"`
	Incoming          bool         `json:"incoming"`
	AmountCents       int64        `json:"amount_cents"`
	FeesCents         int64        `json:"fees_cents"`
	Reference         string       `json:"reference"`
	BankTransactionID string       `json:"bank_transaction_id"`
	Allocations       []Allocation `json:"allocations"`
}

func (in Input) validate() error {
	f := valid.Fields{}
	f.Check(arn.ValidSlug(in.SiteID), "site_id", "invalid")
	f.Check(valid.Date(in.Date), "date", "date")
	f.Check(slices.Contains(Methods, in.Method), "method", "oneof")
	f.Check(in.AmountCents > 0 && in.AmountCents <= 1e12, "amount_cents", "range")
	f.Check(in.FeesCents >= 0 && (in.Incoming || in.FeesCents == 0), "fees_cents", "range")
	f.Check(len(in.Reference) <= 200, "reference", "max")
	f.Check(len(in.Allocations) > 0 && len(in.Allocations) <= 100, "allocations", "count")
	var total int64
	seen := map[string]bool{}
	for _, a := range in.Allocations {
		f.Check((a.Kind == KindInvoice || a.Kind == KindPurchase || a.Kind == KindExpense) && ids.Valid(a.ID) && a.AmountCents > 0 &&
			!seen[a.Kind+a.ID], "allocations", "invalid")
		seen[a.Kind+a.ID] = true
		total += a.AmountCents
	}
	want := in.AmountCents
	if in.Incoming {
		want += in.FeesCents
	}
	f.Check(total == want, "allocations", "sum")
	return f.Err()
}

// Settler settles one kind of document, paid on date, within the payment transaction and returns the
// ledger counterpart of the bank movement.
type Settler interface {
	Settle(ctx context.Context, cfg settings.Settings, id, site string, amountCents int64, date string, incoming bool) (ledger.Settlement, docstore.Effects, error)
}

// Service records payments.
type Service struct {
	Store      *store.Store
	Settings   *settings.Service
	Settlers   map[string]Settler
	Categories *category.Service
	Clock      clock.Func
	// Keys seals the texts of the bank transactions, KEK opens those of the bank-sync events.
	Keys *cryptox.Keyring
	KEK  *cryptox.AESKEK
}

// settled names the documents of a payment in conflicts.
const settled = "a settled document"

var errNotFound = problem.NotFound("payment_not_found", "payment not found")

// Record validates and records a payment: documents are settled, the bank entry posted and,
// when the payment comes from a bank transaction, the transaction is reconciled, atomically.
func (s *Service) Record(ctx context.Context, in Input) (Payment, error) {
	if err := in.validate(); err != nil {
		return Payment{}, err
	}
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		return Payment{}, err
	}
	date, _ := time.Parse(time.DateOnly, in.Date)
	fy, err := ledger.OpenYear(ctx, s.Store, in.SiteID, date, cfg.FiscalYearStartMonth)
	if err != nil {
		return Payment{}, err
	}
	p := Payment{ID: ids.New(), SiteID: in.SiteID, Date: in.Date, Method: in.Method, Incoming: in.Incoming,
		AmountCents: in.AmountCents, FeesCents: in.FeesCents, Reference: in.Reference, BankTransactionID: in.BankTransactionID,
		Allocations: in.Allocations, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now()}
	err = s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		var eff docstore.Effects
		var parts []ledger.Settlement
		if p.BankTransactionID != "" {
			if err := reconcile(ctx, s.Store, p); err != nil {
				return eff, err
			}
		}
		for _, a := range p.Allocations {
			st, ok := s.Settlers[a.Kind]
			if !ok {
				return eff, problem.Validation(map[string]string{"allocations": "invalid"})
			}
			part, e, err := st.Settle(ctx, cfg, a.ID, p.SiteID, a.AmountCents, p.Date, p.Incoming)
			if err != nil {
				return eff, err
			}
			parts = append(parts, part)
			eff.Add(e)
		}
		p.ProjectID = sharedProject(parts)
		if _, err := s.Store.Payments.InsertOne(ctx, p); err != nil {
			return eff, err
		}
		piece := ledger.Piece{Site: p.SiteID, Date: p.Date, Year: fy, Ref: cmp.Or(p.Reference, "P-"+p.ID[len(p.ID)-8:]), Label: "Règlement " + p.Method,
			Source: ledger.Source{Kind: "payment", ID: p.ID}, Settings: cfg}
		if err := ledger.Post(ctx, s.Store, ledger.Bank(piece, p.AmountCents, p.FeesCents, p.Incoming, parts)); err != nil {
			return eff, err
		}
		eff.Add(s.Store.Change(ctx, docstore.Event{Type: EventRecorded, Subject: p.ID, Site: p.SiteID, Data: p},
			"finance.payment.record", p.ARN()))
		return eff, nil
	})
	if err != nil {
		return Payment{}, store.Problem(err, settled)
	}
	return p, nil
}

// Load returns a payment.
func (s *Service) Load(ctx context.Context, id string) (Payment, error) {
	return store.Load[Payment](ctx, s.Store.Payments, id, errNotFound)
}

// Sorts are the sort orders of the payment list.
var Sorts = pagination.Sortable{
	"amount":    {Key: "amount_cents"},
	"date":      {Key: "date"},
	"direction": {Key: "incoming"},
	"fees":      {Key: "fees_cents"},
	"method":    {Key: "method"},
	"reference": {Key: "reference", Text: true},
}

// Filter narrows a payment list.
type Filter struct {
	Order    *pagination.Order
	Scope    authzclient.Scope
	Site     string
	Document string
}

// List returns a page of payments within the read scope, optionally settling a document.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Payment, error) {
	d := store.Where([2]string{"site_id", f.Site}, [2]string{"allocations.id", f.Document})
	return store.PageBy[Payment](ctx, s.Store.Payments, store.And(d, access.ScopeFilter(f.Scope)), f.Order, after, limit)
}

// sharedProject returns the project common to every settlement, or "" when they differ or one
// has none.
func sharedProject(parts []ledger.Settlement) string {
	if len(parts) == 0 {
		return ""
	}
	for _, p := range parts[1:] {
		if p.Project != parts[0].Project {
			return ""
		}
	}
	return parts[0].Project
}
