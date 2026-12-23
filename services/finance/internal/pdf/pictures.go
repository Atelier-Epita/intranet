package pdf

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/go-pdf/fpdf"

	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
)

const (
	perRow    = 4
	gutter    = 4.0
	boxWidth  = (width - (perRow-1)*gutter) / perRow
	boxHeight = 30.0
	// maxCaption bounds the lines of a caption.
	maxCaption    = 6
	captionHeight = 3.0
)

// pictures prints each picture of the lines once, several per row, then names the unread ones.
func (r *renderer) pictures() {
	if len(r.layout.Figures) == 0 {
		return
	}
	var drawn, named []layout.Figure
	for _, f := range r.layout.Figures {
		if _, ok := r.d.Pictures[f.Key]; ok {
			drawn = append(drawn, f)
		} else {
			named = append(named, f)
		}
	}
	first := 10.0
	if len(drawn) > 0 {
		first += boxHeight + maxCaption*captionHeight
	}
	r.ensure(first)
	r.f.Ln(3)
	r.font("B", 10)
	r.f.CellFormat(width, 6, "Visuels", "", 1, "L", false, 0, "")
	r.font("", 7)
	for i := 0; i < len(drawn); i += perRow {
		r.pictureRow(drawn[i:min(i+perRow, len(drawn))], i)
	}
	for _, f := range named {
		lines := r.f.SplitText(f.File.Name+" ("+f.Lines()+"), non imprimé", width)
		r.ensure(float64(len(lines)) * captionHeight)
		r.f.MultiCell(width, captionHeight+0.4, strings.Join(lines, "\n"), "", "L", false)
	}
}

func (r *renderer) pictureRow(figures []layout.Figure, start int) {
	f := r.f
	captions := make([][]string, len(figures))
	rows := 0
	for i, fig := range figures {
		c := append(f.SplitText(fig.File.Name, boxWidth), f.SplitText(fig.Lines(), boxWidth)...)
		if len(c) > maxCaption {
			c = append(c[:maxCaption-1:maxCaption-1], "…")
		}
		captions[i], rows = c, max(rows, len(c))
	}
	h := boxHeight + float64(rows)*captionHeight + 3
	r.ensure(h)
	y := f.GetY()
	f.SetDrawColor(225, 225, 225)
	opt := fpdf.ImageOptions{ImageType: "JPG"}
	for i, fig := range figures {
		x := margin + float64(i)*(boxWidth+gutter)
		f.Rect(x, y, boxWidth, boxHeight, "D")
		p := r.d.Pictures[fig.Key]
		scale := min((boxWidth-2)/float64(p.Width), (boxHeight-2)/float64(p.Height))
		w, h := float64(p.Width)*scale, float64(p.Height)*scale
		name := "picture-" + strconv.Itoa(start+i)
		f.RegisterImageOptionsReader(name, opt, bytes.NewReader(p.JPEG))
		f.ImageOptions(name, x+(boxWidth-w)/2, y+(boxHeight-h)/2, w, h, false, opt, 0, "")
		f.SetXY(x, y+boxHeight+0.5)
		f.MultiCell(boxWidth, captionHeight, strings.Join(captions[i], "\n"), "", "L", false)
	}
	f.SetY(y + h)
}
