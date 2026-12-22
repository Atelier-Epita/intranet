package api

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var hundredthsRe = regexp.MustCompile(`^(\d{1,12})(?:\.(\d{1,2}))?$`)

// parseHundredths parses a non-negative decimal with at most two decimals ("12,5" or "12.50 €")
// into hundredths: euros to cents, percentages to basis points.
func parseHundredths(s string) (int64, error) {
	s = strings.NewReplacer(",", ".", " ", "", "\u00a0", "", "€", "", "%", "").Replace(strings.TrimSpace(s))
	m := hundredthsRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("invalid amount")
	}
	whole, _ := strconv.ParseInt(m[1], 10, 64)
	frac := m[2]
	for len(frac) < 2 {
		frac += "0"
	}
	f, _ := strconv.ParseInt(frac, 10, 64)
	return whole*100 + f, nil
}

// formatHundredths formats hundredths with two decimals ("12.50"); trimmed drops ".00".
func formatHundredths(v int64, trimmed bool) string {
	s := fmt.Sprintf("%d.%02d", v/100, v%100)
	if trimmed {
		s = strings.TrimSuffix(strings.TrimSuffix(s, "0"), ".0")
		s = strings.TrimSuffix(s, ".")
	}
	return s
}

// parseBool accepts true/false, 1/0, yes/no, oui/non.
func parseBool(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "1", "yes", "oui", "vrai":
		return true, nil
	case "false", "0", "no", "non", "faux":
		return false, nil
	}
	return false, fmt.Errorf("expected true or false")
}
