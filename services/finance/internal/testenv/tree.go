package testenv

import (
	"image/color"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// TreeLines returns n personalised articles that share two pictures (stored in e.Files) and have
// the same options, one of them on an option, with a bundle component and a discount at the end.
func (e *Env) TreeLines(n int) []money.Line {
	back := e.Files.AddPicture("dessin-dos.png", 900, 600, color.NRGBA{R: 200, G: 30, B: 60, A: 255})
	logo := e.Files.AddPicture("logo.png", 300, 500, color.NRGBA{R: 20, G: 90, B: 200, A: 255})
	field := func(key, label, typ, text string, files ...money.File) money.Personalization {
		for i := range files {
			files[i] = money.File{ID: files[i].ID, Name: "from-client.exe", ContentType: "text/plain"}
		}
		return money.Personalization{Key: key, Label: label, Type: typ, Text: text, Files: files}
	}
	names := []string{"Marie", "Paul", "Zoé"}
	var out []money.Line
	for i := range n {
		add := func(parent, desc string, quantity, cents int64, ps ...money.Personalization) string {
			l := Line(desc, quantity, cents, 2000)
			l.ID, l.ParentID, l.Personalization = ids.New(), parent, ps
			out = append(out, l)
			return l.ID
		}
		root := add("", "Sweat à capuche\nTaille "+string(rune('L'+i%3)), 1, 2500)
		dos := add(root, "Broderie dos grand format", 1, 1200, field("design", "Visuel", money.TypeImage, "", back))
		add(dos, "Fil doré", 1, 150)
		add(root, "Citation brodée", 1, 450, field("text", "Texte", money.TypeText, names[i%3]), field("design", "Visuel", money.TypeImage, "", logo))
		add(root, "Housse de transport", 2, 0)
	}
	return append(out, money.Line{Kind: money.KindAdjustment, Description: "Remise de groupe", Quantity: -1000, UnitPriceCents: 500, VATRateBP: 2000})
}
