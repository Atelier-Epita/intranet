// Package promotion implements the sales promotions (percentage or fixed discounts on a whole
// order, chosen lines, products or categories) and their application to order lines.
package promotion

import (
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/text"
)

// Kinds.
const (
	KindPercent = "percent"
	KindFixed   = "fixed"
)

// Scopes.
const (
	ScopeOrder    = "order"
	ScopeLine     = "line"
	ScopeProduct  = "product"
	ScopeCategory = "category"
)

// Stacking rules.
const (
	Exclusive  = "exclusive"
	Cumulative = "cumulative"
)

// Limits.
const (
	MaxName        = 200
	MaxDescription = 2000
	MaxCode        = 40
	MaxTargets     = 100
	MaxFixedCents  = 100_000_000
)

// Promotion is a reusable discount rule; orders keep a snapshot of the promotions they apply.
type Promotion struct {
	ID            string     `bson:"_id" json:"id"`
	Version       int64      `bson:"version" json:"version"`
	Name          string     `bson:"name" json:"name"`
	Description   string     `bson:"description" json:"description"`
	Code          string     `bson:"code,omitempty" json:"code,omitempty"`
	CodeKey       string     `bson:"code_key,omitempty" json:"-"`
	Kind          string     `bson:"kind" json:"kind"`
	Value         int64      `bson:"value" json:"value"`
	Scope         string     `bson:"scope" json:"scope"`
	ProductIDs    []string   `bson:"product_ids" json:"product_ids"`
	CategoryIDs   []string   `bson:"category_ids" json:"category_ids"`
	StartsOn      string     `bson:"starts_on,omitempty" json:"starts_on,omitempty"`
	EndsOn        string     `bson:"ends_on,omitempty" json:"ends_on,omitempty"`
	MinOrderCents int64      `bson:"min_order_cents" json:"min_order_cents"`
	Stacking      string     `bson:"stacking" json:"stacking"`
	Active        bool       `bson:"active" json:"active"`
	SearchTerms   []string   `bson:"search_terms" json:"-"`
	CreatedBy     string     `bson:"created_by" json:"created_by"`
	CreatedAt     time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt     *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

// Input holds the editable fields of a promotion. Value is in basis points for a percentage and
// in cents for a fixed amount.
type Input struct {
	Name          string   `json:"name" binding:"max=200"`
	Description   string   `json:"description" binding:"max=2000"`
	Code          string   `json:"code" binding:"max=40"`
	Kind          string   `json:"kind" binding:"max=16"`
	Value         int64    `json:"value"`
	Scope         string   `json:"scope" binding:"max=16"`
	ProductIDs    []string `json:"product_ids" binding:"max=100"`
	CategoryIDs   []string `json:"category_ids" binding:"max=100"`
	StartsOn      string   `json:"starts_on" binding:"max=10"`
	EndsOn        string   `json:"ends_on" binding:"max=10"`
	MinOrderCents int64    `json:"min_order_cents"`
	Stacking      string   `json:"stacking" binding:"max=16"`
	Active        bool     `json:"active"`
}

func normalizeCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }

// Input returns the editable fields of p.
func (p Promotion) Input() Input {
	return Input{Name: p.Name, Description: p.Description, Code: p.Code, Kind: p.Kind, Value: p.Value, Scope: p.Scope,
		ProductIDs: p.ProductIDs, CategoryIDs: p.CategoryIDs, StartsOn: p.StartsOn, EndsOn: p.EndsOn,
		MinOrderCents: p.MinOrderCents, Stacking: p.Stacking, Active: p.Active}
}

func validDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

func validIDs(list []string) bool {
	return len(list) <= MaxTargets && !slices.ContainsFunc(list, func(id string) bool { return !ids.Valid(id) })
}

