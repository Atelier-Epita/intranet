package testimg

import (
	"bytes"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestGenerators(t *testing.T) {
	j := JPEG(10, 6, 6)
	if !bytes.Contains(j, []byte(Marker)) {
		t.Fatal("exif missing")
	}
	if img, err := jpeg.Decode(bytes.NewReader(j)); err != nil || img.Bounds().Dx() != 10 {
		t.Fatalf("jpeg: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(PNG(3, 3))); err != nil {
		t.Fatal(err)
	}
	if _, err := gif.Decode(bytes.NewReader(GIF(3, 3))); err != nil {
		t.Fatal(err)
	}
}
