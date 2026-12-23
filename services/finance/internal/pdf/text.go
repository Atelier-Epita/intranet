package pdf

import (
	"strings"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
)

// plain replaces the characters fpdf cannot measure (it panics above U+FFFF, on emojis for instance).
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if r > 0xFFFF {
			return '□'
		}
		return r
	}, s)
}

// printable returns d with texts fpdf can print.
func printable(d doc.Document) doc.Document {
	for _, p := range []*doc.Party{&d.Seller, &d.Buyer} {
		for _, s := range []*string{&p.Name, &p.Line1, &p.Line2, &p.PostalCode, &p.City, &p.Email} {
			*s = plain(*s)
		}
	}
	d.Subject, d.Notes, d.VATExemptionReason = plain(d.Subject), plain(d.Notes), plain(d.VATExemptionReason)
	d.Mentions = append([]doc.Note{}, d.Mentions...)
	for i := range d.Mentions {
		d.Mentions[i].Text = plain(d.Mentions[i].Text)
	}
	return d
}

func printableLayout(l layout.Layout) layout.Layout {
	for _, rows := range [][]layout.Row{l.Rows, l.Options} {
		for i := range rows {
			rows[i].Line.Description, rows[i].Line.Unit = plain(rows[i].Line.Description), plain(rows[i].Line.Unit)
			for j, t := range rows[i].Texts {
				rows[i].Texts[j] = plain(t)
			}
		}
	}
	for i := range l.Figures {
		l.Figures[i].File.Name = plain(l.Figures[i].File.Name)
	}
	return l
}
