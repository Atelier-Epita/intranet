// Package inbound reads the invoices received from suppliers: CII, UBL and Factur-X (EN 16931 and the
// French extensions). Only what helps to check and book an invoice is read; the original file stays
// the reference.
package inbound

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"errors"
	"math/big"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Atelier-Epita/intranet/services/finance/internal/facturx"
)

// ErrUnreadable is returned for data that is not a supported invoice.
var ErrUnreadable = errors.New("inbound: unreadable invoice")

const (
	maxLines = 200
	maxText  = 500
)

// Party is the seller or buyer of an invoice.
type Party struct {
	Name      string `bson:"name" json:"name"`
	SIREN     string `bson:"siren,omitempty" json:"siren,omitempty"`
	VATNumber string `bson:"vat_number,omitempty" json:"vat_number,omitempty"`
	Country   string `bson:"country,omitempty" json:"country,omitempty"`
	// Address is the address in the e-invoicing directory.
	Address string `bson:"address,omitempty" json:"electronic_address,omitempty"`
}

// DirectoryAddress returns the address of p in the e-invoicing directory, the SIREN by default.
func (p Party) DirectoryAddress() string { return cmp.Or(p.Address, p.SIREN) }

// Line is an invoice line. Quantities, prices and rates are the decimals of the invoice.
type Line struct {
	Description string `bson:"description" json:"description"`
	Quantity    string `bson:"quantity,omitempty" json:"quantity,omitempty"`
	UnitPrice   string `bson:"unit_price,omitempty" json:"unit_price,omitempty"`
	VATRate     string `bson:"vat_rate,omitempty" json:"vat_rate,omitempty"`
	NetCents    int64  `bson:"net_cents" json:"net_cents"`
}

// Invoice is an invoice received.
type Invoice struct {
	Number    string `bson:"number" json:"number"`
	TypeCode  string `bson:"type_code" json:"type_code"`
	IssueDate string `bson:"issue_date" json:"issue_date"`
	DueDate   string `bson:"due_date,omitempty" json:"due_date,omitempty"`
	Currency  string `bson:"currency" json:"currency"`
	// OrderReference is the purchase order number (BT-13), PrecedingNumber the invoice a credit note corrects.
	OrderReference  string `bson:"order_reference,omitempty" json:"order_reference,omitempty"`
	PrecedingNumber string `bson:"preceding_number,omitempty" json:"preceding_number,omitempty"`
	Seller          Party  `bson:"seller" json:"seller"`
	Buyer           Party  `bson:"buyer" json:"-"`
	Lines           []Line `bson:"lines" json:"lines"`
	NetCents        int64  `bson:"net_cents" json:"net_cents"`
	VATCents        int64  `bson:"vat_cents" json:"vat_cents"`
	GrossCents      int64  `bson:"gross_cents" json:"gross_cents"`
	DueCents        int64  `bson:"due_cents" json:"due_cents"`
	IBAN            string `bson:"iban,omitempty" json:"iban,omitempty"`
}

// creditNotes are the UNTDID 1001 codes of credit notes allowed in France.
var creditNotes = []string{"261", "262", "381", "396", "502", "503"}

// CreditNote reports whether inv is a credit note.
func (inv Invoice) CreditNote() bool { return slices.Contains(creditNotes, inv.TypeCode) }

// IsPDF reports whether data is a PDF file.
func IsPDF(data []byte) bool {
	return bytes.HasPrefix(bytes.TrimSpace(data[:min(len(data), 1024)]), []byte("%PDF-"))
}

// Parse reads an invoice, whatever its format.
func Parse(data []byte) (Invoice, error) {
	if IsPDF(data) {
		x, err := facturx.Extract(data)
		if err != nil {
			return Invoice{}, errors.Join(ErrUnreadable, err)
		}
		data = x
	}
	var inv Invoice
	root, err := rootName(data)
	switch {
	case err != nil:
	case root == "CrossIndustryInvoice":
		var d cii
		if err = xml.Unmarshal(data, &d); err == nil {
			inv = d.invoice()
		}
	case root == "Invoice" || root == "CreditNote":
		var d ubl
		if err = xml.Unmarshal(data, &d); err == nil {
			inv = d.invoice()
		}
	default:
		err = errors.New("unknown document " + root)
	}
	if err != nil {
		return Invoice{}, errors.Join(ErrUnreadable, err)
	}
	if inv.Number == "" || inv.IssueDate == "" || inv.Seller.Name == "" {
		return Invoice{}, errors.Join(ErrUnreadable, errors.New("number, issue date or seller missing"))
	}
	return inv, nil
}

func rootName(data []byte) (string, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		if e, ok := tok.(xml.StartElement); ok {
			return e.Name.Local, nil
		}
	}
}

// id is an identifier with its scheme.
type id struct {
	Value  string `xml:",chardata"`
	Scheme string `xml:"schemeID,attr"`
}

func byScheme(ids []id, schemes ...string) string {
	for _, i := range ids {
		for _, s := range schemes {
			if i.Scheme == s {
				return text(i.Value)
			}
		}
	}
	return ""
}

// text trims s and cuts what is unreasonably long.
func text(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxText {
		s = string([]rune(s)[:maxText]) + "…"
	}
	return s
}

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return text(s[0])
}

// maxCents bounds the amounts read.
var maxCents = big.NewInt(1e15)

// cents converts a decimal amount, rounded half away from zero; 0 when it is not a number.
func cents(s string) int64 {
	s = strings.TrimSpace(s)
	if len(s) > 40 || strings.ContainsAny(s, "eE/") {
		return 0
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return 0
	}
	r.Mul(r, big.NewRat(100, 1))
	n := new(big.Int).Mul(new(big.Int).Abs(r.Num()), big.NewInt(2))
	n.Add(n, r.Denom()).Quo(n, new(big.Int).Mul(r.Denom(), big.NewInt(2)))
	if n.Cmp(maxCents) > 0 {
		return 0
	}
	return n.Int64() * int64(r.Sign())
}

// day converts a CII (20260131) or UBL (2026-01-31) date; "" when it is neither.
func day(s string) string {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"20060102", time.DateOnly} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format(time.DateOnly)
		}
	}
	return ""
}
