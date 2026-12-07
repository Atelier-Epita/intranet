package category

import (
	"slices"
	"strings"
	"unicode"
)

// Suggestion is a candidate category for a bank transaction with a 0-100 score.
type Suggestion struct {
	ID     string `bson:"id" json:"id"`
	Score  int    `bson:"score" json:"score"`
	Reason string `bson:"reason" json:"reason"`
}

// MaxSuggestions bounds the suggestions kept per transaction.
const MaxSuggestions = 3

var accents = strings.NewReplacer("à", "a", "â", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e", "î", "i", "ï", "i",
	"ô", "o", "ö", "o", "ù", "u", "û", "u", "ü", "u", "ç", "c", "œ", "oe")

// Normalize lowers s, folds French accents and reduces it to space separated words, so keywords
// match whole words only.
func Normalize(s string) string {
	s = accents.Replace(strings.ToLower(s))
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

var normalized = func() map[string][]string {
	m := make(map[string][]string, len(Defaults))
	for _, d := range Defaults {
		for _, k := range d.Keywords {
			m[d.ID] = append(m[d.ID], Normalize(k))
		}
	}
	return m
}()

// Applies tells whether a category of the given direction fits a transaction direction.
func Applies(direction string, incoming bool) bool {
	return direction == Both || (direction == Credit) == incoming
}

// Classify ranks the system categories fitting the transaction direction by keyword hits in the
// counterparty and the remittance text.
func Classify(counterparty, remittance string, incoming bool) []Suggestion {
	text := " " + Normalize(counterparty+" "+remittance) + " "
	var out []Suggestion
	for _, d := range Defaults {
		if !Applies(d.Direction, incoming) {
			continue
		}
		hits, first := 0, ""
		for _, k := range normalized[d.ID] {
			if k != "" && strings.Contains(text, " "+k+" ") {
				if hits == 0 {
					first = k
				}
				hits++
			}
		}
		if hits > 0 {
			out = append(out, Suggestion{ID: d.ID, Score: min(85, 45+15*hits), Reason: "keyword:" + first})
		}
	}
	slices.SortStableFunc(out, func(a, b Suggestion) int { return b.Score - a.Score })
	return out[:min(len(out), MaxSuggestions)]
}
