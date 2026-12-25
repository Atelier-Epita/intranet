package api

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
)

// ownCustomer is what a user reads of the customer record linked to their account. The notes of the
// treasury may name other people: only their presence is told, to complete an access request by hand.
type ownCustomer struct {
	ID        string        `json:"id"`
	Kind      string        `json:"kind"`
	Name      string        `json:"name"`
	SIREN     string        `json:"siren,omitempty"`
	SIRET     string        `json:"siret,omitempty"`
	VATNumber string        `json:"vat_number,omitempty"`
	Address   party.Address `json:"address"`
	// Emails and Phone are only given for an individual: those of an organisation may be a colleague's.
	Emails           []string   `json:"emails,omitempty"`
	Phone            string     `json:"phone,omitempty"`
	PaymentTermsDays *int       `json:"payment_terms_days,omitempty"`
	HasNotes         bool       `json:"has_notes"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at,omitempty"`
}

// myCustomers lists the customer records linked to the caller, without finance.customer.read.
func (h *Handler) myCustomers(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	ps, err := h.Customers.OfUser(ctx, session(ctx), after, limit+1)
	out := make([]ownCustomer, len(ps))
	for i, p := range ps {
		out[i] = ownCustomer{ID: p.ID, Kind: p.Kind, Name: p.Name, SIREN: p.SIREN, SIRET: p.SIRET, VATNumber: p.VATNumber,
			Address: p.Address, PaymentTermsDays: p.PaymentTermsDays, HasNotes: p.Notes != "", CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt, DeletedAt: p.DeletedAt}
		if !p.Professional() {
			out[i].Emails, out[i].Phone = p.Emails, p.Phone
		}
	}
	httpx.WritePage(c, out, err, limit, func(p ownCustomer) string { return p.ID })
}
