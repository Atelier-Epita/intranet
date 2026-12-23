package template

import (
	"strconv"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// View is the quote as templates read it (data.json). Stored templates depend on it: fields may be
// added, never renamed or removed. Every text is ready to print, "" when it does not apply.
//
// A template that only knows the first fields of Line, and prints Lines one after the other, still
// prints a correct quote: whatever the layout, the totals of Lines add up to the total of the quote,
// no amount is repeated, and Details holds the personalisation. It only misses the indentation, the
// "Options" heading and the pictures.
type View struct {
	Draft        bool    `json:"draft"`
	Number       string  `json:"number"`
	Status       *Status `json:"status"`
	IssueDate    string  `json:"issue_date"`
	ValidUntil   string  `json:"valid_until"`
	Subject      string  `json:"subject"`
	Notes        string  `json:"notes"`
	Seller       Party   `json:"seller"`
	Buyer        Party   `json:"buyer"`
	Lines        []Line  `json:"lines"`
	Totals       Totals  `json:"totals"`
	Payment      Payment `json:"payment"`
	VATExemption string  `json:"vat_exemption"`
	Bank         *Bank   `json:"bank"`
	// Pictures are the pictures of the lines, each one once.
	Pictures []Picture `json:"pictures"`
}

// Status is the printed status; absent on drafts and on the copy to sign.
type Status struct {
	Label    string `json:"label"`
	Positive bool   `json:"positive"`
}

// Party is the seller or the customer.
type Party struct {
	Name      string   `json:"name"`
	Address   []string `json:"address"`
	SIREN     string   `json:"siren"`
	SIRET     string   `json:"siret"`
	VATNumber string   `json:"vat_number"`
	Email     string   `json:"email"`
}

// Line is a quote line. Title is the first line of its description; Details the others, then the
// bundle components and the personalisation.
type Line struct {
	Title     string `json:"title"`
	Details   string `json:"details"`
	Unit      string `json:"unit"`
	Quantity  string `json:"quantity"`
	UnitPrice string `json:"unit_price"`
	Discount  string `json:"discount"`
	VATRate   string `json:"vat_rate"`
	Total     string `json:"total"`
	// Number is the printed number: "1", "1.2".
	Number string `json:"number"`
	// Level is the depth in the tree, 0 for a root line and in the summary.
	Level int `json:"level"`
	// Section is "options" for the summed-up options, which follow the other lines.
	Section string `json:"section"`
	// FullDetails is Details without its length limit, for rows that may break across pages.
	FullDetails string `json:"full_details"`
}

// Picture is a picture of the lines.
type Picture struct {
	// File is the path of the JPEG, "" when it can only be named.
	File string `json:"file"`
	Name string `json:"name"`
	// Lines tells where it is used: "lignes 1, 2".
	Lines string `json:"lines"`

	data []byte
}

// pictureDir holds the pictures of the quote, next to main.typ.
const pictureDir = "quote-pictures/"

// Totals are the totals; VAT is empty when no line bears VAT.
type Totals struct {
	Net   string `json:"net"`
	VAT   []VAT  `json:"vat"`
	Gross string `json:"gross"`
}

// VAT is the VAT of one rate.
type VAT struct {
	Rate string `json:"rate"`
	Base string `json:"base"`
	VAT  string `json:"vat"`
}

// Payment holds the payment conditions.
type Payment struct {
	Delay       string `json:"delay"`
	LatePenalty string `json:"late_penalty"`
}

// Bank holds the bank details; RIB only for a French IBAN.
type Bank struct {
	Holder string `json:"holder"`
	RIB    string `json:"rib"`
	IBAN   string `json:"iban"`
	BIC    string `json:"bic"`
}

// ViewOf returns the view of a quote.
func ViewOf(d doc.Document) View {
	v := View{Draft: d.Draft, Number: d.Number, IssueDate: date(d.IssueDate), ValidUntil: date(d.DueDate), Subject: d.Subject,
		Notes: d.Notes, Seller: partyOf(d.Seller), Buyer: partyOf(d.Buyer), Lines: []Line{}, Pictures: []Picture{},
		Totals:  Totals{Net: money.EUR(d.Totals.NetCents), VAT: []VAT{}, Gross: money.EUR(d.Totals.GrossCents)},
		Payment: Payment{Delay: delay(d.PaymentDays), LatePenalty: d.LatePenalty}, VATExemption: d.VATExemptionReason, Bank: bankOf(d)}
	if d.Status.Label != "" {
		v.Status = &Status{Label: d.Status.Label, Positive: d.Status.Positive}
	}
	taxed := d.Totals.VATCents != 0
	lay := d.Layout()
	for _, r := range lay.Rows {
		v.Lines = append(v.Lines, lineOf(r, "", taxed))
	}
	for _, r := range lay.Options {
		v.Lines = append(v.Lines, lineOf(r, sectionOptions, taxed))
	}
	for _, f := range lay.Figures {
		p := Picture{Name: f.File.Name, Lines: f.Lines()}
		if pic, ok := d.Pictures[f.Key]; ok {
			p.File, p.data = pictureDir+strconv.Itoa(len(v.Pictures)+1)+".jpg", pic.JPEG
		}
		v.Pictures = append(v.Pictures, p)
	}
	if taxed {
		for _, b := range d.Totals.Breakdown {
			v.Totals.VAT = append(v.Totals.VAT, VAT{Rate: money.Rate(b.RateBP), Base: money.EUR(b.BaseCents), VAT: money.EUR(b.VATCents)})
		}
	}
	return v
}

const sectionOptions = "options"

func lineOf(r layout.Row, section string, taxed bool) Line {
	l := r.Line
	title, details, _ := strings.Cut(l.Description, "\n")
	texts := r.Texts
	if details = strings.TrimSpace(details); details != "" {
		texts = append([]string{details}, texts...)
	}
	full := strings.Join(texts, "\n")
	out := Line{Title: title, Details: shorten(full), FullDetails: full, Unit: l.Unit, UnitPrice: money.EUR(l.UnitPriceCents),
		Quantity: layout.Quantity(l.Quantity), Total: money.EUR(l.NetCents), Number: r.Number, Level: r.Level, Section: section}
	if l.DiscountBP > 0 {
		out.Discount = "Remise " + money.Rate(l.DiscountBP)
	}
	if taxed {
		out.VATRate = "TVA " + money.Rate(l.VATRateBP)
	}
	return out
}

// Limits of Details: a table row that cannot break must fit on a page.
const (
	maxDetails     = 3000
	maxDetailLines = 40
)

func shorten(s string) string {
	short := s
	if lines := strings.SplitN(s, "\n", maxDetailLines+1); len(lines) > maxDetailLines {
		short = strings.Join(lines[:maxDetailLines], "\n")
	}
	if r := []rune(short); len(r) > maxDetails {
		short = string(r[:maxDetails])
	}
	if short != s {
		short += "…"
	}
	return short
}

func date(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("02/01/2006")
}

// partyOf prints the country too, France included.
func partyOf(p doc.Party) Party {
	lines := p.AddressLines()
	switch {
	case p.Country != "FR":
	case len(lines) == 0:
		lines = []string{"France"}
	default:
		lines[len(lines)-1] += " France"
	}
	return Party{Name: p.Name, Address: lines, SIREN: p.SIRENOrSIRET(), SIRET: p.SIRET, VATNumber: p.VATNumber, Email: p.Email}
}

func delay(days int) string {
	switch days {
	case 0:
		return "À réception de la facture"
	case 1:
		return "1 jour"
	}
	return strconv.Itoa(days) + " jours"
}

func bankOf(d doc.Document) *Bank {
	iban := d.IBAN
	if iban == "" {
		return nil
	}
	b := &Bank{Holder: d.Seller.Name, BIC: d.BIC}
	if strings.HasPrefix(iban, "FR") && len(iban) == 27 {
		b.RIB = strings.Join([]string{iban[4:9], iban[9:14], iban[14:25], iban[25:]}, " ")
	}
	var groups []string
	for i := 0; i < len(iban); i += 4 {
		groups = append(groups, iban[i:min(i+4, len(iban))])
	}
	b.IBAN = strings.Join(groups, " ")
	return b
}
