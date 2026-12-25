// Package invoice implements invoices and credit notes: drafts, issuance with gap-free numbering
// per site and year (in the issuing transaction, with the sales journal entry), immutability
// after issuance, settlement by payments and credit notes, PDF/Factur-X archiving.
package invoice

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// Kinds.
const (
	KindInvoice    = "invoice"
	KindCreditNote = "credit_note"
)

// Statuses. "paid" means settled (payments and credit notes).
const (
	StatusDraft         = "draft"
	StatusIssued        = "issued"
	StatusPartiallyPaid = "partially_paid"
	StatusPaid          = "paid"
)

// OperationCategories lists the operation natures (mandatory mention of the 2026 e-invoicing reform).
var OperationCategories = []string{"goods", "services", "mixed"}

// PDF archiving states.
const (
	PDFPending = "pending"
	PDFReady   = "ready"
)

// Seller is the seller identity frozen at issuance.
type Seller struct {
	Name      string `bson:"name" json:"name"`
	SIRET     string `bson:"siret" json:"siret"`
	VATNumber string `bson:"vat_number" json:"vat_number"`
	Address   string `bson:"address" json:"address"`
	Email     string `bson:"email,omitempty" json:"email,omitempty"`
	// ElectronicAddress is the address in the e-invoicing directory, the SIREN when empty.
	ElectronicAddress string `bson:"electronic_address,omitempty" json:"electronic_address,omitempty"`
	IBAN              string `bson:"iban,omitempty" json:"iban,omitempty"`
	BIC               string `bson:"bic,omitempty" json:"bic,omitempty"`
}

// Buyer is the customer identity frozen at issuance; for individuals (Sealed) the name,
// address and email are encrypted with the customer key.
type Buyer struct {
	CustomerID string        `bson:"customer_id" json:"customer_id"`
	Kind       string        `bson:"kind" json:"kind"`
	Name       string        `bson:"name" json:"name"`
	SIREN      string        `bson:"siren,omitempty" json:"siren,omitempty"`
	SIRET      string        `bson:"siret,omitempty" json:"siret,omitempty"`
	VATNumber  string        `bson:"vat_number,omitempty" json:"vat_number,omitempty"`
	Address    party.Address `bson:"address" json:"address"`
	Email      string        `bson:"email,omitempty" json:"email,omitempty"`
	// ElectronicAddress is the address in the e-invoicing directory, the SIREN when empty.
	ElectronicAddress string `bson:"electronic_address,omitempty" json:"electronic_address,omitempty"`
	AccountCode       string `bson:"account_code" json:"account_code"`
	Professional      bool   `bson:"professional" json:"professional"`
	Sealed            bool   `bson:"sealed" json:"-"`
}

// BuyerOf returns the identity of a customer, in clear.
func BuyerOf(c party.Party) Buyer {
	b := Buyer{CustomerID: c.ID, Kind: c.Kind, Name: c.Name, SIREN: c.SIREN, SIRET: c.SIRET, VATNumber: c.VATNumber,
		Address: c.Address, ElectronicAddress: c.ElectronicAddress, AccountCode: c.AccountCode, Professional: c.Professional(), Sealed: c.Sealed}
	if len(c.Emails) > 0 {
		b.Email = c.Emails[0]
	}
	return b
}

// convert applies fn (seal or open) to the fields encrypted for individuals.
func (b *Buyer) convert(ctx context.Context, fn func(ctx context.Context, subject, field, s string) (string, error)) error {
	if !b.Sealed {
		return nil
	}
	a := &b.Address
	for name, f := range map[string]*string{"name": &b.Name, "email": &b.Email, "address.line1": &a.Line1,
		"address.line2": &a.Line2, "address.postal_code": &a.PostalCode, "address.city": &a.City} {
		v, err := fn(ctx, b.CustomerID, "buyer."+name, *f)
		if err != nil {
			return err
		}
		*f = v
	}
	return nil
}

// Party returns the printable party of b.
func (b Buyer) Party() doc.Party {
	a := b.Address
	return doc.Party{Name: b.Name, SIREN: b.SIREN, SIRET: b.SIRET, VATNumber: b.VATNumber, Line1: a.Line1, Line2: a.Line2,
		PostalCode: a.PostalCode, City: a.City, Country: a.Country, Email: b.Email, ElectronicAddress: b.ElectronicAddress}
}

// Mention is a legal mention with its UNTDID 4451 subject code.
type Mention struct {
	Code string `bson:"code" json:"code"`
	Text string `bson:"text" json:"text"`
}

