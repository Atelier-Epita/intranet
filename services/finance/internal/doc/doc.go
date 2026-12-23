// Package doc is the neutral model of a commercial document (quote, invoice, credit note)
// shared by the PDF renderer, the quote templates and the Factur-X (CII) generator.
package doc

import (
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// UNTDID 1001 document type codes.
const (
	TypeInvoice    = "380"
	TypeCreditNote = "381"
	TypeQuote      = "" // quotes have no e-invoicing type
)

// Party is a seller or buyer as printed.
type Party struct {
	Name       string
	SIREN      string
	SIRET      string
	VATNumber  string
	Line1      string
	Line2      string
	PostalCode string
	City       string
	Country    string
	Email      string
}

// SIRENOrSIRET returns the SIREN (legal registration) derived from the SIRET when missing.
func (p Party) SIRENOrSIRET() string {
	if p.SIREN != "" {
		return p.SIREN
	}
	if len(p.SIRET) >= 9 {
		return p.SIRET[:9]
	}
	return ""
}

// AddressLines returns the printable address lines.
func (p Party) AddressLines() []string {
	out := []string{}
	for _, l := range []string{p.Line1, p.Line2, strings.TrimSpace(p.PostalCode + " " + p.City)} {
		if l != "" {
			out = append(out, l)
		}
	}
	if p.Country != "" && p.Country != "FR" {
		out = append(out, p.Country)
	}
	return out
}

// Note subject codes (UNTDID 4451) used for the French mandatory mentions.
const (
	NoteGeneral  = "AAI" // general information
	NotePenalty  = "PMD" // late payment penalties
	NoteRecovery = "PMT" // fixed recovery fee
	NoteDiscount = "AAB" // early payment discount
	NoteLegal    = "ABL" // legal information (seller registration, VAT regime)
)

// Status is a printed document status; the zero value prints none.
type Status struct {
	Label string
	// Positive prints it in green.
	Positive bool
}

// Note is a printed mention with its subject code.
type Note struct {
	Code string
	Text string
}

// Document is a quote, invoice or credit note ready to render.
type Document struct {
	TypeCode string
	// Title is the printed heading ("FACTURE", "AVOIR", "DEVIS").
	Title     string
	Number    string
	IssueDate time.Time
	// DueDate is the payment due date (invoices) or the validity date (quotes).
	DueDate     time.Time
	ServiceDate string
	Subject     string
	Seller      Party
	Buyer       Party
	Lines       []money.Line
	// Print is how the lines are printed; the e-invoicing data does not depend on it.
	Print layout.Print
	// Pictures are the pictures that could be read, by figure key; the others are only named.
	Pictures  map[string]layout.Picture
	Totals    money.Totals
	PaidCents int64
	Notes     string
	// Mentions are the legal mentions printed at the bottom (and exported as CII notes).
	Mentions []Note
	// PrecedingNumber and PrecedingDate reference the invoice a credit note corrects.
	PrecedingNumber    string
	PrecedingDate      time.Time
	VATExemptionReason string
	IBAN               string
	BIC                string
	// Status is the printed status, PaymentDays and LatePenalty the payment conditions (quotes only).
	Status      Status
	PaymentDays int
	LatePenalty string
	// Draft prints a "BROUILLON" watermark (previews of unissued documents).
	Draft bool
}

// DueCents returns the amount left to pay.
func (d Document) DueCents() int64 { return d.Totals.GrossCents - d.PaidCents }

// Layout returns the lines as they are printed.
func (d Document) Layout() layout.Layout { return layout.Of(d.Lines, d.Print) }
