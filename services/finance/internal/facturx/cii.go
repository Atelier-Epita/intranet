// Package facturx produces Factur-X invoices: the UN/CEFACT CII XML (EN 16931 profile) and its
// embedding in the invoice PDF as a PDF/A-3 associated file (incremental update adding the
// attachment, the XMP metadata, an sRGB output intent and the catalog entries).
//
// The output validates as PDF/A-3B (veraPDF) and Factur-X EN 16931 (Mustang: XSD and
// Schematron) for the samples of the `validation` test harness (make validate-facturx); the
// XML is not validated at runtime and the PDF stays untagged (PDF/A-3B, not 3A/3U).
package facturx

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"strconv"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// Profile is the guideline identifier of the EN 16931 (COMFORT) profile.
const Profile = "urn:cen.eu:en16931:2017"

// VAT categories (UNTDID 5305) of lines at 0 % other than exempt.
const (
	ReverseCharge  = "AE"
	IntraCommunity = "K"
	Export         = "G"
)

// dueOnDebits (BT-8) tells that the VAT is due at the invoice date (UNTDID 2475 in CII).
const dueOnDebits = "5"

// FileName is the mandatory name of the embedded XML.
const FileName = "factur-x.xml"

const header = `<?xml version="1.0" encoding="UTF-8"?>
<rsm:CrossIndustryInvoice xmlns:rsm="urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100"` +
	` xmlns:qdt="urn:un:unece:uncefact:data:standard:QualifiedDataType:100"` +
	` xmlns:ram="urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100"` +
	` xmlns:udt="urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100">`

type writer struct{ b bytes.Buffer }

func (w *writer) open(tag string, attrs ...string) {
	w.b.WriteString("<" + tag)
	for i := 0; i+1 < len(attrs); i += 2 {
		w.b.WriteString(" " + attrs[i] + `="`)
		_ = xml.EscapeText(&w.b, []byte(attrs[i+1]))
		w.b.WriteString(`"`)
	}
	w.b.WriteString(">")
}

func (w *writer) close(tag string) { w.b.WriteString("</" + tag + ">") }

// leaf writes <tag attrs>value</tag>, skipping empty values.
func (w *writer) leaf(tag, value string, attrs ...string) {
	if value == "" {
		return
	}
	w.open(tag, attrs...)
	_ = xml.EscapeText(&w.b, []byte(value))
	w.close(tag)
}

// wrap writes <tag> fn() </tag>.
func (w *writer) wrap(tag string, fn func()) {
	w.open(tag)
	fn()
	w.close(tag)
}

func (w *writer) date(tag, udt string, d interface{ Format(string) string }) {
	w.wrap(tag, func() { w.leaf(udt+":DateTimeString", d.Format("20060102"), "format", "102") })
}

// category returns the VAT category code of a rate: standard (S), or for 0 % the one of the document
// (exempt by default).
func category(d doc.Document, rateBP int) string {
	if rateBP == 0 {
		return cmp.Or(d.Tax.ZeroCategory, "E")
	}
	return "S"
}

var unitCodes = map[string]string{
	"h": "HUR", "heure": "HUR", "jour": "DAY", "j": "DAY", "m": "MTR", "cm": "CMT", "mm": "MMT", "m2": "MTK", "m²": "MTK",
	"kg": "KGM", "g": "GRM", "l": "LTR", "ml": "MLT", "paire": "PR", "forfait": "C62", "piece": "C62", "pièce": "C62",
}

// UnitCode maps a free unit to UN/ECE recommendation 20 (C62 "one" by default).
func UnitCode(unit string) string {
	if c, ok := unitCodes[strings.ToLower(unit)]; ok {
		return c
	}
	return "C62"
}

