package template

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

func cents(t *testing.T, eur string) int {
	t.Helper()
	n, err := strconv.Atoi(strings.Map(func(r rune) rune {
		if r == '-' || r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, eur))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// TestOldTemplates: a template that prints quote.lines one after the other, knowing only the first
// fields, shows every amount once and the personalisation, in both layouts.
func TestOldTemplates(t *testing.T) {
	for i, v := range Samples()[:2] {
		sum, all := 0, ""
		for _, l := range v.Lines {
			sum += cents(t, l.Total)
			all += l.Title + "\n" + l.Details + "\n"
		}
		if sum != cents(t, v.Totals.Net) {
			t.Errorf("sample %d: lines add up to %d, total %s", i, sum, v.Totals.Net)
		}
		for _, want := range []string{"Fil doré", "Texte : Mesurer deux fois, / couper une fois", "Visuel : logo-club.png"} {
			if !strings.Contains(all, want) {
				t.Errorf("sample %d: %q missing", i, want)
			}
		}
	}
	tree, summary := Samples()[0], Samples()[1]
	if l := tree.Lines[2]; l.Number != "1.1.1" || l.Level != 2 || l.Section != "" {
		t.Errorf("tree %+v", l)
	}
	if l := summary.Lines[5]; l.Title != "Broderie cœur" || l.Quantity != "30" || l.Number != "6" || l.Level != 0 || l.Section != sectionOptions {
		t.Errorf("summary %+v", l)
	}
	if p := tree.Pictures; len(p) != 2 || p[1].File != "quote-pictures/2.jpg" || p[1].Name != "logo-club.png" || p[1].Lines != "lignes 1.2, 2.1" {
		t.Errorf("pictures %+v", tree.Pictures)
	}
	if tree.Totals.Net != summary.Totals.Net || tree.Totals.Gross != summary.Totals.Gross {
		t.Error("the layout changes the totals")
	}
}

func TestLongDetails(t *testing.T) {
	long := strings.Repeat("Un texte. ", 1000)
	v := ViewOf(doc.Document{Lines: []money.Line{{Description: "A\n" + strings.Repeat("b\n", 60)},
		{Description: "B", Personalization: []money.Personalization{{Key: "a", Label: "Texte", Type: money.TypeText, Text: long}}}}})
	if n := strings.Count(v.Lines[0].Details, "\n"); n != maxDetailLines-1 || !strings.HasSuffix(v.Lines[0].Details, "…") {
		t.Errorf("%d lines", n)
	}
	if l := v.Lines[1]; len([]rune(l.Details)) != maxDetails+1 || !strings.HasSuffix(l.FullDetails, "Un texte.") {
		t.Errorf("%d characters", len([]rune(l.Details)))
	}
	v.Totals = Samples()[0].Totals
	_, fields, err := renderer(t).RenderForSignature(t.Context(), Builtin(), v)
	if err != nil || len(fields) == 0 || fields[0].Page < 3 {
		t.Errorf("a long row must continue on the next page: %v", err)
	}
}

// TestPicturesWithinLimits prints as many pictures as a quote may have, as heavy as they can be.
func TestPicturesWithinLimits(t *testing.T) {
	noise := image.NewRGBA(image.Rect(0, 0, 480, 480))
	random := rand.New(rand.NewPCG(1, 2))
	d := doc.Document{Print: layout.Default(), Pictures: map[string]layout.Picture{}}
	size := 0
	for i := range 30 {
		id := strconv.Itoa(i)
		f := money.File{ID: id, Name: "dessin.png", ContentType: "image/png"}
		d.Lines = append(d.Lines, money.Line{Description: "A", Personalization: []money.Personalization{{Key: "a", Label: "A", Type: money.TypeImage, Files: []money.File{f}}}})
		if i >= 24 { // only named
			continue
		}
		for j := range noise.Pix {
			noise.Pix[j] = uint8(random.UintN(256))
		}
		var out bytes.Buffer
		if err := jpeg.Encode(&out, noise, nil); err != nil {
			t.Fatal(err)
		}
		size += out.Len()
		d.Pictures[id] = layout.Picture{JPEG: out.Bytes(), Width: 480, Height: 480}
	}
	out, err := renderer(t).Render(t.Context(), Builtin(), ViewOf(d))
	if err != nil || len(out) < size {
		t.Fatalf("%d bytes for %d of pictures: %v", len(out), size, err)
	}
}

// TestOlderIntranet: the built-in template prints the data of a release without line trees, which
// runs beside this one during an update or after a rollback.
func TestOlderIntranet(t *testing.T) {
	raw, err := json.Marshal(Samples()[0])
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	delete(data, "pictures")
	for _, l := range data["lines"].([]any) {
		for _, k := range []string{"number", "level", "section", "full_details"} {
			delete(l.(map[string]any), k)
		}
	}
	if raw, err = json.Marshal(data); err != nil {
		t.Fatal(err)
	}
	b := Builtin()
	b["main.typ"] = bytes.Replace(b["main.typ"], []byte(`#import "atelier.typ": *`),
		[]byte("#import \"atelier.typ\": *\n#let quote = json(\"old.json\")"), 1)
	b["old.json"] = raw
	if _, _, err := renderer(t).RenderForSignature(t.Context(), b, Samples()[0]); err != nil {
		t.Error(err)
	}
}
