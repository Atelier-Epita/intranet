package text

import (
	"slices"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestFold(t *testing.T) {
	if got := Fold("Perçeuse Élec Œuvre"); got != "perceuse elec oeuvre" {
		t.Fatal(got)
	}
	if got := Tokens("Scie-sauteuse 18V (Bosch)"); !slices.Equal(got, []string{"scie", "sauteuse", "18v", "bosch"}) {
		t.Fatal(got)
	}
}

func TestTerms(t *testing.T) {
	got := Terms("A-7K3Q", "Scie scie", "", strings.Repeat("x", 65))
	if !slices.Equal(got, []string{"a", "7k3q", "a7k3q", "scie", "sciescie"}) {
		t.Fatal(got)
	}
}

func TestMatch(t *testing.T) {
	if Match(" ?! ") != nil {
		t.Fatal("empty query matched")
	}
	m := Match("a b c d e f g")
	if len(m[0].Value.(bson.A)) != MaxQueryTokens {
		t.Fatal(m)
	}
}
