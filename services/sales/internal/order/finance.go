package order

import "context"

// FinanceLine is a quote or invoice line in finance units (quantity in milli-units). Kind
// "adjustment" deducts an amount: negative quantity, positive price.
type FinanceLine struct {
	ID string `json:"id,omitempty"`
	// ParentID is the line this one is an option or a component of.
	ParentID        string            `json:"parent_id,omitempty"`
	ProductID       string            `json:"product_id,omitempty"`
	OrderLineID     string            `json:"order_line_id,omitempty"`
	Kind            string            `json:"kind,omitempty"`
	Description     string            `json:"description"`
	Quantity        int64             `json:"quantity"`
	Unit            string            `json:"unit,omitempty"`
	UnitPriceCents  int64             `json:"unit_price_cents"`
	VATRateBP       int               `json:"vat_rate_bp"`
	DiscountBP      int               `json:"discount_bp"`
	Personalization []Personalization `json:"personalization,omitempty"`
}

// AdjustmentKind is the finance line kind of discounts and deducted deposits.
const AdjustmentKind = "adjustment"

// DocInput is a quote or invoice to create in finance.
type DocInput struct {
	SiteID            string        `json:"site_id"`
	CustomerID        string        `json:"customer_id,omitempty"`
	OrderID           string        `json:"order_id"`
	Subject           string        `json:"subject"`
	Notes             string        `json:"notes,omitempty"`
	Lines             []FinanceLine `json:"lines"`
	ValidUntil        string        `json:"valid_until,omitempty"`
	ServiceDate       string        `json:"service_date,omitempty"`
	OperationCategory string        `json:"operation_category,omitempty"`
}

// Doc is a document created in finance.
type Doc struct {
	ID         string
	Number     string
	Status     string
	GrossCents int64
}

// Finance creates documents in finance and checks customers, on behalf of the caller.
type Finance interface {
	CheckCustomer(ctx context.Context, id string) error
	CreateQuote(ctx context.Context, in DocInput) (Doc, error)
	CreateInvoice(ctx context.Context, in DocInput) (Doc, error)
}
