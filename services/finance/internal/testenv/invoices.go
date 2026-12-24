package testenv

import (
	"strings"

	"github.com/Atelier-Epita/intranet/services/finance/internal/facturx"
)

// SupplierCII returns the CII data of an invoice to the Atelier, from a supplier whose SIREN is 987654321.
func SupplierCII(number string) []byte {
	d := Document()
	d.Seller, d.Buyer, d.Number = d.Buyer, d.Seller, number
	return facturx.XML(d)
}

// SupplierUBL returns the UBL data of an invoice, or of a credit note, of the same supplier.
func SupplierUBL(number string, credit bool) []byte {
	root, line, quantity, typeCode := "Invoice", "InvoiceLine", "InvoicedQuantity", "380"
	if credit {
		root, line, quantity, typeCode = "CreditNote", "CreditNoteLine", "CreditedQuantity", "381"
	}
	return []byte(strings.NewReplacer("ROOT", root, "LINE", line, "QTY", quantity, "TYPE", typeCode, "NUMBER", number).Replace(
		`<?xml version="1.0"?><ROOT xmlns="urn:oasis:names:specification:ubl:schema:xsd:ROOT-2" xmlns:cac="cac" xmlns:cbc="cbc">
<cbc:ID>NUMBER</cbc:ID><cbc:IssueDate>2026-10-01</cbc:IssueDate><cbc:ROOTTypeCode>TYPE</cbc:ROOTTypeCode><cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
<cac:BillingReference><cac:InvoiceDocumentReference><cbc:ID>F0</cbc:ID></cac:InvoiceDocumentReference></cac:BillingReference>
<cac:AccountingSupplierParty><cac:Party><cbc:EndpointID schemeID="0225">987654321_X</cbc:EndpointID><cac:PartyName><cbc:Name>Bois</cbc:Name></cac:PartyName>
<cac:PostalAddress><cac:Country><cbc:IdentificationCode>FR</cbc:IdentificationCode></cac:Country></cac:PostalAddress>
<cac:PartyTaxScheme><cbc:CompanyID>FR45987654321</cbc:CompanyID><cac:TaxScheme><cbc:ID>VAT</cbc:ID></cac:TaxScheme></cac:PartyTaxScheme>
<cac:PartyLegalEntity><cbc:RegistrationName>Bois SARL</cbc:RegistrationName><cbc:CompanyID schemeID="0002">987654321</cbc:CompanyID></cac:PartyLegalEntity></cac:Party></cac:AccountingSupplierParty>
<cac:PaymentMeans><cbc:PaymentDueDate>2026-10-31</cbc:PaymentDueDate><cac:PayeeFinancialAccount><cbc:ID>FR7630006000011234567890189</cbc:ID></cac:PayeeFinancialAccount></cac:PaymentMeans>
<cac:TaxTotal><cbc:TaxAmount currencyID="USD">9</cbc:TaxAmount></cac:TaxTotal><cac:TaxTotal><cbc:TaxAmount currencyID="EUR">20.005</cbc:TaxAmount></cac:TaxTotal>
<cac:LegalMonetaryTotal><cbc:TaxExclusiveAmount>100</cbc:TaxExclusiveAmount><cbc:TaxInclusiveAmount>120.01</cbc:TaxInclusiveAmount><cbc:PayableAmount>120.01</cbc:PayableAmount></cac:LegalMonetaryTotal>
<cac:LINE><cbc:QTY>2</cbc:QTY><cbc:LineExtensionAmount>100.00</cbc:LineExtensionAmount><cac:Item><cbc:Name>Planche</cbc:Name>
<cac:ClassifiedTaxCategory><cbc:Percent>20</cbc:Percent></cac:ClassifiedTaxCategory></cac:Item><cac:Price><cbc:PriceAmount>50</cbc:PriceAmount></cac:Price></cac:LINE></ROOT>`))
}
