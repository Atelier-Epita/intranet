package invoice

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/clients"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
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
	f := valid.Fields{}
	f.Check(inv.CustomerID != "", "customer_id", "required")
	f.Check(len(inv.Lines) > 0 && inv.Totals.GrossCents > 0, "lines", "required")
	f.Check(inv.VATExemptionReason != "" || !money.HasZeroRate(inv.Lines), "vat_exemption_reason", "required")
	return f.Err()
}

var siretRe = regexp.MustCompile(`^\d{14}$`)

func sellerOf(org clients.Organization, cfg settings.Settings) Seller {
	return Seller{Name: cmp.Or(org.LegalName, org.AssociationName), SIRET: org.SIRET, VATNumber: cfg.VATNumber, Address: org.Address,
		Email: org.ContactEmail, ElectronicAddress: cfg.ElectronicAddress, IBAN: cfg.IBAN, BIC: cfg.BIC}
}

// seller builds the seller snapshot of an invoice of lines; the mandatory identity must be configured.
func (s *Service) seller(ctx context.Context, cfg settings.Settings, lines []money.Line) (Seller, error) {
	org, err := s.Org.Organization(ctx)
	if err != nil {
		return Seller{}, err
	}
	sl := sellerOf(org, cfg)
	if sl.Name == "" || !siretRe.MatchString(sl.SIRET) || sl.Address == "" || (sl.VATNumber == "" && taxed(lines)) {
		return sl, problem.Conflict("seller_incomplete",
			"the organisation legal name, SIRET, address and, to charge VAT, the finance VAT number are required to issue invoices")
	}
	return sl, nil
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

// prepareIssue checks the draft inv and gathers what its issuance on date needs: settings,
// identities (sealed for individuals), payment terms and an open fiscal year.
func (s *Service) prepareIssue(ctx context.Context, inv Invoice, now, date time.Time, imported bool) (issuance, error) {
	is := issuance{now: now, date: date, imported: imported}
	err := checkIssuable(inv)
	if err != nil {
		return is, err
	}
	if is.cfg, err = s.Settings.Get(ctx); err != nil {
		return is, err
	}
	if is.seller, err = s.seller(ctx, is.cfg, inv.Lines); err != nil {
		return is, err
	}
	c, err := s.Customers.Load(ctx, inv.CustomerID)
	if err != nil {
		return is, err
	}
	is.buyer = BuyerOf(c)
	if !imported {
		if err := blocking(s.buyerChecks(ctx, inv, is.buyer, s.transmits(RegimeOf(is.buyer)))); err != nil {
			return is, err
		}
	}
	if err := is.buyer.convert(ctx, s.Keys.SealString); err != nil {
		return is, problem.Unavailable("encryption unavailable").Wrap(err)
	}
	is.terms = TermsOf(is.cfg, c.PaymentTermsDays, inv.PaymentTermsDays)
	is.fy, err = ledger.OpenYear(ctx, s.Store, inv.SiteID, date, is.cfg.FiscalYearStartMonth)
	return is, err
}

// Issue numbers and issues the draft inv: in one transaction the number is taken from the
// gap-free sequence of its site and year, the identities are frozen, the sales journal entry is
// posted and, for a credit note, the credited invoice is settled. The PDF is archived afterwards.
func (s *Service) Issue(ctx context.Context, inv Invoice) (Invoice, error) {
	if inv.Issued() {
		return inv, errImmutable
	}
	now := s.Clock.Now()
	is, err := s.prepareIssue(ctx, inv, now, now.In(s.TZ), false)
	if err != nil {
		return inv, err
	}
	prefix, year := prefixOf(inv.Kind), is.date.Year()
	key := CounterKey(prefix, inv.SiteID, year)
	if err := s.Store.EnsureCounter(ctx, key); err != nil {
		return inv, store.Problem(err, "invoice")
	}
	var out Invoice
	err = s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		var eff docstore.Effects
		cur, err := store.Live[Invoice](ctx, s.Store.Invoices, inv.ID, store.ErrConflict)
		if err != nil {
			return eff, err
		}
		if cur.Version != inv.Version {
			return eff, store.ErrConflict
		}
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
		var issued docstore.Effects
		out, issued, err = s.freeze(ctx, cur, is)
		eff.Add(issued)
		return eff, err
	})
	if err != nil {
		return inv, store.Problem(err, "invoice")
	}
	return s.archiveNew(ctx, out), nil
}

