package template

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// Samples returns the fictitious quotes every template must print: an ordinary one, shown to staff,
// the same with its options summed up, a draft that uses every field over several pages, then the
// smallest one possible.
func Samples() []View {
	day := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	logo := money.File{ID: "logo", Name: "logo-club.png", ContentType: "image/png", SHA256: "logo"}
	back := money.File{ID: "back", Name: "dessin-dos.png", ContentType: "image/png", SHA256: "back"}
	usual := doc.Document{Number: "D-DEMO-2026-0001", Status: doc.Status{Label: "SIGNÉ", Positive: true}, IssueDate: day, DueDate: day.AddDate(0, 1, 0),
		Subject: "Devis de démonstration", PaymentDays: 30, LatePenalty: "3 fois le taux légal", Lines: sampleLines(logo, back),
		Seller: doc.Party{Name: "L'Atelier (démo)", SIRET: "12345678900012", VATNumber: "FR12123456789", Line1: "14-16 rue Voltaire",
			PostalCode: "94270", City: "Le Kremlin-Bicêtre", Country: "FR", Email: "tresorerie@example.org"},
		Buyer: doc.Party{Name: "Camille Durand", Line1: "1 rue de la Paix", PostalCode: "75002", City: "Paris", Country: "FR"},
		IBAN:  "FR7630006000011234567890189", BIC: "AGRIFRPP", Print: layout.Default(),
		Pictures: map[string]layout.Picture{
			logo.SHA256: samplePicture(480, 320, color.RGBA{R: 0x26, G: 0x38, B: 0x5e, A: 255}),
			back.SHA256: samplePicture(320, 480, color.RGBA{R: 0xff, G: 0xc7, B: 0x1e, A: 255}),
		}}
	usual.Totals = money.Compute(usual.Lines)

	summary := usual
	summary.Print.Options = layout.OptionsSummary

	full := usual
	full.Draft, full.Status, full.Number = true, doc.Status{}, ""
	full.Buyer.SIREN, full.Buyer.VATNumber, full.Buyer.Country = "987654321", "BE0123456789", "BE"
	full.Notes, full.LatePenalty = strings.Repeat("Une note assez longue. ", 60), strings.Repeat("pénalité ", 25)
	full.VATExemptionReason = "TVA non applicable, art. 293 B du CGI"
	full.Lines = nil
	for range 20 {
		full.Lines = append(full.Lines, usual.Lines...)
		full.Lines = append(full.Lines, money.Line{Description: strings.Repeat("Description longue ", 15), Quantity: 1000, UnitPriceCents: 12345678, VATRateBP: 550,
			Personalization: []money.Personalization{{Key: "text", Label: "Texte", Type: money.TypeText, Text: strings.Repeat("Un texte assez long. ", 90)}}})
	}
	full.Totals = money.Compute(full.Lines)

	least := doc.Document{Draft: true, IssueDate: day, DueDate: day, Lines: []money.Line{}}
	return []View{ViewOf(usual), ViewOf(summary), ViewOf(full), ViewOf(least)}
}

// sampleLines are two personalised articles with options, one on an option, and a plain line.
func sampleLines(logo, back money.File) []money.Line {
	text := func(key, label, s string) []money.Personalization {
		return []money.Personalization{{Key: key, Label: label, Type: money.TypeText, Text: s}}
	}
	picture := func(f money.File) []money.Personalization {
		return []money.Personalization{{Key: "design", Label: "Visuel", Type: money.TypeImage, Files: []money.File{f}}}
	}
	return []money.Line{
		{ID: "1", Description: "Sweat à capuche\nTaille M, bleu marine", Quantity: 20000, Unit: "unité", UnitPriceCents: 2500, VATRateBP: 2000},
		{ID: "11", ParentID: "1", Description: "Broderie dos grand format", Quantity: 20000, Unit: "unité", UnitPriceCents: 1200, VATRateBP: 2000, Personalization: picture(back)},
		{ID: "111", ParentID: "11", Description: "Fil doré", Quantity: 20000, Unit: "unité", UnitPriceCents: 150, VATRateBP: 2000},
		{ID: "12", ParentID: "1", Description: "Broderie cœur", Quantity: 20000, Unit: "unité", UnitPriceCents: 600, VATRateBP: 2000, Personalization: picture(logo)},
		{ID: "2", Description: "Sweat à capuche\nTaille L, noir", Quantity: 10000, Unit: "unité", UnitPriceCents: 2500, VATRateBP: 2000},
		{ID: "21", ParentID: "2", Description: "Broderie cœur", Quantity: 10000, Unit: "unité", UnitPriceCents: 600, VATRateBP: 2000, Personalization: picture(logo)},
		{ID: "22", ParentID: "2", Description: "Citation brodée", Quantity: 10000, Unit: "unité", UnitPriceCents: 450, VATRateBP: 2000, DiscountBP: 1000,
			Personalization: text("quote", "Texte", "Mesurer deux fois,\ncouper une fois")},
		{ID: "3", Description: "Découpe laser contreplaqué 3 mm", Quantity: 2500, Unit: "h", UnitPriceCents: 4500, VATRateBP: 2000, DiscountBP: 1000},
	}
}

// samplePicture draws a disc of colour c on a light background.
func samplePicture(w, h int, c color.RGBA) layout.Picture {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{R: 0xf3, G: 0xf4, B: 0xf6, A: 255}), image.Point{}, draw.Src)
	r := min(w, h) * 2 / 5
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				img.SetRGBA(w/2+x, h/2+y, c)
			}
		}
	}
	var out bytes.Buffer
	_ = jpeg.Encode(&out, img, nil) // a bytes.Buffer cannot fail
	return layout.Picture{JPEG: out.Bytes(), Width: w, Height: h}
}

// pictures returns the picture files of v.
func (v View) pictures() Bundle {
	b := Bundle{}
	for _, p := range v.Pictures {
		if p.File != "" {
			b[p.File] = p.data
		}
	}
	return b
}
