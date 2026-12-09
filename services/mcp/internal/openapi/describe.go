package openapi

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

const (
	maxDepth = 3
	maxEnum  = 12
	maxDesc  = 600
)

// Line is the one-line summary used in search results.
func (o *Operation) Line() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s %s", o.ID, o.Method, o.Path)
	if o.Summary != "" {
		b.WriteString(" - " + o.Summary)
	}
	if o.StepUp {
		b.WriteString(" [step-up: web app only]")
	} else if !o.JSON {
		b.WriteString(" [upload: web app only]")
	}
	return b.String()
}

// Describe renders the operation contract in a compact TypeScript-like notation
// (`*` marks required fields).
func (o *Operation) Describe() string {
	var b strings.Builder
	b.WriteString(o.Line())
	if d := strings.TrimSpace(o.Desc); d != "" {
		b.WriteString("\n" + clip(d, maxDesc))
	}
	if o.Permission != "" {
		b.WriteString("\nperm: " + o.Permission)
	}
	if len(o.Params) > 0 {
		b.WriteString("\nparams:")
		for _, p := range o.Params {
			fmt.Fprintf(&b, "\n  %s%s (%s): %s", p.Name, star(p.Required), p.In, o.schema(p.Schema, 0))
			if p.Desc != "" {
				b.WriteString(" - " + clip(oneLine(p.Desc), 160))
			}
		}
	}
	if o.Body != nil {
		fmt.Fprintf(&b, "\nbody%s: %s", star(o.BodyRequired), o.schema(o.Body, 0))
	}
	return b.String()
}

func star(req bool) string {
	if req {
		return "*"
	}
	return ""
}

// schema renders a JSON schema; nested objects deeper than maxDepth collapse to "object".
func (o *Operation) schema(s map[string]any, depth int) string {
	if s == nil {
		return "any"
	}
	if r, ok := resolve(o.doc, s).(map[string]any); ok {
		s = r
	}
	if e, ok := s["enum"].([]any); ok {
		return enum(e)
	}
	if c, ok := s["const"]; ok {
		return fmt.Sprintf("%q", fmt.Sprint(c))
	}
	for _, k := range []string{"oneOf", "anyOf"} {
		if alts, ok := s[k].([]any); ok {
			parts := make([]string, 0, len(alts))
			for _, a := range alts {
				m, _ := a.(map[string]any)
				parts = append(parts, o.schema(m, depth))
			}
			return strings.Join(parts, "|")
		}
	}
	if all, ok := s["allOf"].([]any); ok {
		return o.object(mergeAll(o.doc, all), depth)
	}
	switch t := typeOf(s); t {
	case "object":
		return o.object(s, depth)
	case "array":
		items, _ := s["items"].(map[string]any)
		return o.schema(items, depth) + "[]"
	case "":
		return "any"
	default:
		return scalar(t, s)
	}
}

func (o *Operation) object(s map[string]any, depth int) string {
	props, _ := s["properties"].(map[string]any)
	if len(props) == 0 {
		if ap, ok := s["additionalProperties"].(map[string]any); ok {
			return "{[k]: " + o.schema(ap, depth+1) + "}"
		}
		return "object"
	}
	if depth >= maxDepth {
		return "object"
	}
	req := map[string]bool{}
	if r, ok := s["required"].([]any); ok {
		for _, n := range r {
			req[fmt.Sprint(n)] = true
		}
	}
	names := make([]string, 0, len(props))
	for n := range props {
		names = append(names, n)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, n := range names {
		p, _ := props[n].(map[string]any)
		if r, ok := resolve(o.doc, p).(map[string]any); ok && truthy(r["readOnly"]) {
			continue
		}
		parts = append(parts, n+star(req[n])+": "+o.schema(p, depth+1))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// mergeAll flattens allOf members into one object schema.
func mergeAll(doc map[string]any, all []any) map[string]any {
	props, req := map[string]any{}, []any{}
	for _, a := range all {
		m, _ := resolve(doc, a).(map[string]any)
		if p, ok := m["properties"].(map[string]any); ok {
			for k, v := range p {
				props[k] = v
			}
		}
		if r, ok := m["required"].([]any); ok {
			req = append(req, r...)
		}
	}
	return map[string]any{"type": "object", "properties": props, "required": req}
}

func typeOf(s map[string]any) string {
	switch t := s["type"].(type) {
	case string:
		return t
	case []any:
		for _, v := range t {
			if v != "null" {
				return fmt.Sprint(v)
			}
		}
	}
	if _, ok := s["properties"]; ok {
		return "object"
	}
	return ""
}

func scalar(t string, s map[string]any) string {
	var extra []string
	if f, ok := s["format"].(string); ok {
		extra = append(extra, f)
	}
	lo, hasLo := s["minimum"]
	hi, hasHi := s["maximum"]
	if hasLo || hasHi {
		extra = append(extra, fmt.Sprintf("%v..%v", orEmpty(lo, hasLo), orEmpty(hi, hasHi)))
	}
	if d, ok := s["default"]; ok {
		extra = append(extra, fmt.Sprintf("=%v", d))
	}
	if t == "integer" {
		t = "int"
	}
	if len(extra) == 0 {
		return t
	}
	return t + "(" + strings.Join(extra, ",") + ")"
}

func orEmpty(v any, ok bool) string {
	if !ok {
		return ""
	}
	return fmt.Sprint(v)
}

func enum(vals []any) string {
	parts := make([]string, 0, min(len(vals), maxEnum)+1)
	for i, v := range vals {
		if i == maxEnum {
			parts = append(parts, "…")
			break
		}
		parts = append(parts, fmt.Sprintf("%q", fmt.Sprint(v)))
	}
	return strings.Join(parts, "|")
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// Search ranks operations matching every query word (ID, summary, path, permission, description);
// service restricts the results to one service.
func (c *Catalog) Search(query, service string, limit int) []*Operation {
	words := strings.FieldsFunc(strings.ToLower(query), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	type hit struct {
		op    *Operation
		score int
	}
	var hits []hit
	for _, o := range c.ops {
		if service != "" && o.Service != strings.ToLower(service) {
			continue
		}
		if s := o.score(words); s > 0 {
			hits = append(hits, hit{o, s})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	out := make([]*Operation, 0, min(limit, len(hits)))
	for i := 0; i < len(hits) && i < limit; i++ {
		out = append(out, hits[i].op)
	}
	return out
}

// score is 0 unless every word matches; names weigh more than descriptions.
func (o *Operation) score(words []string) int {
	if len(words) == 0 {
		return 1
	}
	id, sum := strings.ToLower(o.ID+" "+o.Path), strings.ToLower(o.Summary+" "+o.Permission)
	desc := strings.ToLower(o.Desc)
	total := 0
	for _, w := range words {
		switch {
		case strings.Contains(id, w):
			total += 3
		case strings.Contains(sum, w):
			total += 2
		case strings.Contains(desc, w):
			total++
		default:
			return 0
		}
	}
	return total
}
