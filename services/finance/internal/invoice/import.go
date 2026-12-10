package invoice

import (
	"context"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Legacy is the identity an invoice already had in the system it is migrated from.
type Legacy struct {
	// Number is kept as is (e.g. "F-2024-0003"); it never takes a number of the gap-free sequence.
	Number    string `json:"number"`
	IssueDate string `json:"issue_date"`
	// DueDate defaults to the issue date plus the payment terms.
	DueDate string `json:"due_date"`
}

// ImportInput describes an invoice to import as already issued.
type ImportInput struct {
	Input
	Legacy
}

var legacyNumberRe = regexp.MustCompile(`^F-\d{4}-\d{4,}$`)

// Validate checks the legacy identity of an imported invoice.
func (l Legacy) Validate() error {
	f := map[string]string{}
	if !legacyNumberRe.MatchString(l.Number) {
		f["number"] = "invalid"
	}
	if !ValidDate(l.IssueDate) {
		f["issue_date"] = "date"
	}
	if l.DueDate != "" && !ValidDate(l.DueDate) {
		f["due_date"] = "date"
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

// Import issues the prepared draft inv with the legacy number and dates of leg: the sales entry
// is posted at the issue date in its own fiscal year, the gap-free sequences are untouched, the
// Factur-X PDF is rendered with the original number and the invoice is not submitted to the
// e-invoicing platform.
func (s *Service) Import(ctx context.Context, inv Invoice, leg Legacy) (Invoice, error) {
	if err := leg.Validate(); err != nil {
		return inv, err
	}
	if err := checkIssuable(inv); err != nil {
		return inv, err
	}
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		return inv, err
	}
	seller, err := s.seller(ctx, cfg)
	if err != nil {
		return inv, err
	}
	buyer, customerTerms, err := s.buyer(ctx, inv.CustomerID)
	if err != nil {
		return inv, err
	}
	date, _ := time.ParseInLocation(time.DateOnly, leg.IssueDate, s.tz())
	fy := ledger.FiscalYear(date, cfg.FiscalYearStartMonth)
	if err := s.Store.EnsureCounter(ctx, ledger.CounterKey(inv.SiteID, fy)); err != nil {
		return inv, unavailable(err)
	}
	is := issuance{number: leg.Number, date: date, due: leg.DueDate, terms: termsOf(cfg, customerTerms, inv.PaymentTermsDays),
		fy: fy, cfg: cfg, seller: seller, buyer: buyer, now: s.now(), imported: true}
	inv.Version = 0
	var out Invoice
	err = s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		_, taken, err := store.Get[Invoice](ctx, s.Store.Invoices, bson.D{{Key: "number", Value: leg.Number}})
		if err != nil {
			return store.Effects{}, err
		}
		if taken {
			return store.Effects{}, problem.Conflict("number_taken", "an invoice already has the number "+leg.Number)
		}
		var eff store.Effects
		if out, eff, err = s.freeze(ctx, inv, is); err != nil {
			return eff, err
		}
		return eff, nil
	})
	if err != nil {
		return inv, unavailable(err)
	}
	out, err = s.Archive(ctx, out)
	if err != nil && s.Log != nil {
		s.Log.WarnContext(ctx, "invoice archiving deferred", "invoice", out.ID, "err", err)
	}
	return out, nil
}
