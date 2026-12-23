package money

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
)

func item(id, parent string) Line {
	return Line{ID: id, ParentID: parent, Description: "Article", Quantity: 1000, UnitPriceCents: 100, VATRateBP: 2000}
}

func TestValidateTree(t *testing.T) {
	id := make([]string, 7)
	for i := range id {
		id[i] = ids.New()
	}
	chain := []Line{item(id[0], "")}
	for i := 1; i <= MaxDepth; i++ {
		chain = append(chain, item(id[i], id[i-1]))
	}
	if f := Validate(chain, true); len(f) != 0 {
		t.Fatalf("valid tree: %v", f)
	}
	adj := Line{ID: id[5], Kind: KindAdjustment, Description: "Remise", Quantity: -1000, VATRateBP: 2000}
	child := adj
	child.ParentID = id[0]
	long := item(id[1], "")
	long.ProductID, long.OrderLineID = strings.Repeat("a", 65), strings.Repeat("a", 65)
	for name, tc := range map[string]struct {
		lines     []Line
		key, want string
	}{
		"too deep":            {append(chain, item(id[5], id[MaxDepth])), "lines[5].parent_id", "depth"},
		"parent after":        {[]Line{item(id[1], id[0]), item(id[0], "")}, "lines[0].parent_id", "invalid"},
		"own parent":          {[]Line{item(id[0], id[0])}, "lines[0].parent_id", "invalid"},
		"adjustment child":    {[]Line{item(id[0], ""), child}, "lines[1].parent_id", "invalid"},
		"child of adjustment": {[]Line{item(id[0], ""), adj, item(id[1], adj.ID)}, "lines[2].parent_id", "invalid"},
		"duplicate":           {[]Line{item(id[0], ""), item(id[0], "")}, "lines[1].id", "invalid"},
		"not a ULID":          {[]Line{item("x", "")}, "lines[0].id", "invalid"},
		"product":             {[]Line{long}, "lines[0].product_id", "max"},
		"order line":          {[]Line{long}, "lines[0].order_line_id", "max"},
	} {
		if f := Validate(tc.lines, true); f[tc.key] != tc.want {
			t.Errorf("%s: %v", name, f)
		}
	}
}

func TestValidatePersonalization(t *testing.T) {
	text := Personalization{Key: "quote", Label: " Texte ", Type: TypeText, Text: " Bonjour "}
	files := func(n int) (out []File) {
		for range n {
			out = append(out, File{ID: ids.New()})
		}
		return out
	}
	with := func(ps ...Personalization) []Line {
		l := item("", "")
		l.Personalization = ps
		return []Line{l}
	}
	good := with(text, Personalization{Key: "design", Label: "Visuel", Type: TypeImage, Files: files(2)})
	if f := Validate(good, true); len(f) != 0 || good[0].Personalization[0].Text != "Bonjour" || good[0].Personalization[0].Label != "Texte" {
		t.Fatalf("valid: %v %+v", f, good)
	}
	var many []Line
	for range MaxFiles/10 + 1 {
		many = append(many, with(Personalization{Key: "f", Label: "F", Type: TypeFile, Files: files(10)})...)
	}
	var texts []Line
	for range MaxLines {
		texts = append(texts, with(Personalization{Key: "a", Label: "A", Type: TypeText, Text: strings.Repeat("é", maxText)})...)
	}
	const field = "lines[0].personalization.quote"
	for name, tc := range map[string]struct {
		lines     []Line
		key, want string
	}{
		"key":            {with(Personalization{Key: "No", Label: "x", Type: TypeText}), "lines[0].personalization", "invalid"},
		"twice":          {with(text, text), "lines[0].personalization", "invalid"},
		"type":           {with(Personalization{Key: "quote", Label: "x", Type: "video"}), field, "oneof"},
		"label":          {with(Personalization{Key: "quote", Type: TypeText}), field, "required"},
		"long":           {with(Personalization{Key: "quote", Label: "x", Type: TypeText, Text: strings.Repeat("a", maxText+1)}), field, "max"},
		"files of text":  {with(Personalization{Key: "quote", Label: "x", Type: TypeText, Files: files(1)}), field, "invalid"},
		"file ID":        {with(Personalization{Key: "quote", Label: "x", Type: TypeFile, Files: []File{{ID: "../x"}}}), field, "invalid"},
		"fields":         {with(make([]Personalization, maxFields+1)...), "lines[0].personalization", "invalid"},
		"document files": {many, "lines", "files_max"},
		"document texts": {texts, "lines", "texts_max"},
	} {
		if f := Validate(tc.lines, true); f[tc.key] != tc.want {
			t.Errorf("%s: %v", name, f)
		}
	}
}

func TestAssignIDs(t *testing.T) {
	kept := ids.New()
	lines := []Line{item(kept, ""), item("", kept)}
	AssignIDs(lines)
	if lines[0].ID != kept || !ids.Valid(lines[1].ID) || lines[1].ParentID != kept {
		t.Errorf("%+v", lines)
	}
}
