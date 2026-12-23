package pdf_test

import (
	"bytes"
	"image"
	"image/jpeg"
	"strconv"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/pdf"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func pages(b []byte) int { return bytes.Count(b, []byte("/Type /Page\n")) }

// treeDocument has n articles with an option each, a personalisation and their own picture; only the
// first drawn pictures could be read.
func treeDocument(t *testing.T, n, drawn int) doc.Document {
	t.Helper()
	d := testenv.Document()
	d.Lines, d.Print, d.Pictures = nil, layout.Default(), map[string]layout.Picture{}
	for i := range n {
		id := strconv.Itoa(i)
		option := testenv.Line("Broderie", 1, 1000, 2000)
		option.ParentID = id
		option.Personalization = []money.Personalization{{Key: "design", Label: "Visuel", Type: money.TypeImage,
			Files: []money.File{{ID: id, Name: strings.Repeat("dessin ", 30*(i%2)) + id + ".png", ContentType: "image/png"}}}}
		root := testenv.Line("Sweat", 1, 2500, 2000)
		root.ID = id
		d.Lines = append(d.Lines, root, option)
		if i < drawn {
			var out bytes.Buffer
			img := image.NewGray(image.Rect(0, 0, 40, 20))
			img.Pix[i*8] = 255 // fpdf stores identical pictures once
			if err := jpeg.Encode(&out, img, nil); err != nil {
				t.Fatal(err)
			}
			d.Pictures[id] = layout.Picture{JPEG: out.Bytes(), Width: 40, Height: 20}
		}
	}
	d.Totals = money.Compute(d.Lines)
	return d
}

func TestRenderTree(t *testing.T) {
	d := treeDocument(t, 30, 26)
	tree, err := pdf.Render(d)
	if err != nil {
		t.Fatal(err)
	}
	d.Print.Options = layout.OptionsSummary
	summary, err := pdf.Render(d)
	if err != nil {
		t.Fatal(err)
	}
	if pages(summary) >= pages(tree) || bytes.Count(tree, []byte("/Subtype /Image")) != 26 {
		t.Errorf("%d pages summed up, %d in full, %d pictures", pages(summary), pages(tree), bytes.Count(tree, []byte("/Subtype /Image")))
	}
	d.Pictures = nil // nothing could be read: the names remain
	if b, err := pdf.Render(d); err != nil || bytes.Contains(b, []byte("/Subtype /Image")) {
		t.Errorf("without pictures: %v", err)
	}
}

// TestRenderLongRow: a text longer than a page continues on the next ones.
func TestRenderLongRow(t *testing.T) {
	d := testenv.Document()
	d.Lines[0].Description = strings.Repeat("ligne\n", 160)
	d.Lines[1].Personalization = []money.Personalization{{Key: "a", Label: "Texte", Type: money.TypeText, Text: strings.Repeat("Un texte assez long. ", 400)}}
	b, err := pdf.Render(d)
	if err != nil || pages(b) < 5 {
		t.Errorf("%d pages: %v", pages(b), err)
	}
}

// TestRenderEmoji: fpdf panics on characters above U+FFFF.
func TestRenderEmoji(t *testing.T) {
	const s = "Bravo 🎉"
	d := treeDocument(t, 1, 1)
	d.Seller.Name, d.Buyer.Name, d.Subject, d.Notes, d.Mentions[0].Text = s, s, s, s, s
	d.Lines[0].Description, d.Lines[0].Unit = s, "🎉"
	d.Lines[1].Personalization[0].Text, d.Lines[1].Personalization[0].Files[0].Name = s, s
	if _, _, err := pdf.RenderForSignature(d, pdf.Zone{Label: "Le client", Name: s}); err != nil {
		t.Fatal(err)
	}
	if d.Mentions[0].Text != s || d.Lines[0].Description != s {
		t.Error("the document was changed")
	}
}