// TermsOf returns the payment terms in days: the draft's, else the customer's, else the default.
func TermsOf(cfg settings.Settings, customer, draft *int) int {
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
func (s *Service) freeze(ctx context.Context, cur Invoice, is issuance) (Invoice, docstore.Effects, error) {
	cur.Number, cur.Imported = is.number, is.imported
	cur.Status, cur.IssueDate, cur.Seller, cur.Buyer = StatusIssued, is.date.Format(time.DateOnly), &is.seller, &is.buyer
	if cur.Kind == KindInvoice {
		cur.DueDate = cmp.Or(is.due, is.date.AddDate(0, 0, is.terms).Format(time.DateOnly))
	}
	cur.Regime, cur.VATOnDebits = RegimeOf(is.buyer), is.cfg.VATOnDebits
	cur.Mentions = mentions(cur, is.cfg, is.terms)
	if !cur.Imported {
		cur.Transmission = s.newTransmission(cur.Regime)
	}
	cur.IssuedBy, cur.IssuedAt, cur.UpdatedAt = principal.FromContext(ctx).ID, &is.now, is.now
	cur.PDF = &PDF{State: PDFPending, NextAttemptAt: &is.now}
	cur.Version++
	cur.SearchTerms = s.Store.Index.Terms(cur.Texts()...)
	if err := store.Put(ctx, s.Store.Invoices, cur.ID, cur.Version, cur); err != nil {
		return cur, docstore.Effects{}, err
	}
	piece := ledger.Piece{Site: cur.SiteID, Date: cur.IssueDate, Year: is.fy, Ref: cur.Number, Settings: is.cfg,
		Label: strings.ToUpper(cur.Kind[:1]) + cur.Kind[1:] + " " + cur.Number, Source: ledger.Source{Kind: "invoice", ID: cur.ID}}
	entry := ledger.Sale(piece, AuxOf(is.buyer), cur.Totals, cur.Kind == KindCreditNote)
	if err := ledger.Post(ctx, s.Store, entry); err != nil {
		return cur, docstore.Effects{}, err
	}
	action := "issue"
	if cur.Imported {
		action = "import"
	}
	return cur, s.Effects(ctx, cur, EventIssued, action), nil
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
func (s *Service) credit(ctx context.Context, cn Invoice) (docstore.Effects, error) {
	orig, err := store.Live[Invoice](ctx, s.Store.Invoices, cn.CreditedInvoiceID,
		fmt.Errorf("invoice: credited invoice %s not found", cn.CreditedInvoiceID))
	if err != nil {
		return docstore.Effects{}, err
	}
	if cn.Totals.GrossCents > orig.Totals.GrossCents-orig.CreditedCents {
		return docstore.Effects{}, problem.Conflict("credit_exceeds_invoice", "the credit note exceeds the amount left to credit")
	}
	orig.CreditedCents += cn.Totals.GrossCents
	orig.settle()
	orig.Version++
	orig.UpdatedAt = s.Clock.Now()
	if err := store.Put(ctx, s.Store.Invoices, orig.ID, orig.Version, orig); err != nil {
		return docstore.Effects{}, err
	}
	return s.Effects(ctx, orig, EventCredited, "credit"), nil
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
	recovery := "40 € (articles L441-10 et D441-5 du Code de commerce)"
	if inv.Buyer != nil && !inv.Buyer.Professional { // the platforms require the mention on every invoice
		recovery = "non applicable aux particuliers"
	}
	out = append(out, Mention{"PMT", "Indemnité forfaitaire pour frais de recouvrement en cas de retard de paiement : " + recovery + "."})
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
