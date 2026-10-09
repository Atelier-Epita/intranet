package contactimage

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestRenderOutlines(t *testing.T) {
	address := "contact+makers@atelier.example"
	image, err := Render(address)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(image, []byte(address)) || bytes.Contains(image, []byte("contact")) {
		t.Fatal("address leaked into image markup")
	}
	decoder := xml.NewDecoder(bytes.NewReader(image))
	paths := 0
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("invalid SVG: %v", err)
		}
		if start, ok := token.(xml.StartElement); ok {
			switch start.Name.Local {
			case "svg":
			case "path":
				paths++
			default:
				t.Fatalf("unexpected SVG element: %s", start.Name.Local)
			}
		}
	}
	if paths == 0 {
		t.Fatal("image contains no glyph outlines")
	}
	other, err := Render("another@atelier.example")
	if err != nil || bytes.Equal(other, image) {
		t.Fatalf("different address must change the image: %v", err)
	}
}

func TestAccessibleLabels(t *testing.T) {
	labels := Labels("hello@atelier.example")
	if labels["fr"] != "hello arobase atelier point example" || labels["en"] != "hello at atelier dot example" {
		t.Fatalf("labels: %v", labels)
	}
	for _, label := range labels {
		if strings.Contains(label, "@") {
			t.Fatal("label exposes an email-shaped string")
		}
	}
}
