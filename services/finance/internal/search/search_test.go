package search

import (
	"slices"
	"testing"
)

func TestFoldAndTokens(t *testing.T) {
	if got := Fold("Élodie Œuvre"); got != "elodie oeuvre" {
		t.Fatalf("fold %q", got)
	}
	toks := Tokens("Jean-Éric  d'Arc 42 abcdefghijklmnopqrstuvwxyz")
	want := []string{"jean", "eric", "d", "arc", "42", "abcdefghijklmnopqrst"}
	if !slices.Equal(toks, want) {
		t.Fatalf("tokens %v", toks)
	}
}

func TestIndex(t *testing.T) {
	x := New([]byte("k1"))
	terms := x.Terms("Élodie", "Martin", "Martin")
	// elodie: elo, elod, elodi, elodie (4); martin: mar..martin (4) — duplicates removed.
	if len(terms) != 8 {
		t.Fatalf("terms %d", len(terms))
	}
	for _, q := range []string{"elo", "MART", "élodie martin"} {
		for _, h := range x.Query(q) {
			if !slices.Contains(terms, h) {
				t.Fatalf("query %q does not match", q)
			}
		}
	}
	if h := x.Query("el"); len(h) != 1 || slices.Contains(terms, h[0]) {
		t.Fatal("short tokens only match whole words")
	}
	if short := x.Terms("Li"); len(short) != 1 || x.Query("li")[0] != short[0] {
		t.Fatal("short names are indexed whole")
	}
	if len(x.Query("a b c d e f g")) != maxQuery {
		t.Fatal("query tokens bounded")
	}
	if New([]byte("k2")).Query("elo")[0] == x.Query("elo")[0] {
		t.Fatal("hashes depend on the key")
	}
}
