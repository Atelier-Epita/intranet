package media

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"strings"
)

const (
	svgNS   = "http://www.w3.org/2000/svg"
	xlinkNS = "http://www.w3.org/1999/xlink"
	// maxSVGDepth bounds element nesting.
	maxSVGDepth = 128
)

// svgElements is the allow-list of SVG elements; anything else is dropped with its subtree
// (script, style, foreignObject, a, feImage, animate*, set, iframe...).
var svgElements = set("svg", "g", "defs", "symbol", "use", "title", "desc", "path", "rect", "circle", "ellipse",
	"line", "polyline", "polygon", "text", "tspan", "textPath", "linearGradient", "radialGradient", "stop",
	"clipPath", "mask", "pattern", "marker", "image", "filter", "feGaussianBlur", "feOffset", "feBlend",
	"feColorMatrix", "feComposite", "feFlood", "feMerge", "feMergeNode", "feMorphology", "feDropShadow")

// svgAttributes is the allow-list of attributes (event handlers and foreign namespaces are dropped).
var svgAttributes = set("id", "class", "style", "transform", "d", "x", "y", "x1", "y1", "x2", "y2", "cx", "cy",
	"r", "rx", "ry", "fx", "fy", "fr", "width", "height", "viewBox", "preserveAspectRatio", "points", "version",
	"fill", "fill-opacity", "fill-rule", "stroke", "stroke-width", "stroke-linecap", "stroke-linejoin",
	"stroke-miterlimit", "stroke-dasharray", "stroke-dashoffset", "stroke-opacity", "opacity", "color",
	"display", "visibility", "clip-path", "clip-rule", "mask", "filter", "offset", "stop-color", "stop-opacity",
	"gradientUnits", "gradientTransform", "spreadMethod", "patternUnits", "patternContentUnits",
	"patternTransform", "clipPathUnits", "maskUnits", "maskContentUnits", "markerWidth", "markerHeight",
	"markerUnits", "refX", "refY", "orient", "marker-start", "marker-mid", "marker-end", "font-family",
	"font-size", "font-weight", "font-style", "text-anchor", "dominant-baseline", "letter-spacing",
	"word-spacing", "text-decoration", "dx", "dy", "rotate", "textLength", "lengthAdjust", "startOffset",
	"vector-effect", "paint-order", "shape-rendering", "image-rendering", "color-interpolation-filters",
	"stdDeviation", "in", "in2", "result", "mode", "values", "type", "operator", "k1", "k2", "k3", "k4",
	"radius", "flood-color", "flood-opacity", "filterUnits", "primitiveUnits", "href")

var (
	urlRe       = regexp.MustCompile(`(?i)url\(\s*['"]?([^)'"]*)`)
	dataImageRe = regexp.MustCompile(`^data:image/(png|jpeg|gif|webp);base64,[A-Za-z0-9+/=\s]*$`)
)

func set(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

// isSVG reports whether data is an XML document whose root element is svg.
func isSVG(data []byte) bool {
	d := xml.NewDecoder(bytes.NewReader(data))
	for range 64 {
		tok, err := d.Token()
		if err != nil {
			return false
		}
		if se, ok := tok.(xml.StartElement); ok {
			return se.Name.Local == "svg"
		}
	}
	return false
}

// SanitizeSVG re-serialises an SVG keeping only allow-listed elements and attributes;
// scripts, event handlers, external references, foreignObject and styles are removed.
func SanitizeSVG(data []byte) ([]byte, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	var out bytes.Buffer
	out.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	depth, skip, root := 0, 0, false
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, ErrInvalid
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth > maxSVGDepth {
				return nil, ErrInvalid
			}
			if depth == 1 && (root || t.Name.Local != "svg") {
				return nil, ErrInvalid
			}
			if depth == 1 && !allowedElement(t) {
				return nil, ErrInvalid
			}
			root = true
			if skip > 0 || !allowedElement(t) {
				skip++
				continue
			}
			writeStart(&out, t, depth == 1)
		case xml.EndElement:
			depth--
			if skip > 0 {
				skip--
				continue
			}
			out.WriteString("</" + t.Name.Local + ">")
		case xml.CharData:
			if skip == 0 && depth > 0 {
				_ = xml.EscapeText(&out, t)
			}
		}
		// Comments, processing instructions and directives (DOCTYPE, entities) are dropped.
	}
	if !root || depth != 0 {
		return nil, ErrInvalid
	}
	return out.Bytes(), nil
}

func allowedElement(t xml.StartElement) bool {
	if t.Name.Space != "" && t.Name.Space != svgNS {
		return false
	}
	if t.Name.Local == "image" {
		return safeHref(t, true)
	}
	return svgElements[t.Name.Local]
}

// safeHref reports whether the element has an acceptable href: an image needs an inline raster data URI.
func safeHref(t xml.StartElement, required bool) bool {
	for _, a := range t.Attr {
		if a.Name.Local == "href" && (a.Name.Space == "" || a.Name.Space == xlinkNS) {
			return dataImageRe.MatchString(strings.TrimSpace(a.Value))
		}
	}
	return !required
}

func writeStart(out *bytes.Buffer, t xml.StartElement, root bool) {
	out.WriteString("<" + t.Name.Local)
	if root {
		out.WriteString(` xmlns="` + svgNS + `" xmlns:xlink="` + xlinkNS + `"`)
	}
	for _, a := range t.Attr {
		name, ok := attrName(a.Name)
		if !ok || !safeValue(t.Name.Local, a.Name.Local, a.Value) {
			continue
		}
		out.WriteString(" " + name + `="`)
		_ = xml.EscapeText(out, []byte(a.Value))
		out.WriteString(`"`)
	}
	out.WriteString(">")
}

// attrName maps a decoded attribute name to its output form.
func attrName(n xml.Name) (string, bool) {
	switch {
	case n.Space == "" && svgAttributes[n.Local]:
		return n.Local, true
	case n.Space == xlinkNS && n.Local == "href":
		return "xlink:href", true
	}
	return "", false
}

// safeValue rejects values that could run code or load external resources.
func safeValue(element, attr, v string) bool {
	low := strings.ToLower(strings.Join(strings.Fields(v), ""))
	for _, bad := range []string{"javascript:", "vbscript:", "expression(", "@import", "\\", "behavior:", "-moz-binding", "image-set("} {
		if strings.Contains(low, bad) {
			return false
		}
	}
	for _, m := range urlRe.FindAllStringSubmatch(v, -1) {
		if !strings.HasPrefix(strings.TrimSpace(m[1]), "#") {
			return false
		}
	}
	if attr == "href" {
		if element == "image" {
			return dataImageRe.MatchString(strings.TrimSpace(v))
		}
		return strings.HasPrefix(strings.TrimSpace(v), "#")
	}
	return true
}
