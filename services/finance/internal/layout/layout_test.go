package layout

import (
	"encoding/json"
	"net/url"
	"reflect"
	"strconv"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

func line(id, parent, desc string, quantity, cents int64) money.Line {
	return money.Line{ID: id, ParentID: parent, Description: desc, Quantity: quantity, UnitPriceCents: cents, VATRateBP: 2000}
}

func text(l money.Line, s string) money.Line {
	l.Personalization = append(l.Personalization, money.Personalization{Key: "t", Label: "Texte", Type: money.TypeText, Text: s})
	return l
}

func picture(l money.Line, id, sha string) money.Line {
	l.Personalization = append(l.Personalization, money.Personalization{Key: "d", Label: "Visuel", Type: money.TypeImage,
		Files: []money.File{{ID: id, Name: id + ".png", ContentType: "image/png", SHA256: sha}}})
	return l
}

// order is two articles with options, components at two depths, and an adjustment.
func order() []money.Line {
	notImage := line("b2", "b", "Notice", 1000, 0)
	notImage.Personalization = []money.Personalization{{Key: "f", Label: "Plan", Type: money.TypeFile,
		Files: []money.File{{ID: "stl", Name: "plan.stl", ContentType: "model/stl"}}}}
	lines := []money.Line{
		picture(line("a", "", "Sweat\nTaille M", 3000, 2500), "x", "same"),
		text(line("a1", "a", "Citation", 3333, 333), "Marie"),
		line("a11", "a1", "Fil doré", 1000, 150),
		line("a12", "a1", "Aiguille", 2000, 0),
		line("b", "", "Boîte", 1000, 5000),
		text(line("b1", "b", "Citation", 3333, 333), "Paul\n\tet\x07 Zoé"),
		line("b11", "b1", "Aiguille", 500, 0),
		notImage,
		line("b21", "b2", "Fil doré", 1000, 150),
		picture(line("b22", "b2", "Autocollant", 1000, 0), "y", "same"),
		{ID: "z", Kind: money.KindAdjustment, Description: "Remise", Quantity: -1000, UnitPriceCents: 100, VATRateBP: 2000},
	}
	money.Compute(lines)
	return lines
}

func numbers(rows []Row) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Number+" "+Title(r.Line))
	}
	return out
}

func equal(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got %q\nwant %q", what, got, want)
	}
}

func TestTree(t *testing.T) {
	l := Of(order(), Print{})
	equal(t, "rows", numbers(l.Rows), []string{"1 Sweat", "1.1 Citation", "1.1.1 Fil doré", "1.1.2 Aiguille", "2 Boîte", "2.1 Citation",
		"2.1.1 Aiguille", "2.2 Notice", "2.2.1 Fil doré", "2.2.2 Autocollant", "3 Remise"})
	equal(t, "text", l.Rows[5].Texts, []string{"Texte : Paul / et Zoé"})
	equal(t, "file name", l.Rows[7].Texts, []string{"Plan : plan.stl"})
	if len(l.Options) != 0 || !l.Numbered || l.Rows[2].Level != 2 {
		t.Errorf("layout %+v", l)
	}
	if len(l.Figures) != 1 || l.Figures[0].Lines() != "lignes 1, 2.2.2" || l.Figures[0].File.ID != "x" {
		t.Errorf("figures %+v", l.Figures)
	}
}

func TestSummary(t *testing.T) {
	lines := order()
	l := Of(lines, Print{Options: OptionsSummary, Personalization: true, Images: true})
	equal(t, "rows", numbers(l.Rows), []string{"1 Sweat", "2 Boîte", "3 Remise"})
	equal(t, "options", numbers(l.Options), []string{"4 Citation", "5 Fil doré"})
	equal(t, "components", l.Rows[1].Texts, []string{"Comprend : Notice × 1, Autocollant × 1", "Notice – Plan : plan.stl", "Autocollant – Visuel : y.png"})
	equal(t, "option", l.Options[0].Texts, []string{"Comprend : Aiguille × 2,5", "Texte : Marie (ligne 1) ; Paul / et Zoé (ligne 2)"})
	equal(t, "figure", l.Figures[0].Lines(), "lignes 1, 2")
	if o := l.Options[0].Line; o.Quantity != 6666 || o.NetCents != lines[1].NetCents+lines[5].NetCents || o.VATCents != lines[1].VATCents+lines[5].VATCents {
		t.Errorf("sums %+v", o)
	}
	equal(t, "input unchanged", lines, order())
}

