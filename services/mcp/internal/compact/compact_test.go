package compact

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestJSONDropsEmptyValues(t *testing.T) {
	in := `{"a":null,"b":"","c":[],"d":{},"e":{"f":null},"g":[null,"",1],"h":false,"i":0,"n":12345678901234567890}`
	if got := JSON([]byte(in), 1000); got != `{"g":[1],"h":false,"i":0,"n":12345678901234567890}` {
		t.Errorf("JSON = %s", got)
	}
}

func TestJSONTrimsLongStrings(t *testing.T) {
	long := strings.Repeat("é", MaxString)
	got := JSON([]byte(`{"d":"`+long+`","u":"<a>&"}`), 10000)
	var v map[string]string
	if err := json.Unmarshal([]byte(got), &v); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(v["d"], fmt.Sprintf("…(+%d bytes)", len(long)-MaxString)) || len(v["d"]) > MaxString+20 {
		t.Errorf("trimmed = %q", v["d"][len(v["d"])-20:])
	}
	if v["u"] != "<a>&" || strings.Contains(got, `\u003c`) {
		t.Error("HTML must not be escaped")
	}
}

func TestJSONCutsPages(t *testing.T) {
	var items []string
	for i := range 50 {
		items = append(items, fmt.Sprintf(`{"id":"%02d","name":"%s"}`, i, strings.Repeat("x", 40)))
	}
	raw := `{"items":[` + strings.Join(items, ",") + `],"next_cursor":"abc"}`
	got := JSON([]byte(raw), 1000)
	if len(got) > 1000 {
		t.Fatalf("len = %d", len(got))
	}
	var page struct {
		Items     []map[string]string `json:"items"`
		Next      string              `json:"next_cursor"`
		Truncated string              `json:"truncated"`
	}
	if err := json.Unmarshal([]byte(got), &page); err != nil {
		t.Fatal(err)
	}
	n := len(page.Items)
	if n == 0 || page.Next != "" || page.Items[n-1]["id"] != fmt.Sprintf("%02d", n-1) ||
		page.Truncated != fmt.Sprintf("%d of 50 items shown; retry with limit=%d to page through the rest", n, n) {
		t.Errorf("page = %d items, next=%q, hint=%q", n, page.Next, page.Truncated)
	}
}

func TestJSONFallsBackToText(t *testing.T) {
	y := strings.Repeat("y", 700)
	big := `{"items":[{"v":"` + y + `"},{"v":"` + y + `"}],"next_cursor":"c"}`
	if got := JSON([]byte(big), 700); len(got) > 700 || !strings.HasSuffix(got, "lower limit]") {
		t.Errorf("oversized first item = %q", got)
	}
	if got := JSON([]byte(`{"v":"`+strings.Repeat("y", 700)+`","w":"`+strings.Repeat("y", 700)+`"}`), 1100); !strings.HasSuffix(got, "lower limit]") {
		t.Errorf("object cut = %q", got[len(got)-30:])
	}
	if got := JSON([]byte("not json"), 100); got != "not json" {
		t.Errorf("invalid JSON = %q", got)
	}
}

func TestText(t *testing.T) {
	if got := Text("short", 10); got != "short" {
		t.Errorf("Text = %q", got)
	}
	got := Text(strings.Repeat("é", 100), 80)
	if len(got) > 80 || !strings.HasSuffix(got, "lower limit]") {
		t.Errorf("Text = %q (%d)", got, len(got))
	}
}