// XML returns the CII XML of an invoice or credit note.
func XML(d doc.Document) []byte {
	w := &writer{}
	w.b.WriteString(header)
	w.wrap("rsm:ExchangedDocumentContext", func() {
		if d.Framework != "" {
			w.wrap("ram:BusinessProcessSpecifiedDocumentContextParameter", func() { w.leaf("ram:ID", d.Framework) })
		}
		w.wrap("ram:GuidelineSpecifiedDocumentContextParameter", func() { w.leaf("ram:ID", Profile) })
	})
	w.wrap("rsm:ExchangedDocument", func() {
		w.leaf("ram:ID", d.Number)
		w.leaf("ram:TypeCode", d.TypeCode)
		w.date("ram:IssueDateTime", "udt", d.IssueDate)
		notes := append([]doc.Note{{Code: doc.NoteGeneral, Text: d.Notes}}, d.Mentions...)
		for _, n := range append(notes, doc.Note{Code: doc.NoteProcess, Text: d.Processing}) {
			if n.Text != "" {
				w.wrap("ram:IncludedNote", func() { w.leaf("ram:Content", n.Text); w.leaf("ram:SubjectCode", n.Code) })
			}
		}
	})
	w.wrap("rsm:SupplyChainTradeTransaction", func() {
		for i, l := range d.Lines {
			line(w, d, i+1, l)
		}
		w.wrap("ram:ApplicableHeaderTradeAgreement", func() {
			party(w, "ram:SellerTradeParty", d.Seller, func() {
				if d.Seller.VATNumber == "" { // BR-FR-CO-16: the SIREN identifies a seller without VAT number
					w.wrap("ram:SpecifiedTaxRegistration", func() { w.leaf("ram:ID", d.Seller.SIRENOrSIRET(), "schemeID", "FC") })
				}
			})
			party(w, "ram:BuyerTradeParty", d.Buyer, nil)
		})
		w.wrap("ram:ApplicableHeaderTradeDelivery", func() {
			if d.Tax.ZeroCategory == IntraCommunity { // BR-IC-12: the country the goods are delivered to
				w.wrap("ram:ShipToTradeParty", func() {
					w.wrap("ram:PostalTradeAddress", func() { w.leaf("ram:CountryID", d.Buyer.Country) })
				})
			}
			// BT-72: the service date, or the issue date when the operation date is not distinct.
			w.wrap("ram:ActualDeliverySupplyChainEvent", func() { w.date("ram:OccurrenceDateTime", "udt", deliveryDate(d)) })
		})
		settlement(w, d)
	})
	w.close("rsm:CrossIndustryInvoice")
	return w.b.Bytes()
}

func line(w *writer, d doc.Document, n int, l money.Line) {
	w.wrap("ram:IncludedSupplyChainTradeLineItem", func() {
		w.wrap("ram:AssociatedDocumentLineDocument", func() { w.leaf("ram:LineID", strconv.Itoa(n)) })
		w.wrap("ram:SpecifiedTradeProduct", func() { w.leaf("ram:Name", l.Description) })
		w.wrap("ram:SpecifiedLineTradeAgreement", func() {
			w.wrap("ram:NetPriceProductTradePrice", func() { w.leaf("ram:ChargeAmount", money.Decimal(l.UnitPriceCents)) })
		})
		w.wrap("ram:SpecifiedLineTradeDelivery", func() {
			w.leaf("ram:BilledQuantity", money.Quantity(l.Quantity), "unitCode", UnitCode(l.Unit))
		})
		w.wrap("ram:SpecifiedLineTradeSettlement", func() {
			w.wrap("ram:ApplicableTradeTax", func() {
				w.leaf("ram:TypeCode", "VAT")
				w.leaf("ram:CategoryCode", category(d, l.VATRateBP))
				w.leaf("ram:RateApplicablePercent", money.RateDecimal(l.VATRateBP))
			})
			gross := money.LineNet(money.Line{Quantity: l.Quantity, UnitPriceCents: l.UnitPriceCents})
			if allowance := gross - l.NetCents; allowance != 0 {
				w.wrap("ram:SpecifiedTradeAllowanceCharge", func() {
					w.wrap("ram:ChargeIndicator", func() { w.leaf("udt:Indicator", "false") })
					w.leaf("ram:ActualAmount", money.Decimal(allowance))
					w.leaf("ram:Reason", "Remise")
				})
			}
			w.wrap("ram:SpecifiedTradeSettlementLineMonetarySummation", func() {
				w.leaf("ram:LineTotalAmount", money.Decimal(l.NetCents))
			})
		})
	})
}