// TestSummaryKeepsTotals sums nets whose recomputation would give another amount.
func TestSummaryKeepsTotals(t *testing.T) {
	lines := []money.Line{line("r", "", "R", 1000, 100)}
	for i := range 3 {
		lines = append(lines, line(strconv.Itoa(i), "r", "O", 500, 1)) // 0.5 cent, rounded to 1
	}
	discounted := line("d", "r", "O", 500, 1)
	discounted.DiscountBP = 100
	lines = append(lines, discounted)
	want := money.Compute(lines).NetCents
	l := Of(lines, Print{Options: OptionsSummary})
	if len(l.Options) != 2 || l.Options[0].Line.NetCents != 3 || money.LineNet(l.Options[0].Line) == 3 {
		t.Fatalf("options %+v", l.Options)
	}
	var got int64
	for _, r := range append(l.Rows, l.Options...) {
		got += r.Line.NetCents
	}
	if got != want {
		t.Errorf("total %d, want %d", got, want)
	}
}

func TestSwitches(t *testing.T) {
	l := Of(order(), Print{Options: OptionsSummary})
	if len(l.Figures) != 0 || l.Options[0].Texts[0] != "Comprend : Aiguille × 2,5" || len(l.Options[0].Texts) != 1 {
		t.Errorf("without personalisation %+v", l)
	}
	old := []money.Line{{Description: "A"}, {Description: "B"}, {Description: "C", ParentID: "lost"}}
	for _, p := range []Print{{}, {Options: OptionsSummary}} {
		if l := Of(old, p); l.Numbered || len(l.Rows) != 3 || l.Rows[2].Number != "3" {
			t.Errorf("old document %+v", l)
		}
	}
}

func TestLineNumbers(t *testing.T) {
	var many, tree []string
	for i := range 30 {
		many, tree = append(many, strconv.Itoa(i+1)), append(tree, strconv.Itoa(i+1)+".1")
	}
	equal(t, "one", lineNumbers([]string{"4"}), "ligne 4")
	equal(t, "range", lineNumbers(many), "lignes 1 à 30")
	equal(t, "mixed", lineNumbers([]string{"1", "2", "4", "5", "6", "9"}), "lignes 1, 2, 4 à 6, 9")
	equal(t, "cut", lineNumbers(tree), "lignes 1.1, 2.1, 3.1, 4.1, 5.1, 6.1, 7.1, 8.1, 9.1, 10.1, 11.1, 12.1, 13.1, 14.1, 15.1, 16.1, 17.1, 18.1, 19.1, 20.1 et 10 autres")
}

func TestPrint(t *testing.T) {
	for in, want := range map[string]Print{
		`{}`:                                   Default(),
		`{"options":"summary","images":false}`: {Options: OptionsSummary, Personalization: true},
		`{"options":""}`:                       Default(),
	} {
		var p Print
		if err := json.Unmarshal([]byte(in), &p); err != nil || p != want {
			t.Errorf("%s: %+v %v", in, p, err)
		}
	}
	var p Print
	if json.Unmarshal([]byte(`{"images":"x"}`), &p) == nil {
		t.Error("invalid boolean accepted")
	}
	if b, err := json.Marshal(Print{}); err != nil || string(b) != `{"options":"tree","personalization":true,"images":true}` {
		t.Errorf("zero value %s %v", b, err)
	}
	if (Print{Options: "list"}).Valid() || !(Print{}).Valid() {
		t.Error("Valid")
	}
	q := func(s string) url.Values { v, _ := url.ParseQuery(s); return v }
	if p, set, bad := (Print{}).Override(q("options=summary&images=false")); p.Options != OptionsSummary || p.Images || !p.Personalization || !set || len(bad) != 0 {
		t.Errorf("override %+v %v %v", p, set, bad)
	}
	if _, set, bad := (Print{}).Override(q("options=&x=1")); set || len(bad) != 0 {
		t.Error("nothing to override")
	}
	if _, _, bad := (Print{}).Override(q("options=a&personalization=b")); len(bad) != 2 {
		t.Errorf("invalid %v", bad)
	}
}
