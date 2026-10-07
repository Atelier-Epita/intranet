package media

import (
	"bytes"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"

	"github.com/gen2brain/heic"
	"github.com/gen2brain/webp"
	"golang.org/x/image/draw"
)

// Variant names.
const (
	Original = "original"
	Thumb    = "thumb"
)

// webpQuality is the lossy webp quality of stored images.
const webpQuality = 82

// Limits bound image processing.
type Limits struct {
	// MaxDimension is the longest side of the stored image.
	MaxDimension int
	// ThumbDimension is the longest side of the thumbnail.
	ThumbDimension int
	// MaxPixels rejects larger images before decoding them.
	MaxPixels int
}

// Variant is one stored rendition of a file.
type Variant struct {
	Name        string
	ContentType string
	Data        []byte
	Width       int
	Height      int
}

type decoder struct {
	config func(io.Reader) (image.Config, error)
	decode func(io.Reader) (image.Image, error)
}

var decoders = map[string]decoder{
	JPEG.Name: {jpeg.DecodeConfig, jpeg.Decode},
	PNG.Name:  {png.DecodeConfig, png.Decode},
	GIF.Name:  {gif.DecodeConfig, gif.Decode},
	WebP.Name: {webp.DecodeConfig, func(r io.Reader) (image.Image, error) {
		return webp.Decode(r, webp.Options{AutoRotate: true})
	}},
	HEIC.Name: {heic.DecodeConfig, heic.Decode},
}

// Process returns the stored variants of data: webp original and thumbnail for raster
// images (metadata dropped by re-encoding), the sanitised document for SVG, data as is otherwise.
func Process(data []byte, f Format, lim Limits) ([]Variant, error) {
	switch {
	case f.Raster:
		return processRaster(data, f, lim)
	case f == SVG:
		clean, err := SanitizeSVG(data)
		if err != nil {
			return nil, err
		}
		return []Variant{{Name: Original, ContentType: SVG.ContentType, Data: clean}}, nil
	}
	return []Variant{{Name: Original, ContentType: f.ContentType, Data: data}}, nil
}

func processRaster(data []byte, f Format, lim Limits) ([]Variant, error) {
	dec, ok := decoders[f.Name]
	if !ok {
		return nil, ErrUnsupported
	}
	cfg, err := dec.config(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, ErrInvalid
	}
	if cfg.Width*cfg.Height > lim.MaxPixels {
		return nil, ErrTooLarge
	}
	img, err := decodeSafely(dec, data)
	if err != nil {
		return nil, ErrInvalid
	}
	full := fit(img, lim.MaxDimension)
	if f == JPEG {
		full = orient(full, jpegOrientation(data))
	}
	thumb := fit(full, lim.ThumbDimension)
	out := make([]Variant, 0, 2)
	for _, v := range []struct {
		name string
		img  *image.NRGBA
	}{{Original, full}, {Thumb, thumb}} {
		var buf bytes.Buffer
		if err := webp.Encode(&buf, v.img, webp.Options{Quality: webpQuality, Method: 4}); err != nil {
			return nil, ErrInvalid
		}
		b := v.img.Bounds()
		out = append(out, Variant{Name: v.name, ContentType: WebP.ContentType, Data: buf.Bytes(), Width: b.Dx(), Height: b.Dy()})
	}
	return out, nil
}

// decodeSafely turns decoder panics on hostile input into errors.
func decodeSafely(dec decoder, data []byte) (img image.Image, err error) {
	defer func() {
		if recover() != nil {
			img, err = nil, ErrInvalid
		}
	}()
	return dec.decode(bytes.NewReader(data))
}

// fit scales img down so that its longest side is at most limit, always returning a new NRGBA image.
func fit(img image.Image, limit int) *image.NRGBA {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if longest := max(w, h); longest > limit {
		w, h = max(1, w*limit/longest), max(1, h*limit/longest)
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	if w == b.Dx() && h == b.Dy() {
		draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
		return dst
	}
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}
