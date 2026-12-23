package order

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
)

// LineInput describes one line: a catalogue product (prices and VAT default to the catalogue)
// or a free line (description, price and VAT required). ID keeps an existing line.
type LineInput struct {
	ID             string            `json:"id"`
	ProductID      string            `json:"product_id"`
	VariantSKU     string            `json:"variant_sku"`
	Description    string            `json:"description"`
	Quantity       int64             `json:"quantity"`
	Unit           string            `json:"unit"`
	UnitPriceCents *int64            `json:"unit_price_cents"`
	VATRateBP      *int              `json:"vat_rate_bp"`
	DiscountBP     int               `json:"discount_bp"`
	Sourcing       string            `json:"sourcing"`
	Attributes     map[string]string `json:"attributes"`
	FileIDs        []string          `json:"file_ids"`
	// Options are products added to the line; their Quantity is per unit of the line.
	Options         []LineInput            `json:"options"`
	Personalization []PersonalizationInput `json:"personalization"`
}

// size counts the line and its options.
func (l LineInput) size() int {
	n := 1
	for _, o := range l.Options {
		n += o.size()
	}
	return n
}

// PromotionInput applies a promotion, by ID or by code; a line-scoped promotion names the lines
// it covers by their index in the input lines, and the options by their path ("0.1" is the second
// option of the first line).
type PromotionInput struct {
	PromotionID string   `json:"promotion_id"`
	Code        string   `json:"code"`
	Lines       []int    `json:"lines"`
	OptionLines []string `json:"option_lines"`
}

// Input holds the editable fields of an order. Reason explains an amendment of a confirmed order.
type Input struct {
	SiteID       string           `json:"site_id"`
	CustomerID   string           `json:"customer_id"`
	Subject      string           `json:"subject"`
	Notes        string           `json:"notes"`
	DeliveryDate string           `json:"delivery_date"`
	Lines        []LineInput      `json:"lines"`
	Promotions   []PromotionInput `json:"promotions"`
	Reason       string           `json:"reason"`
}

func validDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

// normalize trims in and adds the field errors that do not need the catalogue to f.
func (in *Input) normalize(f map[string]string) {
	in.Subject, in.Notes, in.Reason = strings.TrimSpace(in.Subject), strings.TrimSpace(in.Notes), strings.TrimSpace(in.Reason)
	check := func(ok bool, key, reason string) {
		if !ok {
			f[key] = reason
		}
	}
	check(arn.ValidSlug(in.SiteID), "site_id", "invalid")
	check(in.CustomerID == "" || ids.Valid(in.CustomerID), "customer_id", "invalid")
	check(len([]rune(in.Subject)) <= MaxSubject, "subject", "max")
	check(len([]rune(in.Notes)) <= MaxText, "notes", "max")
	check(len([]rune(in.Reason)) <= MaxText, "reason", "max")
	check(in.DeliveryDate == "" || validDate(in.DeliveryDate), "delivery_date", "date")
	size := 0
	for _, l := range in.Lines {
		size += l.size()
	}
	check(size <= MaxLines, "lines", "count")
	check(len(in.Promotions) <= MaxPromotions, "promotions", "count")
	for i := range in.Lines {
		in.Lines[i].normalize("lines["+strconv.Itoa(i)+"].", f)
	}
	for i, p := range in.Promotions {
		key := "promotions[" + strconv.Itoa(i) + "]"
		check(p.PromotionID != "" || strings.TrimSpace(p.Code) != "", key, "required")
		check(p.PromotionID == "" || ids.Valid(p.PromotionID), key+".promotion_id", "invalid")
		check(!slices.ContainsFunc(p.Lines, func(n int) bool { return n < 0 || n >= len(in.Lines) }), key+".lines", "invalid")
		check(len(p.OptionLines) <= MaxLines, key+".option_lines", "count")
	}
}

func (l *LineInput) normalize(key string, f map[string]string) {
	l.Description, l.Unit = strings.TrimSpace(l.Description), strings.TrimSpace(l.Unit)
	l.VariantSKU = strings.ToUpper(strings.TrimSpace(l.VariantSKU))
	check := func(ok bool, field, reason string) {
		if !ok {
			f[key+field] = reason
		}
	}
	check(l.ID == "" || ids.Valid(l.ID), "id", "invalid")
	check(l.ProductID == "" || ids.Valid(l.ProductID), "product_id", "invalid")
	check(l.ProductID != "" || l.Description != "", "description", "required")
	check(len([]rune(l.Description)) <= MaxDescription, "description", "max")
	check(len([]rune(l.Unit)) <= 16, "unit", "max")
	check(l.Quantity > 0 && l.Quantity <= MaxQuantity, "quantity", "quantity_range")
	check(l.ProductID != "" || l.UnitPriceCents != nil, "unit_price_cents", "required")
	check(l.UnitPriceCents == nil || *l.UnitPriceCents >= 0 && *l.UnitPriceCents <= MaxPriceCents, "unit_price_cents", "range")
	check(l.ProductID != "" || l.VATRateBP != nil, "vat_rate_bp", "required")
	check(l.VATRateBP == nil || slices.Contains(pricing.Rates, *l.VATRateBP), "vat_rate_bp", "oneof")
	check(l.DiscountBP >= 0 && l.DiscountBP <= pricing.FullBP, "discount_bp", "range")
	check(l.Sourcing == "" || slices.Contains(catalog.Sourcings, l.Sourcing), "sourcing", "oneof")
	check(len(l.FileIDs) <= MaxFiles, "file_ids", "count")
	check(!slices.ContainsFunc(l.FileIDs, func(id string) bool { return !ids.Valid(id) }), "file_ids", "invalid")
	check(len(l.Attributes) <= catalog.MaxInherited, "attributes", "count")
	for i := range l.Options {
		l.Options[i].normalize(key+"options["+strconv.Itoa(i)+"].", f)
	}
}
