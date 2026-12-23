package label

import (
	"encoding/xml"
	"fmt"
	"slices"
	"strings"
	"testing"
)

type checklistDoc struct {
	Width  string    `xml:"width,attr"`
	Height string    `xml:"height,attr"`
	Texts  []svgText `xml:"text"`
	Groups []struct {
		Part      string `xml:"data-part,attr"`
		State     string `xml:"data-state,attr"`
		Transform string `xml:"transform,attr"`
	} `xml:"g"`
}

func render(t *testing.T, c Content) (checklistDoc, []string, []string) {
	t.Helper()
	data, err := SVG(c)
	if err != nil {
		t.Fatal(err)
	}
	var doc checklistDoc
	if err := xml.Unmarshal(data, &doc); err != nil { // also fails on unescaped text
		t.Fatal(err)
	}
	var texts, states []string
	for _, text := range doc.Texts {
		if text.X < 0 || text.X+text.Length > 620 || text.Y-text.Size < 0 || text.Y+text.Size/4 > 1000 {
			t.Errorf("text exceeds sticker bounds: %+v", text)
		}
		texts = append(texts, text.Value)
	}
	for _, g := range doc.Groups {
		if g.Part == "check" {
			states = append(states, g.State)
		}
	}
	return doc, texts, states
}

func checklistContent(checks ...Check) Content {
	return Content{Template: ChecklistTemplate, Code: "A-7K3QZ0MD", Name: `Plaque <gravée> & "vernie"`, Category: "CMD-2026-0042",
		URL: "https://atelier-maker.fr/q/A-7K3QZ0MD", Checklist: checks}
}

func TestChecklist(t *testing.T) {
	doc, texts, states := render(t, checklistContent(
		Check{Text: "Gravure <b>dos</b>", State: StateDone}, Check{Text: "Citation", State: StateWaiting, Level: 1},
		Check{Text: "Découpe", State: StateFailed, Level: 99}, Check{Text: "Socle", State: `"/><script>`, Level: -1}))
	if doc.Width != "62mm" || doc.Height != "100mm" {
		t.Fatalf("size %s × %s", doc.Width, doc.Height)
	}
	if !slices.Equal(states, []string{StateDone, StateWaiting, StateFailed, StateTodo}) {
		t.Fatalf("states %v", states)
	}
	for _, want := range []string{"A-7K3QZ0MD", "CMD-2026-0042", "Gravure <b>dos</b>", "Citation", "Découpe", "Socle"} {
		if !slices.Contains(texts, want) {
			t.Errorf("%q missing in %q", want, texts)
		}
	}
	if _, _, states := render(t, checklistContent()); len(states) != 0 {
		t.Errorf("empty checklist: %v", states)
	}
}

func TestChecklistOverflow(t *testing.T) {
	for n, more := range map[int]string{checkRows: "", checkRows + 1: "+ 2 autres", 50: "+ 38 autres"} {
		var checks []Check
		for i := range n {
			checks = append(checks, Check{Text: fmt.Sprintf("%d %s", i, strings.Repeat("très long ", 30)), Level: i % 7})
		}
		_, texts, states := render(t, checklistContent(checks...))
		last := texts[len(texts)-1]
		if more == "" && (len(states) != n || !strings.HasSuffix(last, "…")) || more != "" && (len(states) != checkRows-1 || last != more) {
			t.Errorf("%d options: %d boxes, last line %q", n, len(states), last)
		}
	}
}

func TestChecklistIsNotAGeneralFormat(t *testing.T) {
	if slices.ContainsFunc(Templates(), func(t Template) bool { return t.ID == ChecklistTemplate }) {
		t.Error("offered for any item")
	}
	c := checklistContent(Check{Text: "Socle"})
	if _, texts, states := render(t, Content{Template: "medium", URL: c.URL, Checklist: c.Checklist}); len(states) != 0 || slices.Contains(texts, "Socle") {
		t.Error("printed by another template")
	}
}
