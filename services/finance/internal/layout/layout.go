package layout

import (
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// Row is a printed line.
type Row struct {
	// Number is the printed number: "1", "1.2".
	Number string
	// Level is 0 for a root line.
	Level int
	// Line holds the printed amounts; those of a summed-up option are the sums of its lines.
	Line money.Line
	// Texts are the paragraphs printed under the description: bundle components, then personalisation.
	Texts []string
}

// Layout is a document ready to print.
type Layout struct {
	// Rows is the main list, in the order of the document.
	Rows []Row
	// Options holds the summed-up options; their numbers follow those of Rows.
	Options []Row
	// Figures are the different pictures, empty when they are not printed.
	Figures []Figure
	// Numbered reports whether the line numbers are needed to read the document.
	Numbered bool
}

type node struct {
	line     money.Line
	children []*node
}

// roots builds the tree. A parent comes before its children, as money.Validate checks; a line whose
// parent is unknown is printed as a root rather than lost.
func roots(lines []money.Line) []*node {
	var out []*node
	byID := make(map[string]*node, len(lines))
	for _, l := range lines {
		n := &node{line: l}
		if parent := byID[l.ParentID]; l.ParentID != "" && parent != nil {
			parent.children = append(parent.children, n)
		} else {
			out = append(out, n)
		}
		if l.ID != "" {
			byID[l.ID] = n
		}
	}
	return out
}

// Of returns the layout of lines printed with p.
func Of(lines []money.Line, p Print) Layout {
	b := &builder{print: p.OrDefault(), figures: map[string]int{}}
	tree := roots(lines)
	if b.print.Options == OptionsSummary {
		b.summary(tree)
	} else {
		for i, n := range tree {
			b.tree(n, strconv.Itoa(i+1), 0)
		}
	}
	b.out.Numbered = len(lines) != len(b.out.Rows) || len(b.out.Options) > 0 || len(b.out.Figures) > 0
	for _, r := range b.out.Rows {
		b.out.Numbered = b.out.Numbered || r.Level > 0
	}
	return b.out
}

type builder struct {
	print   Print
	out     Layout
	figures map[string]int
}

func (b *builder) tree(n *node, number string, level int) {
	h := newHost(n.line)
	h.fill(n.line, "", "")
	b.out.Rows = append(b.out.Rows, b.row(h, number, level))
	for i, c := range n.children {
		b.tree(c, number+"."+strconv.Itoa(i+1), level+1)
	}
}

// summary prints the root lines, then one line per identical option whatever its depth. Lines without
// a price (bundle components) are named under the line they belong to.
func (b *builder) summary(tree []*node) {
	hosts := make([]*host, len(tree))
	groups := &groups{index: map[optionKey]*host{}}
	for i, n := range tree {
		hosts[i] = newHost(n.line)
		hosts[i].fill(n.line, "", "")
		groups.collect(hosts[i], n, strconv.Itoa(i+1))
	}
	for i, h := range hosts {
		b.out.Rows = append(b.out.Rows, b.row(h, strconv.Itoa(i+1), 0))
	}
	for i, h := range groups.list {
		b.out.Options = append(b.out.Options, b.row(h, strconv.Itoa(len(hosts)+i+1), 0))
	}
}

func (b *builder) row(h *host, number string, level int) Row {
	r := Row{Number: number, Level: level, Line: h.line}
	if s := h.included(); s != "" {
		r.Texts = append(r.Texts, s)
	}
	if b.print.Personalization {
		r.Texts = append(r.Texts, h.texts()...)
	}
	if b.print.Images {
		for _, f := range h.files {
			b.figure(f, number)
		}
	}
	return r
}

// optionKey tells the options that can be summed up on one line.
type optionKey struct {
	product, description, unit string
	price                      int64
	vat, discount              int
}

type groups struct {
	list  []*host
	index map[optionKey]*host
}

func (g *groups) collect(h *host, n *node, root string) {
	for _, c := range n.children {
		l := c.line
		if l.UnitPriceCents == 0 {
			h.include(l)
			h.fill(l, Title(l), root)
			g.collect(h, c, root)
			continue
		}
		key := optionKey{product: l.ProductID, description: l.Description, unit: l.Unit, price: l.UnitPriceCents, vat: l.VATRateBP, discount: l.DiscountBP}
		option := g.index[key]
		if option == nil {
			option = newHost(l)
			g.index[key], g.list = option, append(g.list, option)
		} else {
			option.line.Quantity += l.Quantity
			option.line.NetCents += l.NetCents
			option.line.VATCents += l.VATCents
		}
		option.fill(l, "", root)
		g.collect(option, c, root)
	}
}

// Title returns the first line of the description of l.
func Title(l money.Line) string {
	title, _, _ := strings.Cut(l.Description, "\n")
	return title
}

// Quantity formats milli-units in French ("2,5").
func Quantity(milli int64) string { return strings.Replace(money.Quantity(milli), ".", ",", 1) }
