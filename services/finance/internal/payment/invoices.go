package payment

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
)

// Invoices settles invoices (incoming payments) and credit notes (outgoing refunds).
type Invoices struct {
	Invoices *invoice.Service
}

// Settle implements Settler.
func (i Invoices) Settle(ctx context.Context, cfg settings.Settings, id, site string, amountCents int64, date string, incoming bool) (ledger.Settlement, docstore.Effects, error) {
	inv, eff, err := i.Invoices.ApplyPayment(ctx, id, amountCents, date)
	if err != nil {
		return ledger.Settlement{}, eff, err
	}
	if inv.SiteID != site || incoming != (inv.Kind == invoice.KindInvoice) {
		return ledger.Settlement{}, eff, problem.Conflict("allocation_mismatch",
			"invoice "+inv.Number+" does not belong to the payment site or direction")
	}
	aux := ledger.Aux{}
	if inv.Buyer != nil {
		aux = invoice.AuxOf(*inv.Buyer)
	}
	return ledger.Settlement{Account: cfg.Accounts.Customers, Aux: aux, Label: inv.Number, AmountCents: amountCents,
		Project: inv.ProjectID}, eff, nil
}
