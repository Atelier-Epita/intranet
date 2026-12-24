package catalog

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
)

// Sourcing of a sold line, also a category default.
const (
	SourcingResold           = "resold"
	SourcingCustomerSupplied = "customer_supplied"
	SourcingServiceOnly      = "service_only"
)

// Sourcings lists the line sourcings.
var Sourcings = []string{SourcingResold, SourcingCustomerSupplied, SourcingServiceOnly}

// Personalisation field types.
const (
	FieldText  = "text"
	FieldFile  = "file"
	FieldImage = "image"
)

// Personalisation and option limits.
const (
	MaxFields = 20
	MaxGroups = 30
	// MaxInherited bounds the attribute values: 30 attributes on each level of the tree.
	MaxInherited     = 30 * MaxDepth
	MaxGroupOptions  = 100
	MaxHelp          = 500
	MaxTextLength    = 2000
	MaxFieldFiles    = 10
	DefaultTextLimit = 500
	MaxPosition      = 1_000_000
)

// List is a slice written as [] in JSON when nil, for the documents stored before the field existed.
type List[T any] []T

// MarshalJSON implements json.Marshaler.
func (l List[T]) MarshalJSON() ([]byte, error) {
	if l == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]T(l))
}

// Field is a personalisation the buyer fills on an order line: a text, files or images.
type Field struct {
	Key      string `bson:"key" json:"key"`
	Label    string `bson:"label" json:"label"`
	Type     string `bson:"type" json:"type"`
	Required bool   `bson:"required" json:"required"`
	Help     string `bson:"help,omitempty" json:"help"`
	// MaxLength bounds a text, MaxFiles the files of the other types.
	MaxLength int `bson:"max_length,omitempty" json:"max_length,omitempty"`
	MaxFiles  int `bson:"max_files,omitempty" json:"max_files,omitempty"`
}

// OptionGroup accepts the products of a category and of its descendants as options.
type OptionGroup struct {
	CategoryID string `bson:"category_id" json:"category_id"`
	Required   bool   `bson:"required" json:"required"`
	// Max bounds the options of the group on one line; 0 is unlimited.
	Max int `bson:"max" json:"max"`
}

// Defaults prefill the new products of a category; Sourcing is the default of new order lines. Pricing
// is also followed by the existing products set to PriceInherit; PriceFixed stops the rule of a parent.
type Defaults struct {
	Kind      string             `bson:"kind,omitempty" json:"kind"`
	Unit      string             `bson:"unit,omitempty" json:"unit"`
	VATRateBP *int               `bson:"vat_rate_bp,omitempty" json:"vat_rate_bp"`
	Sourcing  string             `bson:"sourcing,omitempty" json:"sourcing"`
	Tasks     List[TaskTemplate] `bson:"tasks,omitempty" json:"tasks"`
	Pricing   PriceRule          `bson:"pricing" json:"pricing"`
	// CostVATRateBP is the VAT paid on purchases that cannot be recovered; 0 is none.
	CostVATRateBP *int `bson:"cost_vat_rate_bp,omitempty" json:"cost_vat_rate_bp"`
}

func normalizeFields(in []Field) List[Field] {
	out := make(List[Field], 0, len(in))
	for _, x := range in {
		x.Key, x.Label, x.Help = strings.TrimSpace(x.Key), strings.TrimSpace(x.Label), strings.TrimSpace(x.Help)
		if x.Type == FieldText {
			x.MaxFiles = 0
			if x.MaxLength == 0 {
				x.MaxLength = DefaultTextLimit
			}
		} else {
			x.MaxLength = 0
			if x.MaxFiles == 0 {
				x.MaxFiles = 1
			}
		}
		out = append(out, x)
	}
	return out
}

func validateFieldDefs(fields []Field, f map[string]string) {
	if len(fields) > MaxFields {
		f["fields"] = "max"
		return
	}
	seen := map[string]bool{}
	for i, x := range fields {
		at := fmt.Sprintf("fields[%d].", i)
		switch {
		case !keyRe.MatchString(x.Key):
			f[at+"key"] = "format"
		case seen[x.Key]:
			f[at+"key"] = "duplicate"
		}
		seen[x.Key] = true
		if x.Label == "" || len([]rune(x.Label)) > MaxLabel {
			f[at+"label"] = "required"
		}
		if len([]rune(x.Help)) > MaxHelp {
			f[at+"help"] = "max"
		}
		switch x.Type {
		case FieldText:
			if x.MaxLength < 1 || x.MaxLength > MaxTextLength {
				f[at+"max_length"] = "range"
			}
		case FieldFile, FieldImage:
			if x.MaxFiles < 1 || x.MaxFiles > MaxFieldFiles {
				f[at+"max_files"] = "range"
			}
		default:
			f[at+"type"] = "oneof"
		}
	}
}

func normalizeGroups(in []OptionGroup) List[OptionGroup] {
	out := make(List[OptionGroup], 0, len(in))
	for _, g := range in {
		g.CategoryID = strings.TrimSpace(g.CategoryID)
		out = append(out, g)
	}
	return out
}

// validateGroups checks the option groups against the live categories of t.
func validateGroups(groups []OptionGroup, t Tree, f map[string]string) {
	if len(groups) > MaxGroups {
		f["option_groups"] = "max"
		return
	}
	seen := map[string]bool{}
	for i, g := range groups {
		at := fmt.Sprintf("option_groups[%d].", i)
		_, live := t[g.CategoryID]
		switch {
		case !ids.Valid(g.CategoryID):
			f[at+"category_id"] = "format"
		case seen[g.CategoryID]:
			f[at+"category_id"] = "duplicate"
		case !live:
			f[at+"category_id"] = "not_found"
		}
		seen[g.CategoryID] = true
		if g.Max < 0 || g.Max > MaxGroupOptions {
			f[at+"max"] = "range"
		}
	}
}

func validatePosition(position int, f map[string]string) {
	if position < 0 || position > MaxPosition {
		f["position"] = "range"
	}
}

func (d Defaults) normalize() Defaults {
	d.Kind, d.Unit, d.Sourcing = strings.TrimSpace(d.Kind), strings.TrimSpace(d.Unit), strings.TrimSpace(d.Sourcing)
	d.Tasks, d.Pricing.Mode = normalizeTasks(d.Tasks), strings.TrimSpace(d.Pricing.Mode)
	return d
}

func (d Defaults) validate(f map[string]string) {
	if d.Kind != "" && !slices.Contains(Kinds, d.Kind) {
		f["defaults.kind"] = "oneof"
	}
	if len([]rune(d.Unit)) > MaxUnit {
		f["defaults.unit"] = "max"
	}
	if d.VATRateBP != nil && !slices.Contains(pricing.Rates, *d.VATRateBP) {
		f["defaults.vat_rate_bp"] = "oneof"
	}
	if d.Sourcing != "" && !slices.Contains(Sourcings, d.Sourcing) {
		f["defaults.sourcing"] = "oneof"
	}
	if d.CostVATRateBP != nil && !slices.Contains(pricing.Rates, *d.CostVATRateBP) {
		f["defaults.cost_vat_rate_bp"] = "oneof"
	}
	if field, code := d.Pricing.check("", PriceFixed, PriceAmount, PricePercent); code != "" {
		f["defaults.pricing."+field] = code
	}
	validateTasks(d.Tasks, "defaults.", f)
}
