package invoice

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// CounterKey is the gap-free number sequence of a document prefix (F, A), site and year.
func CounterKey(prefix, site string, year int) string {
	return "invoice-" + prefix + "-" + site + "-" + strconv.Itoa(year)
}

// FormatNumber formats an invoice number: F-<SITE>-<YYYY>-<NNNN>.
func FormatNumber(prefix, site string, year int, seq int64) string {
	return fmt.Sprintf("%s-%s-%d-%04d", prefix, strings.ToUpper(site), year, seq)
}

func prefixOf(kind string) string {
	if kind == KindCreditNote {
		return "A"
	}
	return "F"
}

// checkIssuable verifies that a draft holds everything an issued invoice must show.
func checkIssuable(inv Invoice) error {
	f := map[string]string{}
	if inv.CustomerID == "" {
		f["customer_id"] = "required"
	}
	if len(inv.Lines) == 0 || inv.Totals.GrossCents <= 0 {
		f["lines"] = "required"
	}
	if money.HasZeroRate(inv.Lines) && inv.VATExemptionReason == "" {
		f["vat_exemption_reason"] = "required"
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

// seller builds the seller snapshot; the mandatory identity must be configured.
func (s *Service) seller(ctx context.Context, cfg settings.Settings) (Seller, error) {
	org, err := s.Org.Organization(ctx)
	if err != nil {
		return Seller{}, err
	}
	name := org.LegalName
	if name == "" {
		name = org.AssociationName
	}
	sl := Seller{Name: name, SIRET: org.SIRET, VATNumber: cfg.VATNumber, Address: org.Address, Email: org.ContactEmail,
		IBAN: cfg.IBAN, BIC: cfg.BIC}
	if sl.Name == "" || sl.SIRET == "" || sl.Address == "" || sl.VATNumber == "" {
		return sl, problem.Conflict("seller_incomplete",
			"the organisation legal name, SIRET, address and the finance VAT number are required to issue invoices")
	}
	return sl, nil
}

// buyer builds the buyer snapshot of a customer (identity sealed for individuals).
func (s *Service) buyer(ctx context.Context, customerID string) (Buyer, *int, error) {
	c, err := s.Customers.Load(ctx, customerID)
	if err != nil {
		return Buyer{}, nil, err
	}
	b := Buyer{CustomerID: c.ID, Kind: c.Kind, Name: c.Name, SIREN: c.SIREN, SIRET: c.SIRET, VATNumber: c.VATNumber,
		Address: c.Address, AccountCode: c.AccountCode, Professional: c.Professional(), Sealed: c.Sealed}
	if len(c.Emails) > 0 {
		b.Email = c.Emails[0]
	}
	if b.Sealed {
		for _, f := range []*string{&b.Name, &b.Email, &b.Address.Line1, &b.Address.Line2, &b.Address.PostalCode, &b.Address.City} {
			v, err := s.Keys.SealString(ctx, c.ID, *f)
			if err != nil {
				return b, nil, problem.Unavailable("encryption unavailable").Wrap(err)
			}
			*f = v
		}
	}
	return b, c.PaymentTermsDays, nil
}

// Issue numbers and issues the draft inv: in one transaction the number is taken from the
// gap-free sequence of its site and year, the identities are frozen, the sales journal entry is
// posted and, for a credit note, the credited invoice is settled. The PDF is archived afterwards.
func (s *Service) Issue(ctx context.Context, inv Invoice) (Invoice, error) {
	if inv.Issued() {
		return inv, errImmutable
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
	now := s.now()
	local := now.In(s.tz())
	prefix, year := prefixOf(inv.Kind), local.Year()
	fy := ledger.FiscalYear(local, cfg.FiscalYearStartMonth)
	key := CounterKey(prefix, inv.SiteID, year)
	for _, k := range []string{key, ledger.CounterKey(inv.SiteID, fy)} {
		if err := s.Store.EnsureCounter(ctx, k); err != nil {
			return inv, unavailable(err)
		}
	}
	is := issuance{date: local, terms: termsOf(cfg, customerTerms, inv.PaymentTermsDays), fy: fy, cfg: cfg, seller: seller, buyer: buyer, now: now}
	var out Invoice
	err = s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		cur, found, err := store.Get[Invoice](ctx, s.Store.Invoices, store.ByID(inv.ID))
		switch {
		case err != nil:
			return store.Effects{}, err
		case !found || cur.DeletedAt != nil || cur.Version != inv.Version:
			return store.Effects{}, store.ErrConflict
		}
		var eff store.Effects
		if cur.Kind == KindCreditNote {
			if eff, err = s.credit(ctx, cur); err != nil {
				return eff, err
			}
		}
		seq, err := s.Store.NextSeq(ctx, key)
		if err != nil {
			return eff, err
		}
		is.number = FormatNumber(prefix, cur.SiteID, year, seq)
		var issued store.Effects
		if out, issued, err = s.freeze(ctx, cur, is); err != nil {
			return eff, err
		}
		eff.Add(issued)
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

// issuance holds what freezing a draft into an issued invoice needs.
type issuance struct {
	number string
	// date is the issue date; due overrides the due date computed from terms when set.
	date     time.Time
	due      string
	terms    int
	fy       int
	cfg      settings.Settings
	seller   Seller
	buyer    Buyer
	now      time.Time
	imported bool
}

// termsOf returns the payment terms in days: the draft's, else the customer's, else the default.
func termsOf(cfg settings.Settings, customer, draft *int) int {
	terms := cfg.PaymentTermsDays
	for _, t := range []*int{customer, draft} {
		if t != nil {
			terms = *t
		}
	}
	return terms
}

// freeze stores cur as issued within the transaction of ctx: number, dates, frozen identities,
// mentions, PDF queue and the sales journal entry dated at the issue date. It returns the issued
// invoice and its event and audit effects.
func (s *Service) freeze(ctx context.Context, cur Invoice, is issuance) (Invoice, store.Effects, error) {
	cur.Number, cur.Imported = is.number, is.imported
	cur.Status, cur.IssueDate, cur.Seller, cur.Buyer = StatusIssued, is.date.Format(time.DateOnly), &is.seller, &is.buyer
	if cur.Kind == KindInvoice {
		cur.DueDate = is.date.AddDate(0, 0, is.terms).Format(time.DateOnly)
		if is.due != "" {
			cur.DueDate = is.due
		}
	}
	cur.Mentions = mentions(cur, is.cfg, is.terms)
	cur.IssuedBy, cur.IssuedAt, cur.UpdatedAt = principal.FromContext(ctx).ID, &is.now, is.now
	cur.PDF = &PDF{State: PDFPending, NextAttemptAt: &is.now}
	cur.Version++
	cur.SearchTerms = s.Store.Terms(cur.Texts()...)
	if err := store.Put(ctx, s.Store.Invoices, cur.ID, cur.Version, cur); err != nil {
		return cur, store.Effects{}, err
	}
	piece := ledger.Piece{Site: cur.SiteID, Date: cur.IssueDate, Year: is.fy, Ref: cur.Number, Settings: is.cfg,
		Label: strings.ToUpper(cur.Kind[:1]) + cur.Kind[1:] + " " + cur.Number, Source: ledger.Source{Kind: "invoice", ID: cur.ID}}
	entry := ledger.Sale(piece, AuxOf(is.buyer), cur.Totals, cur.Kind == KindCreditNote)
	if _, err := ledger.Post(ctx, s.Store, entry); err != nil {
		return cur, store.Effects{}, err
	}
	action := "issue"
	if cur.Imported {
		action = "import"
	}
	return cur, event(ctx, cur, EventIssued, action), nil
}

// AuxOf returns the customer auxiliary account; individuals are pseudonymised (no clear name
// in the journal nor the FEC).
func AuxOf(b Buyer) ledger.Aux {
	if b.Sealed {
		return ledger.Aux{Code: b.AccountCode, Label: "Client particulier " + b.AccountCode}
	}
	return ledger.Aux{Code: b.AccountCode, Label: b.Name}
}

// credit settles the invoice credited by the credit note cn (within the issuing transaction).
func (s *Service) credit(ctx context.Context, cn Invoice) (store.Effects, error) {
	orig, found, err := store.Get[Invoice](ctx, s.Store.Invoices, store.ByID(cn.CreditedInvoiceID))
	if err != nil || !found {
		return store.Effects{}, fmt.Errorf("invoice: credited invoice %s: found %v: %w", cn.CreditedInvoiceID, found, err)
	}
	if cn.Totals.GrossCents > orig.Totals.GrossCents-orig.CreditedCents {
		return store.Effects{}, problem.Conflict("credit_exceeds_invoice", "the credit note exceeds the amount left to credit")
	}
	orig.CreditedCents += cn.Totals.GrossCents
	orig.settle()
	orig.Version++
	orig.UpdatedAt = s.now()
	if err := store.Put(ctx, s.Store.Invoices, orig.ID, orig.Version, orig); err != nil {
		return store.Effects{}, err
	}
	return event(ctx, orig, EventCredited, "credit"), nil
}

// mentions returns the mandatory French mentions of an issued document.
func mentions(inv Invoice, cfg settings.Settings, termDays int) []Mention {
	// Credit notes carry the payment mentions too (French e-invoicing rule BR-FR-05).
	terms := "Pas d'escompte pour paiement anticipé."
	if inv.Kind == KindInvoice {
		terms = fmt.Sprintf("Paiement à %d jours (échéance le %s). %s", termDays, frDate(inv.DueDate), terms)
	}
	out := []Mention{{"AAB", terms},
		{"PMD", "Pénalités de retard exigibles en cas de paiement tardif : " + cfg.LatePenalty + "."}}
	if inv.Buyer != nil && inv.Buyer.Professional {
		out = append(out, Mention{"PMT", "Indemnité forfaitaire pour frais de recouvrement en cas de retard de paiement : " +
			"40 € (articles L441-10 et D441-5 du Code de commerce)."})
	}
	nature := map[string]string{"goods": "livraison de biens", "services": "prestation de services", "mixed": "opération mixte (biens et services)"}
	out = append(out, Mention{"ABL", "Nature de l'opération : " + nature[inv.OperationCategory] + "."})
	if cfg.VATOnDebits {
		out = append(out, Mention{"ABL", "Option pour le paiement de la TVA d'après les débits."})
	}
	return out
}

func frDate(iso string) string {
	t, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return iso
	}
	return t.Format("02/01/2006")
}
