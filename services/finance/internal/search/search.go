// Package search builds the blind index used to search customers and suppliers by name.
//
// Names of individual customers and suppliers are encrypted, so they cannot be searched in clear.
// At write time each folded name token and its prefixes (3+ runes) are turned into
// a truncated HMAC-SHA256 keyed with a service secret; queries hash their tokens the
// same way and match with $all.
//
// Privacy: the index is deterministic. Someone holding the database but not the key
// learns nothing about names directly, but can see that two documents share a token
// (equality and frequency analysis). With the key, guessing common names is cheap, so
// the key is as sensitive as the KEK. Tokens are removed when a party is deleted.
package search

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	minPrefix = 3
	maxToken  = 20
	maxQuery  = 5
)

var ligatures = strings.NewReplacer("œ", "oe", "Œ", "oe", "æ", "ae", "Æ", "ae", "ß", "ss")

// Fold lowercases s and removes accents ("Élodie" → "elodie").
func Fold(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, ligatures.Replace(s))
	if err != nil {
		out = s
	}
	return strings.ToLower(out)
}

// Tokens splits the folded s into alphanumeric words, truncated to the indexed length.
func Tokens(s string) []string {
	words := strings.FieldsFunc(Fold(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for i, w := range words {
		if r := []rune(w); len(r) > maxToken {
			words[i] = string(r[:maxToken])
		}
	}
	return words
}

// Index hashes tokens with a key.
type Index struct {
	key []byte
}

// New returns an index keyed with key.
func New(key []byte) *Index { return &Index{key: key} }

func (x *Index) hash(t string) string {
	m := hmac.New(sha256.New, x.key)
	m.Write([]byte(t))
	return hex.EncodeToString(m.Sum(nil)[:12])
}

// Terms returns the hashed tokens and prefixes of the given names.
func (x *Index) Terms(names ...string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, n := range names {
		for _, tok := range Tokens(n) {
			r := []rune(tok)
			for l := min(minPrefix, len(r)); l <= len(r); l++ {
				if h := x.hash(string(r[:l])); !seen[h] {
					seen[h] = true
					out = append(out, h)
				}
			}
		}
	}
	return out
}

// Query returns the hashed tokens of a search query; tokens shorter than 3 runes are
// only matched when they are whole words.
func (x *Index) Query(q string) []string {
	toks := Tokens(q)
	out := make([]string, 0, min(len(toks), maxQuery))
	for _, t := range toks[:min(len(toks), maxQuery)] {
		out = append(out, x.hash(t))
	}
	return out
}
