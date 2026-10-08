package sources

import (
	"encoding/json"

	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

// party indexes customers and suppliers. Individuals are only indexed by their pseudonymous
// account code (never by name, SIREN or contact data).
func party(typ, path string) func(json.RawMessage) (model.Document, bool) {
	return func(raw json.RawMessage) (model.Document, bool) {
		p, ok := decode[struct {
			base
			Kind        string `json:"kind"`
			Name        string `json:"name"`
			AccountCode string `json:"account_code"`
			SIREN       string `json:"siren"`
			SIRET       string `json:"siret"`
		}](raw)
		if !ok || !p.usable() {
			return model.Document{}, false
		}
		if p.Kind == "individual" {
			if p.AccountCode == "" {
				return model.Document{}, false
			}
			d := p.doc(typ, p.AccountCode, path+p.ID)
			d.Keywords = []string{p.AccountCode}
			return d, true
		}
		d := p.doc(typ, p.Name, path+p.ID)
		d.Subtitle = p.AccountCode
		d.Keywords = model.Compact(p.AccountCode, p.SIREN, p.SIRET)
		return d, true
	}
}

// document indexes quotes and invoices by number and subject.
func document(typ, path string) func(json.RawMessage) (model.Document, bool) {
	return func(raw json.RawMessage) (model.Document, bool) {
		q, ok := decode[struct {
			base
			Number  string `json:"number"`
			Subject string `json:"subject"`
		}](raw)
		if !ok || !q.usable() {
			return model.Document{}, false
		}
		title, subtitle := q.Number, q.Subject
		if title == "" {
			title, subtitle = q.Subject, ""
		}
		d := q.doc(typ, title, path+q.ID)
		d.Subtitle = model.Clip(subtitle, maxSubtitle)
		d.Keywords = model.Compact(q.Number)
		return d, true
	}
}

func purchase(raw json.RawMessage) (model.Document, bool) {
	p, ok := decode[struct {
		base
		Title       string `json:"title"`
		RequestedBy string `json:"requested_by"`
		SupplierRef string `json:"supplier_invoice_ref"`
	}](raw)
	if !ok || !p.usable() {
		return model.Document{}, false
	}
	d := p.doc(model.TypePurchase, p.Title, "/app/finance/purchases/"+p.ID)
	d.Keywords = model.Compact(p.SupplierRef)
	d.ACL.CreatorID = p.RequestedBy
	return d, true
}
