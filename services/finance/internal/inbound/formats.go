package inbound

import (
	"cmp"
	"slices"
	"strings"
)

type ciiParty struct {
	Name    string `xml:"Name"`
	Legal   []id   `xml:"SpecifiedLegalOrganization>ID"`
	Country string `xml:"PostalTradeAddress>CountryID"`
	Address []id   `xml:"URIUniversalCommunication>URIID"`
	Tax     []id   `xml:"SpecifiedTaxRegistration>ID"`
}

func (p ciiParty) party() Party {
	return Party{Name: text(p.Name), SIREN: byScheme(p.Legal, "0002"), VATNumber: byScheme(p.Tax, "VA"), Country: text(p.Country),
		Address: byScheme(p.Address, "0225")}
}

// cii is a UN/CEFACT Cross Industry Invoice. Elements are matched by local name, whatever the prefixes.
type cii struct {
	Number   string `xml:"ExchangedDocument>ID"`
	TypeCode string `xml:"ExchangedDocument>TypeCode"`
	Date     string `xml:"ExchangedDocument>IssueDateTime>DateTimeString"`
	Trade    struct {
		Lines []struct {
			Name     string `xml:"SpecifiedTradeProduct>Name"`
			Price    string `xml:"SpecifiedLineTradeAgreement>NetPriceProductTradePrice>ChargeAmount"`
			Quantity string `xml:"SpecifiedLineTradeDelivery>BilledQuantity"`
			Rate     string `xml:"SpecifiedLineTradeSettlement>ApplicableTradeTax>RateApplicablePercent"`
			Net      string `xml:"SpecifiedLineTradeSettlement>SpecifiedTradeSettlementLineMonetarySummation>LineTotalAmount"`
		} `xml:"IncludedSupplyChainTradeLineItem"`
		Agreement struct {
			Seller ciiParty `xml:"SellerTradeParty"`
			Buyer  ciiParty `xml:"BuyerTradeParty"`
			Order  string   `xml:"BuyerOrderReferencedDocument>IssuerAssignedID"`
		} `xml:"ApplicableHeaderTradeAgreement"`
		Settlement struct {
			Currency  string   `xml:"InvoiceCurrencyCode"`
			IBAN      []string `xml:"SpecifiedTradeSettlementPaymentMeans>PayeePartyCreditorFinancialAccount>IBANID"`
			Due       []string `xml:"SpecifiedTradePaymentTerms>DueDateDateTime>DateTimeString"`
			Preceding []string `xml:"InvoiceReferencedDocument>IssuerAssignedID"`
			Sum       struct {
				Net string `xml:"TaxBasisTotalAmount"`
				VAT []struct {
					Value    string `xml:",chardata"`
					Currency string `xml:"currencyID,attr"`
				} `xml:"TaxTotalAmount"`
				Gross string `xml:"GrandTotalAmount"`
				Due   string `xml:"DuePayableAmount"`
			} `xml:"SpecifiedTradeSettlementHeaderMonetarySummation"`
		} `xml:"ApplicableHeaderTradeSettlement"`
	} `xml:"SupplyChainTradeTransaction"`
}

func (d cii) invoice() Invoice {
	a, s := d.Trade.Agreement, d.Trade.Settlement
	inv := Invoice{Number: text(d.Number), TypeCode: text(d.TypeCode), IssueDate: day(d.Date), DueDate: day(first(s.Due)),
		Currency: cmp.Or(text(s.Currency), "EUR"), OrderReference: text(a.Order), PrecedingNumber: first(s.Preceding),
		Seller: a.Seller.party(), Buyer: a.Buyer.party(), Lines: []Line{}, NetCents: cents(s.Sum.Net), GrossCents: cents(s.Sum.Gross),
		DueCents: cents(s.Sum.Due), IBAN: first(s.IBAN)}
	for _, v := range s.Sum.VAT {
		if v.Currency == "" || v.Currency == inv.Currency {
			inv.VATCents = cents(v.Value)
			break
		}
	}
	for _, l := range d.Trade.Lines[:min(len(d.Trade.Lines), maxLines)] {
		inv.Lines = append(inv.Lines, Line{Description: text(l.Name), Quantity: text(l.Quantity), UnitPrice: text(l.Price),
			VATRate: text(l.Rate), NetCents: cents(l.Net)})
	}
	return inv
}

