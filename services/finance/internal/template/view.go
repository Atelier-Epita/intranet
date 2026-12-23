package template

import (
	"strconv"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// View is the quote as templates read it (data.json). Stored templates depend on it: fields may be
// added, never renamed or removed. Every text is ready to print, "" when it does not apply.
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

// Line is a quote line: Title is the first line of its description, Details the others.
type Line struct {
	Title     string `json:"title"`
	Details   string `json:"details"`
	Unit      string `json:"unit"`
	Quantity  string `json:"quantity"`
	UnitPrice string `json:"unit_price"`
	Discount  string `json:"discount"`
	VATRate   string `json:"vat_rate"`
	Total     string `json:"total"`
}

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
		Notes: d.Notes, Seller: partyOf(d.Seller), Buyer: partyOf(d.Buyer), Lines: make([]Line, len(d.Lines)),
		Totals:  Totals{Net: money.EUR(d.Totals.NetCents), VAT: []VAT{}, Gross: money.EUR(d.Totals.GrossCents)},
		Payment: Payment{Delay: delay(d.PaymentDays), LatePenalty: d.LatePenalty}, VATExemption: d.VATExemptionReason, Bank: bankOf(d)}
	if d.Status.Label != "" {
		v.Status = &Status{Label: d.Status.Label, Positive: d.Status.Positive}
	}
	taxed := d.Totals.VATCents != 0
	for i, l := range d.Lines {
		title, details, _ := strings.Cut(l.Description, "\n")
		v.Lines[i] = Line{Title: title, Details: strings.TrimSpace(details), Unit: l.Unit, UnitPrice: money.EUR(l.UnitPriceCents),
			Quantity: strings.Replace(money.Quantity(l.Quantity), ".", ",", 1), Total: money.EUR(l.NetCents)}
		if l.DiscountBP > 0 {
			v.Lines[i].Discount = "Remise " + money.Rate(l.DiscountBP)
		}
		if taxed {
			v.Lines[i].VATRate = "TVA " + money.Rate(l.VATRateBP)
		}
	}
	if taxed {
		for _, b := range d.Totals.Breakdown {
			v.Totals.VAT = append(v.Totals.VAT, VAT{Rate: money.Rate(b.RateBP), Base: money.EUR(b.BaseCents), VAT: money.EUR(b.VATCents)})
		}
	}
	return v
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

// Samples returns the fictitious quotes every template must print: an ordinary one, shown to staff,
// and a draft that uses every field over several pages, then the smallest one possible.
func Samples() []View {
	day := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	seller := doc.Party{Name: "L'Atelier (démo)", SIRET: "12345678900012", VATNumber: "FR12123456789", Line1: "14-16 rue Voltaire",
		PostalCode: "94270", City: "Le Kremlin-Bicêtre", Country: "FR", Email: "tresorerie@example.org"}
	lines := []money.Line{
		{Description: "Broderie logo personnalisé\nPrestation de service", Quantity: 1000, Unit: "unité", UnitPriceCents: 1500, VATRateBP: 2000},
		{Description: "Découpe laser contreplaqué 3 mm", Quantity: 2500, Unit: "h", UnitPriceCents: 4500, VATRateBP: 2000, DiscountBP: 1000},
	}
	usual := doc.Document{Number: "D-DEMO-2026-0001", Status: doc.Status{Label: "SIGNÉ", Positive: true}, IssueDate: day, DueDate: day.AddDate(0, 1, 0),
		Subject: "Devis de démonstration", Seller: seller, Lines: lines, PaymentDays: 30, LatePenalty: "3 fois le taux légal",
		Buyer: doc.Party{Name: "Camille Durand", Line1: "1 rue de la Paix", PostalCode: "75002", City: "Paris", Country: "FR"},
		IBAN:  "FR7630006000011234567890189", BIC: "AGRIFRPP"}
	usual.Totals = money.Compute(usual.Lines)

	full := usual
	full.Draft, full.Status, full.Number = true, doc.Status{}, ""
	full.Buyer.SIREN, full.Buyer.VATNumber, full.Buyer.Country = "987654321", "BE0123456789", "BE"
	full.Notes, full.LatePenalty = strings.Repeat("Une note assez longue. ", 60), strings.Repeat("pénalité ", 25)
	full.VATExemptionReason = "TVA non applicable, art. 293 B du CGI"
	full.Lines = nil
	for range 20 {
		full.Lines = append(full.Lines, lines...)
		full.Lines = append(full.Lines, money.Line{Description: strings.Repeat("Description longue ", 15), Quantity: 1000, UnitPriceCents: 12345678, VATRateBP: 550})
	}
	full.Totals = money.Compute(full.Lines)

	least := doc.Document{Draft: true, IssueDate: day, DueDate: day, Lines: []money.Line{}}
	return []View{ViewOf(usual), ViewOf(full), ViewOf(least)}
}
