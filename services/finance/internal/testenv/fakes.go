package testenv

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/finance/internal/clients"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// Org fakes the authz organisation settings.
type Org struct {
	Org clients.Organization
	Err error
}

// Organization implements invoice.Organization.
func (o *Org) Organization(context.Context) (clients.Organization, error) { return o.Org, o.Err }

// Upload is a stored file.
type Upload struct {
	ID, Owner, Name, Purpose string
	Parents                  []string
	Data                     []byte
}

// Files fakes the files service.
type Files struct {
	mu      sync.Mutex
	Uploads []Upload
	Fail    bool
	// FailContent only breaks the downloads.
	FailContent bool
	// Stored are the files that can be read, by ID; Private hides some from the callers.
	Stored  map[string]Stored
	Private map[string]bool
	// Reads counts the Content calls.
	Reads int
}

// Stored is a file of a customer.
type Stored struct {
	File money.File
	Data []byte
}

// Add stores a file and returns its metadata.
func (f *Files) Add(name, contentType string, data []byte) money.File {
	f.mu.Lock()
	defer f.mu.Unlock()
	sum := sha256.Sum256(data)
	file := money.File{ID: ids.New(), Name: name, ContentType: contentType, SHA256: hex.EncodeToString(sum[:])}
	if f.Stored == nil {
		f.Stored = map[string]Stored{}
	}
	f.Stored[file.ID] = Stored{File: file, Data: data}
	return file
}

// AddPicture stores a PNG picture.
func (f *Files) AddPicture(name string, w, h int, c color.Color) money.File {
	return f.Add(name, "image/png", PNG(w, h, c))
}

// PNG returns a plain picture with a transparent border.
func PNG(w, h int, c color.Color) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds().Inset(min(w, h)/8), image.NewUniform(c), image.Point{}, draw.Src)
	var out bytes.Buffer
	_ = png.Encode(&out, img) // a bytes.Buffer cannot fail
	return out.Bytes()
}

// Stat implements media.Files.
func (f *Files) Stat(_ context.Context, id string) (money.File, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.Stored[id]
	switch {
	case f.Fail:
		return money.File{}, problem.Unavailable("files unavailable")
	case !ok:
		return money.File{}, svcclient.ErrNotFound
	case f.Private[id]:
		return money.File{}, svcclient.ErrForbidden
	}
	return s.File, nil
}

// Content implements media.Files and invoice.Files.
func (f *Files) Content(_ context.Context, id string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Reads++
	if f.Fail || f.FailContent {
		return nil, problem.Unavailable("files unavailable")
	}
	for _, u := range f.Uploads {
		if u.ID == id {
			return u.Data, nil
		}
	}
	if s, ok := f.Stored[id]; ok {
		return s.Data, nil
	}
	return nil, svcclient.ErrNotFound
}

// Upload implements invoice.Files.
func (f *Files) Upload(_ context.Context, owner string, parents []string, name, purpose string, data []byte) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Fail {
		return "", problem.Unavailable("files unavailable")
	}
	u := Upload{ID: ids.New(), Owner: owner, Parents: parents, Name: name, Purpose: purpose, Data: data}
	f.Uploads = append(f.Uploads, u)
	return u.ID, nil
}

// Authz adds the batch checks to the shared fake.
type Authz struct {
	*testkit.Authz
	// Batches counts CheckMany calls.
	Batches int
}

// NewAuthz returns a fake with no grants.
func NewAuthz() *Authz {
	a := testkit.NewAuthz()
	a.Typed = true
	return &Authz{Authz: a}
}

// CheckMany implements api.Authorizer.
func (a *Authz) CheckMany(ctx context.Context, items []authzclient.Item) ([]error, error) {
	if a.Fail {
		return nil, problem.Unavailable("authorization service unavailable")
	}
	a.Batches++
	out := make([]error, len(items))
	for i, it := range items {
		out[i] = a.Check(ctx, it.Permission, it.Target, it.Parents...)
	}
	return out, nil
}