type ublParty struct {
	Address []id     `xml:"Party>EndpointID"`
	Trade   string   `xml:"Party>PartyName>Name"`
	Country string   `xml:"Party>PostalAddress>Country>IdentificationCode"`
	Legal   string   `xml:"Party>PartyLegalEntity>RegistrationName"`
	SIREN   []id     `xml:"Party>PartyLegalEntity>CompanyID"`
	Tax     []ublTax `xml:"Party>PartyTaxScheme"`
}

type ublTax struct {
	ID     string `xml:"CompanyID"`
	Scheme string `xml:"TaxScheme>ID"`
}

func (p ublParty) party() Party {
	out := Party{Name: cmp.Or(text(p.Legal), text(p.Trade)), SIREN: byScheme(p.SIREN, "0002"), Country: text(p.Country),
		Address: byScheme(p.Address, "0225")}
	for _, t := range p.Tax {
		if strings.TrimSpace(t.Scheme) == "VAT" {
			out.VATNumber = text(t.ID)
		}
	}
	return out
}

type ublLine struct {
	Name     string `xml:"Item>Name"`
	Price    string `xml:"Price>PriceAmount"`
	Invoiced string `xml:"InvoicedQuantity"`
	Credited string `xml:"CreditedQuantity"`
	Rate     string `xml:"Item>ClassifiedTaxCategory>Percent"`
	Net      string `xml:"LineExtensionAmount"`
}

// ubl is a UBL 2.1 Invoice or CreditNote.
type ubl struct {
	Number      string    `xml:"ID"`
	InvoiceType string    `xml:"InvoiceTypeCode"`
	CreditType  string    `xml:"CreditNoteTypeCode"`
	Date        string    `xml:"IssueDate"`
	DueDate     string    `xml:"DueDate"`
	MeansDue    []string  `xml:"PaymentMeans>PaymentDueDate"`
	Currency    string    `xml:"DocumentCurrencyCode"`
	Order       string    `xml:"OrderReference>ID"`
	Preceding   []string  `xml:"BillingReference>InvoiceDocumentReference>ID"`
	Seller      ublParty  `xml:"AccountingSupplierParty"`
	Buyer       ublParty  `xml:"AccountingCustomerParty"`
	IBAN        []string  `xml:"PaymentMeans>PayeeFinancialAccount>ID"`
	Invoiced    []ublLine `xml:"InvoiceLine"`
	Credited    []ublLine `xml:"CreditNoteLine"`
	VAT         []struct {
		Value    string `xml:",chardata"`
		Currency string `xml:"currencyID,attr"`
	} `xml:"TaxTotal>TaxAmount"`
	Net   string `xml:"LegalMonetaryTotal>TaxExclusiveAmount"`
	Gross string `xml:"LegalMonetaryTotal>TaxInclusiveAmount"`
	Due   string `xml:"LegalMonetaryTotal>PayableAmount"`
}

func (d ubl) invoice() Invoice {
	inv := Invoice{Number: text(d.Number), TypeCode: cmp.Or(text(d.InvoiceType), text(d.CreditType)), IssueDate: day(d.Date),
		DueDate: cmp.Or(day(d.DueDate), day(first(d.MeansDue))), Currency: cmp.Or(text(d.Currency), "EUR"), OrderReference: text(d.Order),
		PrecedingNumber: first(d.Preceding), Seller: d.Seller.party(), Buyer: d.Buyer.party(), Lines: []Line{}, NetCents: cents(d.Net),
		GrossCents: cents(d.Gross), DueCents: cents(d.Due), IBAN: first(d.IBAN)}
	for _, v := range d.VAT {
		if v.Currency == "" || v.Currency == inv.Currency {
			inv.VATCents = cents(v.Value)
			break
		}
	}
	lines := slices.Concat(d.Invoiced, d.Credited)
	for _, l := range lines[:min(len(lines), maxLines)] {
		inv.Lines = append(inv.Lines, Line{Description: text(l.Name), Quantity: cmp.Or(text(l.Invoiced), text(l.Credited)),
			UnitPrice: text(l.Price), VATRate: text(l.Rate), NetCents: cents(l.Net)})
	}
	return inv
}
