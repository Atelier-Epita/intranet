package item

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/valid"
)

var refRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// ValidProject reports whether s is empty or a well-formed project ID.
func ValidProject(s string) bool { return s == "" || refRe.MatchString(s) }

func finite(v float64) bool { return !math.IsNaN(v) && math.Abs(v) < 1e12 }

// validNumber accepts missing and non-negative numbers.
func validNumber(p *float64) bool { return p == nil || finite(*p) && *p >= 0 }

func validTrainings(refs []string) bool {
	return len(refs) <= 20 && !slices.ContainsFunc(refs, func(r string) bool { return !refRe.MatchString(r) })
}

func validTags(tags []string) bool {
	return len(tags) <= 30 && !slices.ContainsFunc(tags, func(t string) bool { return strings.TrimSpace(t) == "" || !valid.Max(t, 40) })
}

func validCustom(m map[string]string) bool {
	for k, v := range m {
		if strings.TrimSpace(k) == "" || !valid.Max(k, 64) || !valid.Max(v, 500) {
			return false
		}
	}
	return len(m) <= 30
}

// validate checks the attributes which creation and update share.
func (d Fields) validate(f valid.Fields) {
	f.Check(strings.TrimSpace(d.Name) != "" && valid.Max(d.Name, 200), "name", "required")
	f.Check(valid.Max(d.Description, 4000), "description", "max")
	f.Check(valid.Max(d.Category, 64), "category", "max")
	f.Check(valid.Max(d.Brand, 100), "brand", "max")
	f.Check(valid.Max(d.Model, 100), "model", "max")
	f.Check(valid.Max(d.Serial, 100), "serial", "max")
	f.Check(ValidProject(d.ProjectID), "project_id", "format")
	f.Check(validTrainings(d.RequiredTrainingTypeIDs), "required_training_type_ids", "format")
	f.Check(valid.FileIDs(d.Photos), "photos", "file_id")
	f.Check(validTags(d.Tags), "tags", "max")
	f.Check(validCustom(d.CustomFields), "custom_fields", "max")
	if p := d.Purchase; p != nil {
		f.Check(validNumber(p.Price), "purchase.price", "min")
		_, err := time.Parse(time.DateOnly, p.Date)
		f.Check(p.Date == "" || err == nil, "purchase.date", "date")
		f.Check(valid.Max(p.Supplier, 200), "purchase.supplier", "max")
	}
	f.Check(validNumber(d.LowStockThreshold), "low_stock_threshold", "min")
	f.Check(validNumber(d.UnitCost), "unit_cost", "min")
}

// Validate checks an input (location existence is checked by the service).
func (in Input) Validate() error {
	f := valid.Fields{}
	in.validate(f)
	f.Check(slices.Contains([]string{KindTool, KindConsumable, KindMachine}, in.Kind), "kind", "oneof")
	f.Check(arn.ValidSlug(in.SiteID), "site_id", "site")
	f.Check(len(in.LocationID) <= 64, "location_id", "max")
	f.Check(in.Status == "" || slices.Contains(statuses, in.Status), "status", "oneof")
	f.Check(validNumber(in.Quantity), "quantity", "min")
	if in.Kind == KindConsumable {
		f.Check(slices.Contains(units, in.Unit), "unit", "oneof")
	} else {
		f.Check(in.Unit == "" && in.Quantity == nil && in.LowStockThreshold == nil, "unit", "consumable_only")
	}
	return f.Err()
}

// Validate checks a patch.
func (p Patch) Validate() error {
	f := valid.Fields{}
	Fields{
		Name: or(p.Name, "unchanged"), Description: or(p.Description, ""), Category: or(p.Category, ""), Brand: or(p.Brand, ""),
		Model: or(p.Model, ""), Serial: or(p.Serial, ""), ProjectID: or(p.ProjectID, ""),
		RequiredTrainingTypeIDs: or(p.RequiredTrainingTypeIDs, nil), Photos: or(p.Photos, nil), Tags: or(p.Tags, nil),
		CustomFields: or(p.CustomFields, nil), Purchase: p.Purchase, LowStockThreshold: p.LowStockThreshold, UnitCost: p.UnitCost,
	}.validate(f)
	return f.Err()
}

func or[T any](p *T, def T) T {
	if p == nil {
		return def
	}
	return *p
}

// normTags folds, trims and deduplicates tags.
func normTags(tags []string) []string {
	out := []string{}
	for _, t := range tags {
		t = strings.Join(text.Tokens(t), "-")
		if t != "" && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
