// Package layout decides what a printed document shows: line numbers, options as a tree or summed
// up, personalisation, and which pictures are printed. The quote templates and the invoice renderer
// both use it. It never changes an amount.
package layout

import (
	"encoding/json"
	"net/url"
	"strconv"
)

// Ways to print the options.
const (
	OptionsTree    = "tree"
	OptionsSummary = "summary"
)

// Print is how a document is printed. The zero value (older documents) reads as Default.
type Print struct {
	Options         string `bson:"options"`
	Personalization bool   `bson:"personalization"`
	Images          bool   `bson:"images"`
}

// Default prints everything, options as a tree.
func Default() Print { return Print{Options: OptionsTree, Personalization: true, Images: true} }

// OrDefault returns p, or Default for the zero value.
func (p Print) OrDefault() Print {
	if p.Options == "" {
		return Default()
	}
	return p
}

// Valid reports whether the options are printed in a known way.
func (p Print) Valid() bool {
	return p.Options == "" || p.Options == OptionsTree || p.Options == OptionsSummary
}

type wire struct {
	Options         string `json:"options"`
	Personalization bool   `json:"personalization"`
	Images          bool   `json:"images"`
}

// MarshalJSON writes the effective settings.
func (p Print) MarshalJSON() ([]byte, error) { return json.Marshal(wire(p.OrDefault())) }

// UnmarshalJSON gives the missing settings their default.
func (p *Print) UnmarshalJSON(data []byte) error {
	w := wire(Default())
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	*p = Print(w).OrDefault()
	return nil
}

// Override returns p changed by the query parameters options, personalization and images, whether
// there was one, and the invalid ones.
func (p Print) Override(q url.Values) (Print, bool, map[string]string) {
	p = p.OrDefault()
	set, invalid := false, map[string]string{}
	if v := q.Get("options"); v != "" {
		p.Options, set = v, true
		if !p.Valid() {
			invalid["options"] = "oneof"
		}
	}
	for name, dst := range map[string]*bool{"personalization": &p.Personalization, "images": &p.Images} {
		v := q.Get(name)
		if v == "" {
			continue
		}
		b, err := strconv.ParseBool(v)
		if err != nil {
			invalid[name] = "boolean"
		}
		*dst, set = b, true
	}
	return p, set, invalid
}
