package item

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/text"
)

var (
	slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	refRe  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)
)

// ValidSite reports whether s is a well-formed site ID.
func ValidSite(s string) bool { return slugRe.MatchString(s) }

// ValidProject reports whether s is empty or a well-formed project ID.
func ValidProject(s string) bool { return s == "" || refRe.MatchString(s) }

type fieldErrors map[string]string

func (f fieldErrors) check(ok bool, field, tag string) {
	if !ok && f[field] == "" {
		f[field] = tag
	}
}

func (f fieldErrors) err() error {
	if len(f) == 0 {
		return nil
	}
	return problem.Validation(f)
}

func maxLen(s string, n int) bool { return len([]rune(s)) <= n }

func validNumber(p *float64) bool {
	return p == nil || (!math.IsNaN(*p) && !math.IsInf(*p, 0) && *p >= 0 && *p < 1e12)
}

// maxRefs bounds the training types and photos of an item.
const maxRefs = 20

func validRefs(refs []string, fileIDs bool) bool {
	if len(refs) > maxRefs {
		return false
	}
	for _, r := range refs {
		if (fileIDs && !ids.Valid(r)) || (!fileIDs && !refRe.MatchString(r)) {
			return false
		}
	}
	return true
}

func validTags(tags []string) bool {
	if len(tags) > 30 {
		return false
	}
	for _, t := range tags {
		if strings.TrimSpace(t) == "" || !maxLen(t, 40) {
			return false
		}
	}
	return true
}

func validCustom(m map[string]string) bool {
	if len(m) > 30 {
		return false
	}
	for k, v := range m {
		if strings.TrimSpace(k) == "" || !maxLen(k, 64) || !maxLen(v, 500) {
			return false
		}
	}
	return true
}

func (f fieldErrors) purchase(p *Purchase) {
	if p == nil {
		return
	}
	f.check(validNumber(p.Price), "purchase.price", "min")
	_, err := time.Parse(time.DateOnly, p.Date)
	f.check(p.Date == "" || err == nil, "purchase.date", "date")
	f.check(maxLen(p.Supplier, 200), "purchase.supplier", "max")
}

func (f fieldErrors) descriptive(name, desc, category, brand, model, serial string) {
	f.check(strings.TrimSpace(name) != "" && maxLen(name, 200), "name", "required")
	f.check(maxLen(desc, 4000), "description", "max")
	f.check(maxLen(category, 64), "category", "max")
	f.check(maxLen(brand, 100), "brand", "max")
	f.check(maxLen(model, 100), "model", "max")
	f.check(maxLen(serial, 100), "serial", "max")
}

// Validate checks an input (location existence is checked by the service).
func (in Input) Validate() error {
	f := fieldErrors{}
	f.check(slices.Contains(Kinds, in.Kind), "kind", "oneof")
	f.descriptive(in.Name, in.Description, in.Category, in.Brand, in.Model, in.Serial)
	f.check(ValidSite(in.SiteID), "site_id", "site")
	f.check(len(in.LocationID) <= 64, "location_id", "max")
	f.check(ValidProject(in.ProjectID), "project_id", "format")
	f.check(in.Status == "" || slices.Contains(Statuses, in.Status), "status", "oneof")
	f.check(validRefs(in.RequiredTrainingTypeIDs, false), "required_training_type_ids", "format")
	f.check(validRefs(in.Photos, true), "photos", "file_id")
	f.check(validTags(in.Tags), "tags", "max")
	f.check(validCustom(in.CustomFields), "custom_fields", "max")
	f.purchase(in.Purchase)
	f.check(validNumber(in.LowStockThreshold), "low_stock_threshold", "min")
	f.check(validNumber(in.UnitCost), "unit_cost", "min")
	f.check(validNumber(in.Quantity), "quantity", "min")
	if in.Kind == KindConsumable {
		f.check(slices.Contains(Units, in.Unit), "unit", "oneof")
	} else {
		f.check(in.Unit == "" && in.Quantity == nil && in.LowStockThreshold == nil, "unit", "consumable_only")
	}
	return f.err()
}

func deref(p *string) string {
	if p == nil {
		return "x"
	}
	return *p
}

// Validate checks a patch.
func (p Patch) Validate() error {
	f := fieldErrors{}
	f.descriptive(deref(p.Name), "", "", "", "", "")
	if p.Description != nil || p.Category != nil || p.Brand != nil || p.Model != nil || p.Serial != nil {
		f.descriptive("x", strOr(p.Description), strOr(p.Category), strOr(p.Brand), strOr(p.Model), strOr(p.Serial))
	}
	f.check(p.ProjectID == nil || ValidProject(*p.ProjectID), "project_id", "format")
	f.check(p.RequiredTrainingTypeIDs == nil || validRefs(*p.RequiredTrainingTypeIDs, false), "required_training_type_ids", "format")
	f.check(p.Photos == nil || validRefs(*p.Photos, true), "photos", "file_id")
	f.check(p.Tags == nil || validTags(*p.Tags), "tags", "max")
	f.check(p.CustomFields == nil || validCustom(*p.CustomFields), "custom_fields", "max")
	f.purchase(p.Purchase)
	f.check(validNumber(p.LowStockThreshold), "low_stock_threshold", "min")
	f.check(validNumber(p.UnitCost), "unit_cost", "min")
	return f.err()
}

func strOr(p *string) string {
	if p == nil {
		return ""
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
