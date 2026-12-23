package media

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // decoder
	"sync"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // decoder: the files service stores every photo as WebP

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
)

// Limits of the pictures of a document.
const (
	// MaxPictures bounds the printed pictures, the next ones are only named.
	MaxPictures = 24
	// maxPixels refuses larger pictures before they are decoded.
	maxPixels = 20_000_000
	// side is the longest printed side: about 280 dpi at the printed size.
	side = 480
	// maxTotal bounds the pictures of one PDF, in bytes.
	maxTotal = 4 << 20
	quality  = 80
	timeout  = 15 * time.Second
	maxCache = 256
)

var errPicture = errors.New("media: unsupported picture")

// Load reads the pictures d prints into d.Pictures. A picture that cannot be read or decoded is
// skipped: its name is printed. The error reports an outage of the files service only, d is then
// usable but incomplete.
func (s *Service) Load(ctx context.Context, d *doc.Document) error {
	figures := d.Layout().Figures
	var wanted []layout.Figure
	for _, f := range figures {
		if f.File.ContentType != "image/svg+xml" && len(wanted) < MaxPictures { // nothing here draws SVG
			wanted = append(wanted, f)
		}
	}
	if len(wanted) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	pictures, errs := make([]layout.Picture, len(wanted)), make([]error, len(wanted))
	each(len(wanted), func(i int) { pictures[i], errs[i] = s.picture(ctx, wanted[i]) })

	d.Pictures = map[string]layout.Picture{}
	var outage error
	total := 0
	for i, f := range wanted {
		switch {
		case errs[i] == nil:
			if total += len(pictures[i].JPEG); total <= maxTotal {
				d.Pictures[f.Key] = pictures[i]
			}
		case refused(errs[i]) || errors.Is(errs[i], errPicture):
			s.Log.WarnContext(ctx, "picture not printed", "file", f.File.ID, "err", errs[i])
		default:
			outage = errs[i]
		}
	}
	return outage
}

func (s *Service) picture(ctx context.Context, f layout.Figure) (layout.Picture, error) {
	if p, ok := s.cache.get(f.Key); ok {
		return p, nil
	}
	data, err := s.Files.Content(ctx, f.File.ID)
	if err != nil {
		return layout.Picture{}, err
	}
	s.decoding.Lock()
	defer s.decoding.Unlock()
	if err := ctx.Err(); err != nil {
		return layout.Picture{}, err
	}
	p, err := shrink(data)
	if err == nil {
		s.cache.put(f.Key, p)
	}
	return p, err
}

// shrink decodes a picture and encodes it again small, on a white background: PDF/A viewers do not
// need its transparency, metadata or colour profile.
func shrink(data []byte) (p layout.Picture, err error) {
	defer func() {
		if recover() != nil { // hostile input
			p, err = layout.Picture{}, errPicture
		}
	}()
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxPixels/cfg.Height {
		return p, errPicture
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return p, errPicture
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if longest := max(w, h); longest > side {
		w, h = max(1, w*side/longest), max(1, h*side/longest)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: quality}); err != nil {
		return p, errPicture
	}
	return layout.Picture{JPEG: out.Bytes(), Width: w, Height: h}, nil
}

// cache keeps the last shrunk pictures: a PDF is printed several times while a document is written.
type cache struct {
	mu    sync.Mutex
	items map[string]layout.Picture
	order []string
}

func (c *cache) get(key string) (layout.Picture, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.items[key]
	return p, ok
}

func (c *cache) put(key string, p layout.Picture) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.items == nil {
		c.items = map[string]layout.Picture{}
	}
	if _, ok := c.items[key]; ok {
		return
	}
	if len(c.order) == maxCache {
		delete(c.items, c.order[0])
		c.order = c.order[1:]
	}
	c.items[key], c.order = p, append(c.order, key)
}
