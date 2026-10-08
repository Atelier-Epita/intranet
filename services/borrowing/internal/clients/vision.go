package clients

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Identity is the vision extraction result; every field stays editable by the user.
type Identity struct {
	DocumentType     string             `json:"document_type"`
	FirstName        string             `json:"first_name"`
	LastName         string             `json:"last_name"`
	BirthDate        *string            `json:"birth_date"`
	Confidence       float64            `json:"confidence"`
	FieldsConfidence map[string]float64 `json:"fields_confidence,omitempty"`
	Warnings         []string           `json:"warnings"`
}

// Code is a QR code (or Data Matrix) found in an image.
type Code struct {
	ImageIndex int    `json:"image_index"`
	Text       string `json:"text"`
	Format     string `json:"format"`
}

// Vision calls the vision service with a borrowing service principal.
type Vision struct {
	BaseURL string
	HTTP    *http.Client
	// Signer signs the service principal; nil disables vision features.
	Signer *principal.Signer
}

// Image is an uploaded picture.
type Image struct {
	Name string
	Data []byte
}

func (v *Vision) post(ctx context.Context, path string, fields map[string]string, field string, imgs []Image, out any) error {
	if v.Signer == nil {
		return problem.Unavailable("vision is not configured")
	}
	tok, err := v.Signer.Sign(principal.Principal{
		ID: "borrowing", Kind: principal.KindService, RequestID: principal.FromContext(ctx).RequestID,
	})
	if err != nil {
		return problem.Internal(err)
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, val := range fields {
		_ = mw.WriteField(k, val)
	}
	for i, img := range imgs {
		name := img.Name
		if name == "" {
			name = fmt.Sprintf("image-%d", i)
		}
		w, err := mw.CreateFormFile(field, name)
		if err != nil {
			return problem.Internal(err)
		}
		_, _ = w.Write(img.Data)
	}
	_ = mw.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(v.BaseURL, "/")+path, &body)
	if err != nil {
		return problem.Internal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set(principal.Header, tok)
	return v.fail(doJSON(v.HTTP, req, "vision", out))
}

// fail turns access errors into an internal failure: vision must accept the service principal.
func (v *Vision) fail(err error) error {
	if errors.Is(err, ErrForbidden) || errors.Is(err, ErrNotFound) {
		return problem.BadGateway("vision rejected the request").Wrap(err)
	}
	return err
}

// ExtractIdentity reads first name, last name and birth date from an ID document photo.
// kind is auto, fr_id_card or epita_card.
func (v *Vision) ExtractIdentity(ctx context.Context, img Image, kind string) (Identity, error) {
	var out Identity
	err := v.post(ctx, "/v1/extract/identity", map[string]string{"kind": kind}, "image", []Image{img}, &out)
	if out.Warnings == nil {
		out.Warnings = []string{}
	}
	return out, err
}

// DetectQR returns the codes found in the images.
func (v *Vision) DetectQR(ctx context.Context, imgs []Image) ([]Code, error) {
	var out struct {
		Codes []Code `json:"codes"`
	}
	err := v.post(ctx, "/v1/detect/qr", nil, "images", imgs, &out)
	return out.Codes, err
}
