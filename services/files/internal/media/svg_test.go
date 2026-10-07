package media

import (
	"errors"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/files/internal/testimg"
)

func TestSanitizeSVGRemovesActiveContent(t *testing.T) {
	out, err := SanitizeSVG([]byte(testimg.HostileSVG))
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, bad := range []string{"script", "alert", "onload", "onclick", "evil", "foreignObject", "iframe", "javascript",
		"@import", "inkscape", "DOCTYPE", "ENTITY", "comment", "<a", "data:text/html", "style=\"background"} {
		if strings.Contains(s, bad) {
			t.Errorf("sanitised SVG still contains %q:\n%s", bad, s)
		}
	}
	for _, good := range []string{`xmlns="http://www.w3.org/2000/svg"`, `fill="url(#g)"`, `style="fill:red"`,
		`xlink:href="#local"`, `data:image/png;base64,iVBORw0KGgo=`, `<linearGradient id="g">`,
		`Bonjour &amp; &lt;b&gt;`, `width="10"`} {
		if !strings.Contains(s, good) {
			t.Errorf("sanitised SVG lost %q:\n%s", good, s)
		}
	}
	again, err := SanitizeSVG(out)
	if err != nil || string(again) != s {
		t.Fatalf("sanitising must be idempotent: %v", err)
	}
}

func TestSanitizeSVGRejects(t *testing.T) {
	deep := strings.Repeat("<g>", maxSVGDepth+1) + strings.Repeat("</g>", maxSVGDepth+1)
	for name, doc := range map[string]string{
		"not svg root":  `<html/>`,
		"foreign root":  `<x:svg xmlns:x="urn:x"/>`,
		"two roots":     `<svg/><svg/>`,
		"unclosed":      `<svg><g>`,
		"undefined ent": `<svg>&x;</svg>`,
		"empty":         ``,
		"too deep":      `<svg>` + deep + `</svg>`,
		"bad encoding":  `<?xml version="1.0" encoding="ISO-8859-1"?><svg/>`,
		"no element":    `<!-- only -->`,
	} {
		if _, err := SanitizeSVG([]byte(doc)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSafeValue(t *testing.T) {
	for _, c := range []struct {
		el, attr, v string
		ok          bool
	}{
		{"rect", "fill", "url(#a)", true},
		{"rect", "fill", "url( '#a' )", true},
		{"rect", "fill", "url(x.svg#a)", false},
		{"rect", "style", "fill: e\\78 pression(1)", false},
		{"rect", "style", "background-image: image-set('http://x' 1x)", false},
		{"use", "href", "#a", true},
		{"use", "href", "a.svg#a", false},
		{"image", "href", "data:image/jpeg;base64,AAAA", true},
		{"image", "href", "data:image/svg+xml;base64,AAAA", false},
	} {
		if got := safeValue(c.el, c.attr, c.v); got != c.ok {
			t.Errorf("%s %s=%q: got %v", c.el, c.attr, c.v, got)
		}
	}
}
