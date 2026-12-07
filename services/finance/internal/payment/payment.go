// Package payment records payments (manual entries, confirmed bank transaction matches and
// SumUp grouped payouts), settles invoices, purchases and expense claims with them and posts
// the bank journal entries. It also ingests bank-sync transactions and suggests matches.
package payment

import (
	"context"
	"errors"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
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
	f := map[string]string{}
	check := func(ok bool, key, reason string) {
		if !ok {
			f[key] = reason
		}
	}
	check(access.ValidSite(in.SiteID), "site_id", "invalid")
	check(invoice.ValidDate(in.Date), "date", "date")
	check(slices.Contains(Methods, in.Method), "method", "oneof")
	check(in.AmountCents > 0 && in.AmountCents <= 1e12, "amount_cents", "range")
	check(in.FeesCents >= 0 && (in.Incoming || in.FeesCents == 0), "fees_cents", "range")
	check(len(in.Reference) <= 200, "reference", "max")
	check(len(in.Allocations) > 0 && len(in.Allocations) <= 100, "allocations", "count")
	var total int64
	seen := map[string]bool{}
	for _, a := range in.Allocations {
		check(slices.Contains([]string{KindInvoice, KindPurchase, KindExpense}, a.Kind) && ids.Valid(a.ID) && a.AmountCents > 0 &&
			!seen[a.Kind+a.ID], "allocations", "invalid")
		seen[a.Kind+a.ID] = true
		total += a.AmountCents
	}
	want := in.AmountCents
	if in.Incoming {
		want += in.FeesCents
	}
	check(total == want, "allocations", "sum")
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

// Settler settles one kind of document within the payment transaction and returns the ledger
// counterpart of the bank movement.
type Settler interface {
	Settle(ctx context.Context, cfg settings.Settings, id, site string, amountCents int64, incoming bool) (ledger.Settlement, store.Effects, error)
}

// Service records payments.
type Service struct {
	Store      *store.Store
	Settings   *settings.Service
	Settlers   map[string]Settler
	Categories *category.Service
	TZ         *time.Location
	Now        func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

var errNotFound = problem.NotFound("payment_not_found", "payment not found")

func unavailable(err error) error {
	if errors.Is(err, store.ErrConflict) {
		return problem.Conflict("concurrent_modification", "a settled document changed concurrently, retry")
	}
	if p := problem.From(err); p.Status != 500 {
		return p
	}
	return problem.Unavailable("finance store unavailable").Wrap(err)
}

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
	fy := ledger.FiscalYear(date, cfg.FiscalYearStartMonth)
	if err := s.Store.EnsureCounter(ctx, ledger.CounterKey(in.SiteID, fy)); err != nil {
		return Payment{}, unavailable(err)
	}
	p := Payment{ID: ids.New(), SiteID: in.SiteID, Date: in.Date, Method: in.Method, Incoming: in.Incoming,
		AmountCents: in.AmountCents, FeesCents: in.FeesCents, Reference: in.Reference, BankTransactionID: in.BankTransactionID,
		Allocations: in.Allocations, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.now()}
	err = s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		var eff store.Effects
		var parts []ledger.Settlement
		if p.BankTransactionID != "" {
			if err := reconcile(ctx, s.Store, p.BankTransactionID, p.ID, p.SiteID); err != nil {
				return eff, err
			}
		}
		for _, a := range p.Allocations {
			st, ok := s.Settlers[a.Kind]
			if !ok {
				return eff, problem.Validation(map[string]string{"allocations": "invalid"})
			}
			part, e, err := st.Settle(ctx, cfg, a.ID, p.SiteID, a.AmountCents, p.Incoming)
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
		piece := ledger.Piece{Site: p.SiteID, Date: p.Date, Year: fy, Ref: refOf(p), Label: "Règlement " + p.Method,
			Source: ledger.Source{Kind: "payment", ID: p.ID}, Settings: cfg}
		if _, err := ledger.Post(ctx, s.Store, ledger.Bank(piece, p.AmountCents, p.FeesCents, p.Incoming, parts)); err != nil {
			return eff, err
		}
		eff.Add(store.Effects{
			Events: []store.Event{{Type: EventRecorded, Subject: p.ID, Site: p.SiteID, Data: p}},
			Audit:  []audit.Record{store.Record(ctx, "finance.payment.record", p.ARN().String())},
		})
		return eff, nil
	})
	if err != nil {
		return Payment{}, unavailable(err)
	}
	return p, nil
}

func refOf(p Payment) string {
	if p.Reference != "" {
		return p.Reference
	}
	return "P-" + p.ID[len(p.ID)-8:]
}

// Load returns a payment.
func (s *Service) Load(ctx context.Context, id string) (Payment, error) {
	if !ids.Valid(id) {
		return Payment{}, errNotFound
	}
	p, found, err := store.Get[Payment](ctx, s.Store.Payments, store.ByID(id))
	switch {
	case err != nil:
		return p, unavailable(err)
	case !found:
		return p, errNotFound
	}
	return p, nil
}

// Filter narrows a payment list.
type Filter struct {
	Scope    authzclient.Scope
	Site     string
	Document string
}

// List returns a page of payments within the read scope, optionally settling a document.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Payment, error) {
	d := bson.D{}
	if f.Site != "" {
		d = append(d, bson.E{Key: "site_id", Value: f.Site})
	}
	if f.Document != "" {
		d = append(d, bson.E{Key: "allocations.id", Value: f.Document})
	}
	if sc := access.ScopeFilter(f.Scope); sc != nil {
		d = append(d, sc...)
	}
	out, err := store.Page[Payment](ctx, s.Store.Payments, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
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
