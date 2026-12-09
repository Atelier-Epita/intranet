// Package compact shrinks JSON answers for language models: empty values are dropped, long
// strings trimmed and oversized pages cut with an explicit hint.
package compact

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"strconv"
	"unicode/utf8"
)

// MaxString is the longest string value kept whole.
const MaxString = 800

// Value removes nulls, empty strings, empty arrays and empty objects, and trims long strings.
func Value(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, e := range t {
			if e = Value(e); !empty(e) {
				out[k] = e
			}
		}
		return out
	case []any:
		out := make([]any, 0, len(t))
		for _, e := range t {
			if e = Value(e); !empty(e) {
				out = append(out, e)
			}
		}
		return out
	case string:
		return trim(t)
	}
	return v
}

func empty(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return t == ""
	case map[string]any:
		return len(t) == 0
	case []any:
		return len(t) == 0
	}
	return false
}

func trim(s string) string {
	if len(s) <= MaxString {
		return s
	}
	cut := MaxString
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…(+" + strconv.Itoa(len(s)-cut) + " bytes)"
}

// JSON compacts a raw JSON document and renders it within maxBytes. Pages ({"items": [...]})
// are cut to the items that fit, with a "truncated" hint replacing next_cursor; other documents
// are cut as text.
func JSON(raw []byte, maxBytes int) string {
	var v any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return Text(string(raw), maxBytes)
	}
	v = Value(v)
	out := marshal(v)
	if len(out) <= maxBytes {
		return out
	}
	if page, ok := v.(map[string]any); ok {
		if items, ok := page["items"].([]any); ok && len(items) > 1 {
			if s, ok := cutPage(page, items, maxBytes); ok {
				return s
			}
		}
	}
	return Text(out, maxBytes)
}

// cutPage keeps the largest non-empty prefix of items that fits (binary search on the count);
// it reports false when not even one item fits.
func cutPage(page map[string]any, items []any, maxBytes int) (string, bool) {
	page = maps.Clone(page)
	delete(page, "next_cursor")
	lo, hi := 1, len(items)
	best := ""
	for lo <= hi {
		n := (lo + hi) / 2
		page["items"] = items[:n]
		page["truncated"] = fmt.Sprintf("%d of %d items shown; retry with limit=%d to page through the rest", n, len(items), n)
		if s := marshal(page); len(s) <= maxBytes {
			best, lo = s, n+1
		} else {
			hi = n - 1
		}
	}
	return best, best != ""
}

// Text cuts s to maxBytes with a hint.
func Text(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	const hint = "\n…[truncated: answer too large; narrow the request or lower limit]"
	cut := max(maxBytes-len(hint), 0)
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + hint
}

func marshal(v any) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return string(bytes.TrimRight(b.Bytes(), "\n"))
}
