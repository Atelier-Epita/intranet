package sources

import "github.com/Atelier-Epita/intranet/services/search/internal/model"

type partyResource struct {
	base
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	AccountCode string `json:"account_code"`
	SIREN       string `json:"siren"`
	SIRET       string `json:"siret"`
}

// party indexes customers and suppliers. Individuals are only indexed by their pseudonymous
// account code (never by name, SIREN or contact data).
func party(typ, path string) converter {
	return convert(func(p partyResource) (model.Document, bool) {
		if p.Kind == "individual" {
			d := p.doc(typ, p.AccountCode, path+p.ID)
			d.Keywords = []string{p.AccountCode}
			return d, p.AccountCode != ""
		}
		d := p.doc(typ, p.Name, path+p.ID)
		d.Subtitle = p.AccountCode
		d.Keywords = model.Compact(p.AccountCode, p.SIREN, p.SIRET)
		return d, true
	})
}

type documentResource struct {
	base
	Number  string `json:"number"`
	Subject string `json:"subject"`
}

// document indexes quotes and invoices by number and subject.
func document(typ, path string) converter {
	return convert(func(q documentResource) (model.Document, bool) {
		title, subtitle := q.Number, q.Subject
		if title == "" {
			title, subtitle = q.Subject, ""
		}
		d := q.doc(typ, title, path+q.ID)
		d.Subtitle = model.Clip(subtitle, maxSubtitle)
		d.Keywords = model.Compact(q.Number)
		return d, true
	})
}

type purchaseResource struct {
	base
	Title       string `json:"title"`
	RequestedBy string `json:"requested_by"`
	SupplierRef string `json:"supplier_invoice_ref"`
}

func purchase(p purchaseResource) (model.Document, bool) {
	d := p.doc(model.TypePurchase, p.Title, "/app/finance/purchases/"+p.ID)
	d.Keywords = model.Compact(p.SupplierRef)
	d.ACL.CreatorID = p.RequestedBy
	return d, true
}
