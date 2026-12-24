package invoice

import (
	"slices"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/facturx"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
)

// Regimes: how the tax administration learns about an invoice (articles 289 bis, 290 and 290 A of the
// French tax code).
const (
	// RegimeB2B is e-invoicing between businesses established in France.
	RegimeB2B = "b2b"
	// RegimeB2C is the e-reporting of sales to individuals.
	RegimeB2C = "b2c"
	// RegimeB2BInt is the e-reporting of sales to foreign businesses.
	RegimeB2BInt = "b2bint"
	// RegimeB2G is e-invoicing to the French public sector, through Chorus Pro.
	RegimeB2G = "b2g"
)

// RegimeOf returns the regime of the invoices of a buyer.
func RegimeOf(b Buyer) string {
	switch {
	case b.Kind == party.KindIndividual:
		return RegimeB2C
	case !doc.Domestic(b.Address.Country):
		return RegimeB2BInt
	case b.Kind == party.KindAdministration:
		return RegimeB2G
	}
	return RegimeB2B
}

// processing maps the regimes to the value of the BAR note. Chorus Pro has none.
var processing = map[string]string{RegimeB2B: "B2B", RegimeB2C: "B2C", RegimeB2BInt: "B2BINT"}

// framework returns the billing framework (BT-23) of an invoice to pay: its operation category, then 1.
func framework(category string) string {
	return map[string]string{"goods": "B1", "services": "S1", "mixed": "M1"}[category]
}

// euCountries lists the other member states of the European Union, as in VAT numbers and addresses.
var euCountries = []string{"AT", "BE", "BG", "CY", "CZ", "DE", "DK", "EE", "EL", "ES", "FI", "GR", "HR", "HU", "IE", "IT",
	"LT", "LU", "LV", "MT", "NL", "PL", "PT", "RO", "SE", "SI", "SK"}

// taxOf returns how the VAT of inv is declared. The lines at 0 % are exempt, unless the seller has no
// VAT number (franchise en base) or the buyer is a foreign business.
func taxOf(inv Invoice) doc.Tax {
	t := doc.Tax{OnDebits: inv.VATOnDebits}
	if inv.Seller == nil || inv.Buyer == nil {
		return t
	}
	eu := slices.Contains(euCountries, inv.Buyer.Address.Country)
	switch {
	case inv.Seller.VATNumber == "":
		t.ExemptionCode = "VATEX-FR-FRANCHISE"
	case inv.Regime != RegimeB2BInt:
	case !eu && inv.OperationCategory == "goods":
		t.ZeroCategory, t.ExemptionCode = facturx.Export, "VATEX-EU-G"
	case !eu || inv.Buyer.VATNumber == "":
	case inv.OperationCategory == "goods":
		t.ZeroCategory, t.ExemptionCode = facturx.IntraCommunity, "VATEX-EU-IC"
	case inv.OperationCategory == "services":
		t.ZeroCategory, t.ExemptionCode = facturx.ReverseCharge, "VATEX-EU-AE"
	}
	return t
}
