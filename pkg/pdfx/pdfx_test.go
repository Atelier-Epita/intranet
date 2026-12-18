package pdfx

import (
	"bytes"
	"testing"
)

func TestFonts(t *testing.T) {
	for name, f := range map[string][]byte{"regular": Regular, "bold": Bold} {
		if len(f) < 1000 || !bytes.HasPrefix(f, []byte{0, 1, 0, 0}) {
			t.Fatalf("%s font not embedded as TrueType", name)
		}
	}
}