func party(w *writer, tag string, p doc.Party, extra func()) {
	w.wrap(tag, func() {
		if len(p.SIRET) == 14 {
			w.leaf("ram:GlobalID", p.SIRET, "schemeID", "0009")
		}
		w.leaf("ram:Name", p.Name)
		if siren := p.SIRENOrSIRET(); siren != "" {
			w.wrap("ram:SpecifiedLegalOrganization", func() { w.leaf("ram:ID", siren, "schemeID", "0002") })
		}
		w.wrap("ram:PostalTradeAddress", func() {
			w.leaf("ram:PostcodeCode", p.PostalCode)
			w.leaf("ram:LineOne", p.Line1)
			w.leaf("ram:LineTwo", p.Line2)
			w.leaf("ram:CityName", p.City)
			country := p.Country
			if country == "" {
				country = "FR"
			}
			w.leaf("ram:CountryID", country)
		})
		if id, scheme := endpoint(p); id != "" {
			w.wrap("ram:URIUniversalCommunication", func() { w.leaf("ram:URIID", id, "schemeID", scheme) })
		}
		if p.VATNumber != "" {
			w.wrap("ram:SpecifiedTaxRegistration", func() { w.leaf("ram:ID", p.VATNumber, "schemeID", "VA") })
		}
		if extra != nil {
			extra()
		}
	})
}

// endpoint returns the electronic address of a party (BT-34/BT-49): its address in the French
// e-invoicing directory (EAS 0225, the SIREN by default) for French organisations, otherwise the
// e-mail address.
func endpoint(p doc.Party) (string, string) {
	if a := p.DirectoryAddress(); a != "" {
		return a, "0225"
	}
	if p.Email != "" {
		return p.Email, "EM"
	}
	return "", ""
}

func deliveryDate(d doc.Document) time.Time {
	if t, err := time.Parse("02/01/2006", d.ServiceDate); err == nil {
		return t
	}
	return d.IssueDate
}

func settlement(w *writer, d doc.Document) {
	w.wrap("ram:ApplicableHeaderTradeSettlement", func() {
		w.leaf("ram:InvoiceCurrencyCode", "EUR")
		if d.IBAN != "" {
			w.wrap("ram:SpecifiedTradeSettlementPaymentMeans", func() {
				w.leaf("ram:TypeCode", "58")
				w.wrap("ram:PayeePartyCreditorFinancialAccount", func() { w.leaf("ram:IBANID", d.IBAN) })
			})
		}
		for _, b := range d.Totals.Breakdown {
			w.wrap("ram:ApplicableTradeTax", func() {
				w.leaf("ram:CalculatedAmount", money.Decimal(b.VATCents))
				w.leaf("ram:TypeCode", "VAT")
				if b.RateBP == 0 {
					w.leaf("ram:ExemptionReason", d.VATExemptionReason)
				}
				w.leaf("ram:BasisAmount", money.Decimal(b.BaseCents))
				w.leaf("ram:CategoryCode", category(d, b.RateBP))
				if b.RateBP == 0 {
					w.leaf("ram:ExemptionReasonCode", d.Tax.ExemptionCode)
				} else if d.Tax.OnDebits {
					w.leaf("ram:DueDateTypeCode", dueOnDebits)
				}
				w.leaf("ram:RateApplicablePercent", money.RateDecimal(b.RateBP))
			})
		}
		if !d.DueDate.IsZero() {
			w.wrap("ram:SpecifiedTradePaymentTerms", func() { w.date("ram:DueDateDateTime", "udt", d.DueDate) })
		}
		w.wrap("ram:SpecifiedTradeSettlementHeaderMonetarySummation", func() {
			w.leaf("ram:LineTotalAmount", money.Decimal(d.Totals.NetCents))
			w.leaf("ram:TaxBasisTotalAmount", money.Decimal(d.Totals.NetCents))
			w.leaf("ram:TaxTotalAmount", money.Decimal(d.Totals.VATCents), "currencyID", "EUR")
			w.leaf("ram:GrandTotalAmount", money.Decimal(d.Totals.GrossCents))
			if d.PaidCents != 0 {
				w.leaf("ram:TotalPrepaidAmount", money.Decimal(d.PaidCents))
			}
			w.leaf("ram:DuePayableAmount", money.Decimal(d.DueCents()))
		})
		if d.PrecedingNumber != "" {
			w.wrap("ram:InvoiceReferencedDocument", func() {
				w.leaf("ram:IssuerAssignedID", d.PrecedingNumber)
				w.date("ram:FormattedIssueDateTime", "qdt", d.PrecedingDate)
			})
		}
	})
}
