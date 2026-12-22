// Package text normalises strings for the search token index.
package text

import (
	"regexp"
	"strings"
	"unicode"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var ligatures = strings.NewReplacer("œ", "oe", "Œ", "oe", "æ", "ae", "Æ", "ae", "ß", "ss")

// Fold lowercases s and removes accents ("Perçeuse Élec" → "perceuse elec").
func Fold(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, ligatures.Replace(s))
	if err != nil {
		out = s
	}
	return strings.ToLower(out)
}

// Tokens splits the folded s into alphanumeric words.
func Tokens(s string) []string {
	return strings.FieldsFunc(Fold(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// Terms returns the distinct tokens of every value, plus each value folded whole
// without separators (so "A-0001Z" matches "a0001z" and "a-00").
func Terms(values ...string) []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(t string) {
		if t != "" && !seen[t] && len(t) <= 64 {
			seen[t] = true
			out = append(out, t)
		}
	}
	for _, v := range values {
		toks := Tokens(v)
		for _, t := range toks {
			add(t)
		}
		if len(toks) > 1 {
			add(strings.Join(toks, ""))
		}
	}
	return out
}

// MaxQueryTokens bounds the number of words used by a narrowed search.
const MaxQueryTokens = 5

// Match returns the filter value requiring every query word to prefix-match a term, or nil.
func Match(query string) bson.D {
	toks := Tokens(query)
	if len(toks) == 0 {
		return nil
	}
	res := bson.A{}
	for _, t := range toks[:min(len(toks), MaxQueryTokens)] {
		res = append(res, bson.Regex{Pattern: "^" + regexp.QuoteMeta(t)})
	}
	return bson.D{{Key: "$all", Value: res}}
}
