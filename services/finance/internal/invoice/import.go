package invoice

import (
	"context"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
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
	f := valid.Fields{}
	f.Check(legacyNumberRe.MatchString(l.Number), "number", "invalid")
	f.Check(valid.Date(l.IssueDate), "issue_date", "date")
	f.Check(l.DueDate == "" || valid.Date(l.DueDate), "due_date", "date")
	return f.Err()
}

// Import issues the prepared draft inv with the legacy number and dates of leg: the sales entry
// is posted at the issue date in its own fiscal year, the gap-free sequences are untouched, the
// Factur-X PDF is rendered with the original number and the invoice is not submitted to the
// e-invoicing platform.
func (s *Service) Import(ctx context.Context, inv Invoice, leg Legacy) (Invoice, error) {
	if err := leg.Validate(); err != nil {
		return inv, err
	}
	date, _ := time.ParseInLocation(time.DateOnly, leg.IssueDate, s.TZ)
	is, err := s.prepareIssue(ctx, inv, s.Clock.Now(), date)
	if err != nil {
		return inv, err
	}
	is.number, is.due, is.imported = leg.Number, leg.DueDate, true
	inv.Version = 0
	var out Invoice
	err = s.Store.TxEffects(ctx, func(ctx context.Context) (eff docstore.Effects, err error) {
		_, taken, err := mongox.Get[Invoice](ctx, s.Store.Invoices, bson.D{{Key: "number", Value: leg.Number}})
		if err != nil {
			return eff, err
		}
		if taken {
			return eff, problem.Conflict("number_taken", "an invoice already has the number "+leg.Number)
		}
		out, eff, err = s.freeze(ctx, inv, is)
		return eff, err
	})
	if err != nil {
		return inv, store.Problem(err, "invoice")
	}
	return s.archiveNew(ctx, out), nil
}
