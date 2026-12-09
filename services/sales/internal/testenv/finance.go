package testenv

import (
	"context"
	"fmt"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

// Finance is a fake finance: known customers, recorded documents and injectable failures.
type Finance struct {
	mu        sync.Mutex
	Customers map[string]bool
	Quotes    []order.DocInput
	Invoices  []order.DocInput
	// Fail makes the next document creation fail with this error.
	Fail error
	seq  int
}

// NewFinance returns a fake knowing the Customer.
func NewFinance() *Finance { return &Finance{Customers: map[string]bool{Customer: true}} }

// Customer is a customer known by the fake finance.
const Customer = "01JCQSTM0R0000000000000000"

// CheckCustomer implements order.Finance.
func (f *Finance) CheckCustomer(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.Customers[id] {
		return problem.NotFound("finance_not_found", "customer not found")
	}
	return nil
}

func (f *Finance) create(list *[]order.DocInput, prefix string, in order.DocInput) (order.Doc, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.Fail; err != nil {
		f.Fail = nil
		return order.Doc{}, err
	}
	*list = append(*list, in)
	f.seq++
	var gross int64
	for _, l := range in.Lines {
		gross += l.Quantity * l.UnitPriceCents / 1000
	}
	return order.Doc{ID: ids.New(), Number: fmt.Sprintf("%s-%04d", prefix, f.seq), Status: "draft", GrossCents: gross}, nil
}

// CreateQuote implements order.Finance.
func (f *Finance) CreateQuote(_ context.Context, in order.DocInput) (order.Doc, error) {
	return f.create(&f.Quotes, "D", in)
}

// CreateInvoice implements order.Finance.
func (f *Finance) CreateInvoice(_ context.Context, in order.DocInput) (order.Doc, error) {
	return f.create(&f.Invoices, "F", in)
}

// LastInvoice returns the last invoice created.
func (f *Finance) LastInvoice() order.DocInput {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Invoices[len(f.Invoices)-1]
}
