package clients

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
)

// Finance checks customers, reads purchases and creates the quotes and invoices of orders.
type Finance struct{ peer }

// NewFinance returns a client of the finance API at base.
func NewFinance(base string) *Finance {
	return &Finance{newPeer("finance", base, "finance permission required",
		financeRefusal)}
}

// financeRefusal is refusal, except that the files the caller may not read are an error of the
// caller (422), who can remove them or ask for an access.
func financeRefusal(status int, why problem.Problem) error {
	for _, reason := range why.Fields {
		if status == http.StatusUnprocessableEntity && reason == "not_readable" {
			p := problem.Validation(why.Fields).WithCode("files_not_readable")
			p.Detail = "some files of the order are not readable by you"
			return p
		}
	}
	return refusal([2]string{"finance_not_found", "finance resource not found"},
		[2]string{"finance_rejected", "finance refused the document"})(status, why)
}

// document is the part of the finance quotes, invoices and purchases read by sales.
type document struct {
	ID     string `json:"id"`
	Number string `json:"number"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Totals struct {
		NetCents   int64 `json:"net_cents"`
		GrossCents int64 `json:"gross_cents"`
	} `json:"totals"`
}

// Purchase reads a purchase (finance applies the caller's permissions: the requester or a reader).
func (f *Finance) Purchase(ctx context.Context, id string) (purchasing.PurchaseInfo, error) {
	var d document
	err := f.call(ctx, http.MethodGet, "/v1/finance/purchases/"+url.PathEscape(id), nil, &d)
	return purchasing.PurchaseInfo{ID: d.ID, Title: d.Title, Status: d.Status, NetCents: d.Totals.NetCents}, err
}

// CheckCustomer fails with a 404 problem when the customer does not exist.
func (f *Finance) CheckCustomer(ctx context.Context, id string) error {
	return f.call(ctx, http.MethodGet, "/v1/finance/customers/"+url.PathEscape(id), nil, nil)
}

func (f *Finance) create(ctx context.Context, path string, in order.DocInput) (order.Doc, error) {
	var d document
	err := f.call(ctx, http.MethodPost, path, in, &d)
	if err != nil && problem.From(err).Status == http.StatusNotFound {
		err = problem.BadGateway("finance answered not found").Wrap(err)
	}
	return order.Doc{ID: d.ID, Number: d.Number, Status: d.Status, GrossCents: d.Totals.GrossCents}, err
}

// CreateQuote creates a draft quote.
func (f *Finance) CreateQuote(ctx context.Context, in order.DocInput) (order.Doc, error) {
	return f.create(ctx, "/v1/finance/quotes", in)
}

// CreateInvoice creates a draft invoice.
func (f *Finance) CreateInvoice(ctx context.Context, in order.DocInput) (order.Doc, error) {
	return f.create(ctx, "/v1/finance/invoices", in)
}