// PDF is the archiving state of the issued document.
type PDF struct {
	State         string     `bson:"state" json:"state"`
	FileID        string     `bson:"file_id,omitempty" json:"file_id,omitempty"`
	SHA256        string     `bson:"sha256,omitempty" json:"sha256,omitempty"`
	FacturX       bool       `bson:"facturx" json:"facturx"`
	Attempts      int        `bson:"attempts" json:"attempts"`
	LastError     string     `bson:"last_error,omitempty" json:"last_error,omitempty"`
	NextAttemptAt *time.Time `bson:"next_attempt_at,omitempty" json:"-"`
}

// Invoice is an invoice or credit note.
type Invoice struct {
	ID         string `bson:"_id" json:"id"`
	Version    int64  `bson:"version" json:"version"`
	SiteID     string `bson:"site_id" json:"site_id"`
	ProjectID  string `bson:"project_id,omitempty" json:"project_id,omitempty"`
	QuoteID    string `bson:"quote_id,omitempty" json:"quote_id,omitempty"`
	OrderID    string `bson:"order_id,omitempty" json:"order_id,omitempty"`
	CustomerID string `bson:"customer_id" json:"customer_id"`
	Kind       string `bson:"kind" json:"kind"`
	Status     string `bson:"status" json:"status"`
	// Imported marks an invoice issued elsewhere and migrated with its original number and dates.
	Imported          bool         `bson:"imported,omitempty" json:"imported,omitempty"`
	Number            string       `bson:"number,omitempty" json:"number,omitempty"`
	CreditedInvoiceID string       `bson:"credited_invoice_id,omitempty" json:"credited_invoice_id,omitempty"`
	CreditedNumber    string       `bson:"credited_number,omitempty" json:"credited_number,omitempty"`
	CreditedIssueDate string       `bson:"credited_issue_date,omitempty" json:"credited_issue_date,omitempty"`
	Subject           string       `bson:"subject" json:"subject"`
	Lines             []money.Line `bson:"lines" json:"lines"`
	Totals            money.Totals `bson:"totals" json:"totals"`
	GrossCents        int64        `bson:"gross_cents" json:"-"`
	// Print is how the PDF shows the lines, frozen with them.
	Print              layout.Print `bson:"print" json:"print"`
	Notes              string       `bson:"notes,omitempty" json:"notes,omitempty"`
	ServiceDate        string       `bson:"service_date,omitempty" json:"service_date,omitempty"`
	OperationCategory  string       `bson:"operation_category" json:"operation_category"`
	VATExemptionReason string       `bson:"vat_exemption_reason,omitempty" json:"vat_exemption_reason,omitempty"`
	PaymentTermsDays   *int         `bson:"payment_terms_days,omitempty" json:"payment_terms_days,omitempty"`
	// Regime is how the tax administration learns about the invoice, frozen at issuance (empty for the
	// invoices issued before the e-invoicing reform was supported).
	Regime string `bson:"regime,omitempty" json:"regime,omitempty"`
	// VATOnDebits is the VAT option of the seller, frozen at issuance.
	VATOnDebits  bool          `bson:"vat_on_debits,omitempty" json:"vat_on_debits,omitempty"`
	Transmission *Transmission `bson:"transmission,omitempty" json:"transmission,omitempty"`
	// Collected lists the payments received, for their e-reporting.
	Collected []Collection `bson:"collected,omitempty" json:"-"`
	// Signature is a signed copy, only on invoices signed before their signature was removed.
	Signature     *esign.Signature `bson:"signature,omitempty" json:"signature,omitempty"`
	IssueDate     string           `bson:"issue_date,omitempty" json:"issue_date,omitempty"`
	DueDate       string           `bson:"due_date,omitempty" json:"due_date,omitempty"`
	PaidCents     int64            `bson:"paid_cents" json:"paid_cents"`
	CreditedCents int64            `bson:"credited_cents" json:"credited_cents"`
	// ProvisionalPaidCents is what provisionally matched bank transactions would settle (never stored).
	ProvisionalPaidCents int64               `bson:"-" json:"provisional_paid_cents,omitempty"`
	Seller               *Seller             `bson:"seller,omitempty" json:"seller,omitempty"`
	Buyer                *Buyer              `bson:"buyer,omitempty" json:"buyer,omitempty"`
	Mentions             []Mention           `bson:"mentions,omitempty" json:"mentions,omitempty"`
	PDF                  *PDF                `bson:"pdf,omitempty" json:"pdf,omitempty"`
	SearchTerms          []string            `bson:"search_terms" json:"-"`
	CreatedBy            string              `bson:"created_by" json:"created_by"`
	IssuedBy             string              `bson:"issued_by,omitempty" json:"issued_by,omitempty"`
	CreatedAt            time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt            time.Time           `bson:"updated_at" json:"updated_at"`
	IssuedAt             *time.Time          `bson:"issued_at,omitempty" json:"issued_at,omitempty"`
	DeletedAt            *time.Time          `bson:"deleted_at" json:"-"`
	Capabilities         access.Capabilities `bson:"-" json:"capabilities,omitempty"`
}

