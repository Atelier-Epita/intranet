package label

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

type svgText struct {
	Part   string  `xml:"data-part,attr"`
	X      float64 `xml:"x,attr"`
	Y      float64 `xml:"y,attr"`
	Size   float64 `xml:"font-size,attr"`
	Length float64 `xml:"textLength,attr"`
	Value  string  `xml:",chardata"`
}

func TestSVG(t *testing.T) {
	content := Content{Code: "A-7K3QZ0MD", Name: "Perceuse <sans fil> Bosch professionnelle très longue désignation", Site: "paris",
		URL: "https://atelier-maker.fr/q/A-7K3QZ0MD", Brand: "Bosch", Model: "GSR 18V", Serial: "SN-2026-012345", Category: "Outillage", Location: "Armoire 1"}
	for _, template := range Templates() {
		t.Run(template.ID, func(t *testing.T) {
			content.Template = template.ID
			data, err := SVG(content)
			if err != nil {
				t.Fatal(err)
			}
			var doc struct {
				Width  string    `xml:"width,attr"`
				Height string    `xml:"height,attr"`
				Texts  []svgText `xml:"text"`
				Groups []struct {
					Part    string `xml:"data-part,attr"`
					Modules int    `xml:"data-modules,attr"`
					Path    struct {
						Data string `xml:"d,attr"`
					} `xml:"path"`
				} `xml:"g"`
			}
			if err := xml.Unmarshal(data, &doc); err != nil {
				t.Fatal(err)
			}
			if doc.Width != fmt.Sprintf("%dmm", template.WidthMM) || doc.Height != fmt.Sprintf("%dmm", template.HeightMM) {
				t.Fatal("incorrect physical print size")
			}
			foundCode, foundQR, foundLogo := false, false, false
			for _, text := range doc.Texts {
				if text.Part == "code" {
					foundCode = text.Value == content.Code
				}
				if text.X < 0 || text.X+text.Length > float64(template.WidthMM*10) || text.Y-text.Size < 0 || text.Y+text.Size/4 > float64(template.HeightMM*10) {
					t.Errorf("text exceeds sticker bounds: %+v", text)
				}
			}
			for _, group := range doc.Groups {
				foundLogo = foundLogo || group.Part == "logo"
				if group.Part != "qr" {
					continue
				}
				foundQR = true
				for _, cell := range regexp.MustCompile(`M(\d+) (\d+)h1v1h-1z`).FindAllStringSubmatch(group.Path.Data, -1) {
					x, _ := strconv.Atoi(cell[1])
					y, _ := strconv.Atoi(cell[2])
					if x < 4 || y < 4 || x >= group.Modules-4 || y >= group.Modules-4 {
						t.Fatal("QR quiet zone was lost")
					}
				}
			}
			if !foundCode || !foundQR || foundLogo != template.Logo {
				t.Fatalf("missing label content: code %v, QR %v, logo %v", foundCode, foundQR, foundLogo)
			}
			if strings.Contains(string(data), "<sans") {
				t.Fatal("unescaped item name")
			}
			if template.ID == "large" && !strings.Contains(string(data), content.Serial) {
				t.Fatal("large label lost its serial number")
			}
			// Optional artifacts for physical-size browser/QR-decoder checks.
			if dir := os.Getenv("LABEL_TEST_OUTPUT"); dir != "" {
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, template.ID+".svg"), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	if _, err := SVG(Content{Template: "unknown"}); !errors.Is(err, ErrTemplate) {
		t.Fatalf("unknown template: %v", err)
	}
	if _, err := SVG(Content{URL: strings.Repeat("x", 5000)}); err == nil {
		t.Fatal("oversized QR payload accepted")
	}
	if _, err := SVG(Content{Template: "mini", URL: "https://example.org/" + strings.Repeat("a", 250)}); !errors.Is(err, ErrQRTooDense) {
		t.Fatalf("dense miniature accepted: %v", err)
	}
	if template, err := Resolve(""); err != nil || template.ID != "medium" {
		t.Fatal("legacy default changed")
	}
}

func TestWrap(t *testing.T) {
	for _, text := range []string{"WWW perceuse très longue avec embouts", "anticonstitutionnellement", "Étiquettes & <outils> à Paris"} {
		lines := wrap(text, 100, 20, 2)
		if len(lines) > 2 {
			t.Fatal("too many lines")
		}
		for _, line := range lines {
			if textWidth(line, 20) > 100 {
				t.Fatalf("line exceeds available width: %q", line)
			}
		}
	}
	if len(wrap("", 100, 20, 3)) != 0 {
		t.Fatal("empty")
	}
}
