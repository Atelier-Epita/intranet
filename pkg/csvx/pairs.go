package csvx

import (
	"errors"
	"maps"
	"slices"
	"strings"
)

// ParsePairs parses a cell holding "key=value|key=value".
func ParsePairs(s string) (map[string]string, error) {
	out := map[string]string{}
	for kv := range strings.SplitSeq(s, "|") {
		if kv = strings.TrimSpace(kv); kv == "" {
			continue
		}
		k, v, ok := strings.Cut(kv, "=")
		if k = strings.TrimSpace(k); !ok || k == "" {
			return nil, errors.New("expected key=value pairs separated by |")
		}
		out[k] = strings.TrimSpace(v)
	}
	return out, nil
}

// FormatPairs is the inverse of ParsePairs, sorted by key.
func FormatPairs(m map[string]string) string {
	parts := make([]string, 0, len(m))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		parts = append(parts, k+"="+m[k])
	}
	return strings.Join(parts, "|")
}
