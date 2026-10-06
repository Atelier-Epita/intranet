// Package testimg generates test images at test time (no binary fixtures in the repository).
package testimg

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
)

// Marker is embedded in generated EXIF metadata; it must never survive processing.
const Marker = "PrivateCam-GPS-48.8566"

// exifLen is the APP1 payload length: header, TIFF header, IFD (2 entries), next IFD, Make string.
const exifLen = 6 + 8 + 2 + 2*12 + 4 + len(Marker) + 1

// Red and Blue are the colors of the left and right halves of generated images.
var (
	Red  = color.NRGBA{R: 255, A: 255}
	Blue = color.NRGBA{B: 255, A: 255}
)

// Halves returns a w×h image whose left half is red and right half blue.
func Halves(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := Red
			if x >= w/2 {
				c = Blue
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

// JPEG encodes Halves(w, h) with an EXIF segment holding the orientation and Marker.
func JPEG(w, h int, orientation uint16) []byte {
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, Halves(w, h), &jpeg.Options{Quality: 95})
	raw := buf.Bytes()
	app1 := exifSegment(orientation)
	out := make([]byte, 0, len(raw)+len(app1))
	out = append(out, raw[:2]...)
	out = append(out, app1...)
	return append(out, raw[2:]...)
}

// exifSegment builds an APP1 Exif segment (little-endian TIFF) with Orientation and Make tags.
func exifSegment(orientation uint16) []byte {
	le := binary.LittleEndian
	tiff := []byte{'I', 'I', 42, 0, 8, 0, 0, 0}
	entry := func(tag, typ uint16, count, value uint32) []byte {
		e := make([]byte, 12)
		le.PutUint16(e[0:], tag)
		le.PutUint16(e[2:], typ)
		le.PutUint32(e[4:], count)
		le.PutUint32(e[8:], value)
		return e
	}
	secret := append([]byte(Marker), 0)
	strOffset := uint32(8 + 2 + 2*12 + 4)
	tiff = binary.LittleEndian.AppendUint16(tiff, 2)
	tiff = append(tiff, entry(0x010F, 2, uint32(len(Marker)+1), strOffset)...)
	tiff = append(tiff, entry(0x0112, 3, 1, uint32(orientation))...)
	tiff = append(tiff, 0, 0, 0, 0)
	tiff = append(tiff, secret...)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	seg := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(exifLen+2))
	return append(seg, payload...)
}

// PNG encodes a w×h half-transparent image.
func PNG(w, h int) []byte {
	img := Halves(w, h)
	img.SetNRGBA(0, 0, color.NRGBA{A: 0})
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// GIF encodes a w×h paletted image.
func GIF(w, h int) []byte {
	var buf bytes.Buffer
	_ = gif.Encode(&buf, Halves(w, h), nil)
	return buf.Bytes()
}

// HostileSVG contains scripts, handlers, external references and foreign content.
const HostileSVG = `<?xml version="1.0"?>
<!DOCTYPE svg [<!ENTITY x "boom">]>
<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" xmlns:inkscape="http://www.inkscape.org/namespaces/inkscape" width="10" height="10" onload="alert(1)" inkscape:version="1">
  <!-- comment -->
  <script>alert(2)</script>
  <style>@import url(https://evil.example/x.css);</style>
  <foreignObject><body xmlns="http://www.w3.org/1999/xhtml"><iframe src="https://evil.example"/></body></foreignObject>
  <a href="javascript:alert(3)"><text>link</text></a>
  <rect width="10" height="10" fill="url(#g)" onclick="alert(4)" style="fill:red"/>
  <rect fill="url(https://evil.example/p.svg#x)" stroke="URL( 'http://evil' )"/>
  <circle r="1" style="background:url(http://evil.example)"/>
  <use href="https://evil.example/s.svg#a"/>
  <use xlink:href="#local"/>
  <image href="https://evil.example/i.png"/>
  <image href="data:image/png;base64,iVBORw0KGgo="/>
  <image href="data:text/html;base64,PHNjcmlwdD4="/>
  <linearGradient id="g"><stop offset="0" stop-color="#fff"/></linearGradient>
  <text x="1">Bonjour &amp; &lt;b&gt;</text>
  <inkscape:foo/>
</svg>`
