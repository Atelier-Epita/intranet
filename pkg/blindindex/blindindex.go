// Package blindindex searches encrypted names without storing them in clear.
//
// At write time each folded name token and its prefixes (3+ runes) are turned into a truncated
// HMAC-SHA256 keyed with a service secret; queries hash their tokens the same way and match
// with $all.
//
// Privacy: the index is deterministic. Someone holding the database but not the key learns
// nothing about names directly, but can see that two documents share a token (equality and
// frequency analysis). With the key, guessing common names is cheap, so the key is as sensitive
// as the KEK. Tokens must be removed when the personal data is erased.
package blindindex

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"github.com/Atelier-Epita/intranet/pkg/text"
)

const (
	minPrefix = 3
	maxToken  = 20
	maxQuery  = 5
)

// tokens splits the folded s into words, truncated to the indexed length.
func tokens(s string) []string {
	words := text.Tokens(s)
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
		for _, tok := range tokens(n) {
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
	toks := tokens(q)
	out := make([]string, 0, min(len(toks), maxQuery))
	for _, t := range toks[:min(len(toks), maxQuery)] {
		out = append(out, x.hash(t))
	}
	return out
}
