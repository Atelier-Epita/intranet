// Package pa holds the e-invoicing platform (plateforme agréée, PA) adapters. Issued invoices
// are handed to the adapter once their Factur-X PDF is archived; the only adapter today is a
// no-op until an approved platform is chosen (reception mandatory from September 2026,
// emission for SMEs from September 2027).
package pa

import (
	"context"

	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
)

// States reported by adapters.
const (
	StateNotConfigured = "not_configured"
	StateSubmitted     = "submitted"
)

// Noop is the adapter used when no platform is configured.
type Noop struct{}

// Submit implements invoice.Platform: nothing is transmitted.
func (Noop) Submit(context.Context, invoice.Invoice, []byte) (string, string, error) {
	return StateNotConfigured, "", nil
}