// normalize cleans in and returns the validation errors.
func (in Input) normalize() (Input, error) {
	in.Name, in.Description = strings.TrimSpace(in.Name), strings.TrimSpace(in.Description)
	in.Code = normalizeCode(in.Code)
	if in.Stacking == "" {
		in.Stacking = Exclusive
	}
	slices.Sort(in.ProductIDs)
	in.ProductIDs = slices.Compact(in.ProductIDs)
	slices.Sort(in.CategoryIDs)
	in.CategoryIDs = slices.Compact(in.CategoryIDs)
	f := map[string]string{}
	check := func(ok bool, key, reason string) {
		if !ok {
			f[key] = reason
		}
	}
	check(in.Name != "" && len([]rune(in.Name)) <= MaxName, "name", "required")
	check(len([]rune(in.Description)) <= MaxDescription, "description", "max")
	check(in.Code == "" || codeRe.MatchString(in.Code), "code", "code_format")
	check(in.Kind == KindPercent || in.Kind == KindFixed, "kind", "oneof")
	check(in.Kind != KindPercent || in.Value > 0 && in.Value <= pricing.FullBP, "value", "range")
	check(in.Kind != KindFixed || in.Value > 0 && in.Value <= MaxFixedCents, "value", "range")
	check(slices.Contains([]string{ScopeOrder, ScopeLine, ScopeProduct, ScopeCategory}, in.Scope), "scope", "oneof")
	check(in.Scope != ScopeProduct || len(in.ProductIDs) > 0, "product_ids", "required")
	check(in.Scope != ScopeCategory || len(in.CategoryIDs) > 0, "category_ids", "required")
	check(validIDs(in.ProductIDs), "product_ids", "invalid")
	check(validIDs(in.CategoryIDs), "category_ids", "invalid")
	check(in.StartsOn == "" || validDate(in.StartsOn), "starts_on", "date")
	check(in.EndsOn == "" || validDate(in.EndsOn), "ends_on", "date")
	check(in.StartsOn == "" || in.EndsOn == "" || in.StartsOn <= in.EndsOn, "ends_on", "before_start")
	check(in.MinOrderCents >= 0 && in.MinOrderCents <= MaxFixedCents*100, "min_order_cents", "range")
	check(in.Stacking == Exclusive || in.Stacking == Cumulative, "stacking", "oneof")
	if in.Scope != ScopeProduct {
		in.ProductIDs = []string{}
	}
	if in.Scope != ScopeCategory {
		in.CategoryIDs = []string{}
	}
	if len(f) > 0 {
		return in, problem.Validation(f)
	}
	return in, nil
}

func (p *Promotion) apply(in Input) {
	p.Name, p.Description, p.Code, p.Kind, p.Value = in.Name, in.Description, in.Code, in.Kind, in.Value
	p.Scope, p.ProductIDs, p.CategoryIDs = in.Scope, in.ProductIDs, in.CategoryIDs
	p.StartsOn, p.EndsOn, p.MinOrderCents, p.Stacking, p.Active = in.StartsOn, in.EndsOn, in.MinOrderCents, in.Stacking, in.Active
	p.CodeKey = in.Code
	p.SearchTerms = text.Terms(in.Name, in.Code)
}

// Usable returns why p cannot be applied on date today (YYYY-MM-DD), "" when it can.
func (p Promotion) Usable(today string) string {
	switch {
	case !p.Active || p.DeletedAt != nil:
		return "inactive"
	case p.StartsOn != "" && today < p.StartsOn:
		return "not_started"
	case p.EndsOn != "" && today > p.EndsOn:
		return "expired"
	}
	return ""
}

// Targets reports whether a line of product or category is covered by p (line scope: chosen
// lines only, decided by the caller).
func (p Promotion) Targets(productID, categoryID string) bool {
	switch p.Scope {
	case ScopeOrder:
		return true
	case ScopeProduct:
		return productID != "" && slices.Contains(p.ProductIDs, productID)
	case ScopeCategory:
		return categoryID != "" && slices.Contains(p.CategoryIDs, categoryID)
	}
	return false
}
