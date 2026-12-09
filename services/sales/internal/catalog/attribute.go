package catalog

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Attribute types.
const (
	AttrText   = "text"
	AttrNumber = "number"
	AttrEnum   = "enum"
	AttrBool   = "bool"
	AttrDate   = "date"
)

// AttrTypes lists the attribute types.
var AttrTypes = []string{AttrText, AttrNumber, AttrEnum, AttrBool, AttrDate}

// Attribute limits.
const (
	MaxAttributes = 30
	MaxOptions    = 100
	MaxLabel      = 100
	MaxValue      = 500
)

var keyRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// Attribute declares one typed custom field of the products of a category (e.g. size, colour,
// material). Values are kept as strings: numbers use a dot, booleans "true"/"false", dates
// YYYY-MM-DD.
type Attribute struct {
	Key      string   `bson:"key" json:"key"`
	Label    string   `bson:"label" json:"label"`
	Type     string   `bson:"type" json:"type"`
	Required bool     `bson:"required" json:"required"`
	Options  []string `bson:"options,omitempty" json:"options,omitempty"`
}

// Schema is the ordered attribute list of a category.
type Schema []Attribute

// Get returns the attribute with key.
func (s Schema) Get(key string) (Attribute, bool) {
	i := slices.IndexFunc(s, func(a Attribute) bool { return a.Key == key })
	if i < 0 {
		return Attribute{}, false
	}
	return s[i], true
}

func normalizeSchema(s Schema) Schema {
	out := make(Schema, 0, len(s))
	for _, a := range s {
		a.Key = strings.TrimSpace(a.Key)
		a.Label = strings.TrimSpace(a.Label)
		opts := []string{}
		for _, o := range a.Options {
			if o = strings.TrimSpace(o); o != "" && !slices.Contains(opts, o) {
				opts = append(opts, o)
			}
		}
		a.Options = nil
		if a.Type == AttrEnum {
			a.Options = opts
		}
		out = append(out, a)
	}
	return out
}

// validateSchema adds the errors of s to f under "attributes[i].<field>".
func validateSchema(s Schema, f map[string]string) {
	if len(s) > MaxAttributes {
		f["attributes"] = "max"
		return
	}
	seen := map[string]bool{}
	for i, a := range s {
		at := fmt.Sprintf("attributes[%d].", i)
		switch {
		case !keyRe.MatchString(a.Key):
			f[at+"key"] = "format"
		case seen[a.Key]:
			f[at+"key"] = "duplicate"
		}
		seen[a.Key] = true
		if a.Label == "" || len([]rune(a.Label)) > MaxLabel {
			f[at+"label"] = "required"
		}
		if !slices.Contains(AttrTypes, a.Type) {
			f[at+"type"] = "oneof"
		}
		if a.Type == AttrEnum && (len(a.Options) == 0 || len(a.Options) > MaxOptions) {
			f[at+"options"] = "required"
		}
		for _, o := range a.Options {
			if len([]rune(o)) > MaxLabel {
				f[at+"options"] = "max"
			}
		}
	}
}

// CheckValue reports why v is not a valid value of a ("" when valid).
func (a Attribute) CheckValue(v string) string {
	if len([]rune(v)) > MaxValue {
		return "max"
	}
	var err error
	switch a.Type {
	case AttrNumber:
		_, err = strconv.ParseFloat(v, 64)
	case AttrBool:
		if v != "true" && v != "false" {
			return "bool"
		}
	case AttrDate:
		_, err = time.Parse(time.DateOnly, v)
	case AttrEnum:
		if !slices.Contains(a.Options, v) {
			return "oneof"
		}
	}
	if err != nil {
		return a.Type
	}
	return ""
}

// ValidateValues checks values against s; with complete, required attributes must be set.
// Errors are added to f under prefix+key. Unknown keys are rejected.
func (s Schema) ValidateValues(values map[string]string, complete bool, prefix string, f map[string]string) {
	for k, v := range values {
		a, ok := s.Get(k)
		if !ok {
			f[prefix+k] = "unknown"
			continue
		}
		if reason := a.CheckValue(v); reason != "" {
			f[prefix+k] = reason
		}
	}
	if !complete {
		return
	}
	for _, a := range s {
		if _, ok := values[a.Key]; a.Required && !ok {
			f[prefix+a.Key] = "required"
		}
	}
}

// cleanValues trims values and drops empty ones.
func cleanValues(in map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range in {
		if v = strings.TrimSpace(v); v != "" {
			out[strings.TrimSpace(k)] = v
		}
	}
	return out
}
