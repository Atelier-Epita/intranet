package invoice

import (
	"context"
	"net/http"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
)

// Severities of a check.
const (
	// SeverityError blocks the issuing.
	SeverityError = "error"
	// SeverityWarning only informs: the invoice may be incomplete or refused.
	SeverityWarning = "warning"
)

// Check is something missing or wrong on a draft.
type Check struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
}

// Report tells what issuing a draft now would give.
type Report struct {
	// Regime is empty without customer.
	Regime string `json:"regime,omitempty"`
	// Platform reports whether the invoice will be sent to the approved platform.
	Platform bool    `json:"platform"`
	Checks   []Check `json:"checks"`
}

func (r *Report) add(missing bool, code, severity string) {
	if missing {
		r.Checks = append(r.Checks, Check{Code: code, Severity: severity})
	}
}

// Check reports what is missing or wrong before issuing the draft inv.
func (s *Service) Check(ctx context.Context, inv Invoice) (Report, error) {
	r := Report{Checks: []Check{}}
	if inv.Issued() {
		return r, errImmutable
	}
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		return r, err
	}
	org, err := s.Org.Organization(ctx)
	if err != nil {
		return r, err
	}
	sl := sellerOf(org, cfg)
	r.add(sl.Name == "", "seller_name", SeverityError)
	r.add(sl.SIRET == "", "seller_siret", SeverityError)
	r.add(sl.Address == "", "seller_address", SeverityError)
	r.add(sl.VATNumber == "" && taxed(inv.Lines), "seller_vat_number", SeverityError)
	r.add(sl.SIRET != "" && !siretRe.MatchString(sl.SIRET), "seller_siret_format", SeverityError)
	r.add(sl.Address != "" && SellerParty(sl).PostalCode == "", "seller_address_format", SeverityWarning)
	r.add(sl.IBAN == "" && inv.Kind == KindInvoice, "seller_iban", SeverityWarning)
	r.add(inv.CustomerID == "", "customer", SeverityError)
	r.add(len(inv.Lines) == 0 || inv.Totals.GrossCents <= 0, "lines", SeverityError)
	r.add(inv.VATExemptionReason == "" && money.HasZeroRate(inv.Lines), "vat_exemption_reason", SeverityError)
	if inv.CustomerID == "" {
		return r, nil
	}
	c, err := s.Customers.Load(ctx, inv.CustomerID)
	if err != nil && problem.From(err).Status == http.StatusNotFound {
		r.add(true, "customer", SeverityError)
		return r, nil
	}
	if err != nil {
		return r, err
	}
	b := BuyerOf(c)
	r.Regime = RegimeOf(b)
	r.Platform = s.transmits(r.Regime)
	r.Checks = append(r.Checks, s.buyerChecks(ctx, inv, b, r.Platform)...)
	return r, nil
}

// buyerChecks returns the checks of the buyer b. What the platform refuses for sure is an error when
// the invoice will be sent to it.
func (s *Service) buyerChecks(ctx context.Context, inv Invoice, b Buyer, platform bool) []Check {
	refused := SeverityWarning
	if platform {
		refused = SeverityError
	}
	regime, p := RegimeOf(b), b.Party()
	r := Report{}
	r.add(b.Name == "", "buyer_name", SeverityWarning)
	r.add(p.Line1 == "" || p.PostalCode == "" || p.City == "", "buyer_address", SeverityWarning)
	r.add((regime == RegimeB2B || regime == RegimeB2G) && p.SIRENOrSIRET() == "", "buyer_siren", refused)
	r.add(b.Kind == party.KindCompany && b.VATNumber == "", "buyer_vat_number", SeverityWarning)
	r.add((regime == RegimeB2C || regime == RegimeB2BInt) && b.Email == "", "buyer_email", SeverityWarning)
	r.add(regime == RegimeB2C && inv.OperationCategory == "mixed", "mixed_consumer", refused)
	r.add(regime == RegimeB2G, "public_body", SeverityWarning)
	if address := p.DirectoryAddress(); platform && regime == RegimeB2B && address != "" {
		listed, err := s.Platform.Listed(ctx, address)
		if err != nil {
			s.Log.WarnContext(ctx, "e-invoicing directory not readable", "err", err)
		}
		r.add(err == nil && !listed, "buyer_not_listed", SeverityWarning)
	}
	return r.Checks
}

// blocking returns the validation problem of the errors in checks, nil without any.
func blocking(checks []Check) error {
	f := map[string]string{}
	for _, c := range checks {
		if c.Severity == SeverityError {
			f[c.Code] = "invalid"
		}
	}
	return problem.Invalid(f)
}

// taxed reports whether a line bears VAT.
func taxed(lines []money.Line) bool {
	for _, l := range lines {
		if l.VATRateBP != 0 {
			return true
		}
	}
	return false
}
