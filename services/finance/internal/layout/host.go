package layout

import (
	"slices"
	"strings"
	"unicode"

	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// host is a line being printed with what belongs to it.
type host struct {
	line       money.Line
	components []component
	fields     []*field
	files      []money.File
}

type component struct {
	title, unit string
	quantity    int64
}

// field is a personalisation field with its different values.
type field struct {
	label  string
	values []*value
}

type value struct {
	text string
	// roots are the numbers of the root lines using it, in the summary.
	roots []string
}

func newHost(l money.Line) *host { return &host{line: l} }

// include adds a line without price; the quantities of the same component are summed.
func (h *host) include(l money.Line) {
	title := Title(l)
	i := slices.IndexFunc(h.components, func(c component) bool { return c.title == title && c.unit == l.Unit })
	if i < 0 {
		h.components = append(h.components, component{title: title, unit: l.Unit, quantity: l.Quantity})
		return
	}
	h.components[i].quantity += l.Quantity
}

func (h *host) included() string {
	if len(h.components) == 0 {
		return ""
	}
	parts := make([]string, len(h.components))
	for i, c := range h.components {
		parts[i] = strings.TrimSpace(c.title + " × " + Quantity(c.quantity) + " " + c.unit)
	}
	return "Comprend : " + strings.Join(parts, ", ")
}

// fill adds the personalisation of l, a line summed up in h; of names the component it is for.
func (h *host) fill(l money.Line, of, root string) {
	for _, p := range l.Personalization {
		label := p.Label
		if of != "" {
			label = of + " – " + label
		}
		h.files = append(h.files, p.Files...)
		var parts []string
		if t := oneLine(p.Text); t != "" {
			parts = append(parts, t)
		}
		for _, f := range p.Files {
			parts = append(parts, oneLine(f.Name))
		}
		if len(parts) > 0 {
			h.add(label, strings.Join(parts, ", "), root)
		}
	}
}

func (h *host) add(label, text, root string) {
	i := slices.IndexFunc(h.fields, func(f *field) bool { return f.label == label })
	if i < 0 {
		i = len(h.fields)
		h.fields = append(h.fields, &field{label: label})
	}
	f := h.fields[i]
	j := slices.IndexFunc(f.values, func(v *value) bool { return v.text == text })
	if j < 0 {
		j = len(f.values)
		f.values = append(f.values, &value{text: text})
	}
	if v := f.values[j]; root != "" && !slices.Contains(v.roots, root) {
		v.roots = append(v.roots, root)
	}
}

// texts returns one paragraph per field. When a summed-up option has several values, each one names
// its root lines.
func (h *host) texts() []string {
	out := make([]string, len(h.fields))
	for i, f := range h.fields {
		parts := make([]string, len(f.values))
		for j, v := range f.values {
			parts[j] = v.text
			if len(f.values) > 1 && len(v.roots) > 0 {
				parts[j] += " (" + lineNumbers(v.roots) + ")"
			}
		}
		out[i] = f.label + " : " + strings.Join(parts, " ; ")
	}
	return out
}

// oneLine prints a text of several lines on one, and drops the control characters.
func oneLine(s string) string {
	var lines []string
	for l := range strings.Lines(s) {
		l = strings.Join(strings.FieldsFunc(l, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
		if l != "" {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, " / ")
}