// ARN returns the identifier of inv.
func (inv Invoice) ARN() arn.ARN { return access.ARN(access.TypeInvoice, inv.SiteID, inv.ID) }

// Parents returns the authz parents of inv (site, project).
func (inv Invoice) Parents() []arn.ARN { return access.Parents(inv.SiteID, inv.ProjectID) }

// Texts returns the searchable texts of inv (number, subject, credited invoice number).
func (inv Invoice) Texts() []string { return []string{inv.Number, inv.Subject, inv.CreditedNumber} }

// Issued reports whether inv has been issued (immutable).
func (inv Invoice) Issued() bool { return inv.Status != StatusDraft }

// DueCents returns the amount left to settle.
func (inv Invoice) DueCents() int64 { return inv.Totals.GrossCents - inv.PaidCents - inv.CreditedCents }

// settle recomputes the status of an issued invoice from its payments and credit notes.
func (inv *Invoice) settle() {
	switch {
	case inv.DueCents() <= 0:
		inv.Status = StatusPaid
	case inv.PaidCents+inv.CreditedCents > 0:
		inv.Status = StatusPartiallyPaid
	default:
		inv.Status = StatusIssued
	}
}

// Input holds the editable fields of a draft.
type Input struct {
	SiteID     string       `json:"site_id"`
	ProjectID  string       `json:"project_id"`
	CustomerID string       `json:"customer_id"`
	Subject    string       `json:"subject"`
	Lines      []money.Line `json:"lines"`
	// Print keeps its value when missing (at creation, the default one).
	Print              *layout.Print `json:"print"`
	Notes              string        `json:"notes"`
	ServiceDate        string        `json:"service_date"`
	OperationCategory  string        `json:"operation_category"`
	VATExemptionReason string        `json:"vat_exemption_reason"`
	PaymentTermsDays   *int          `json:"payment_terms_days"`
	// OrderID links a new invoice to its sales order (set at creation only).
	OrderID string `json:"order_id"`
}

// apply validates in and copies it onto the draft inv.
func (inv *Invoice) apply(in Input) error {
	f := valid.Fields(money.Validate(in.Lines, false))
	in.Subject, in.Notes = strings.TrimSpace(in.Subject), strings.TrimSpace(in.Notes)
	in.VATExemptionReason = strings.TrimSpace(in.VATExemptionReason)
	in.OperationCategory = cmp.Or(in.OperationCategory, "services")
	f.Check(arn.ValidSlug(in.SiteID), "site_id", "invalid")
	f.Check(valid.OptionalID(in.ProjectID), "project_id", "invalid")
	f.Check(valid.OptionalID(in.CustomerID), "customer_id", "invalid")
	f.Check(valid.OptionalID(in.OrderID), "order_id", "invalid")
	f.Check(valid.Max(in.Subject, 300), "subject", "max")
	f.Check(valid.Max(in.Notes, 2000), "notes", "max")
	f.Check(in.Print == nil || in.Print.Valid(), "print.options", "oneof")
	f.Check(in.ServiceDate == "" || valid.Date(in.ServiceDate), "service_date", "date")
	f.Check(slices.Contains(OperationCategories, in.OperationCategory), "operation_category", "oneof")
	f.Check(valid.Max(in.VATExemptionReason, 300), "vat_exemption_reason", "max")
	f.Check(in.PaymentTermsDays == nil || (*in.PaymentTermsDays >= 0 && *in.PaymentTermsDays <= 60), "payment_terms_days", "range")
	if err := f.Err(); err != nil {
		return err
	}
	inv.SiteID, inv.ProjectID, inv.CustomerID, inv.Subject = in.SiteID, in.ProjectID, in.CustomerID, in.Subject
	inv.Lines, inv.Notes, inv.ServiceDate = in.Lines, in.Notes, in.ServiceDate
	inv.OperationCategory, inv.VATExemptionReason, inv.PaymentTermsDays = in.OperationCategory, in.VATExemptionReason, in.PaymentTermsDays
	if inv.Lines == nil {
		inv.Lines = []money.Line{}
	}
	money.AssignIDs(inv.Lines)
	inv.Totals = money.Compute(inv.Lines)
	inv.Print = inv.Print.OrDefault()
	if in.Print != nil {
		inv.Print = in.Print.OrDefault()
	}
	inv.GrossCents = inv.Totals.GrossCents
	return nil
}
