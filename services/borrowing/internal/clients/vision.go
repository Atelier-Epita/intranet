package clients

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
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

// Image is an uploaded picture.
type Image struct {
	Name string
	Data []byte
}

// Vision calls the vision service as the borrowing service principal.
type Vision struct {
	base string
	// client is nil without signer: vision features are then disabled.
	client *svcclient.Client
}

// NewVision returns a client of the vision service at baseURL; a nil signer disables it.
func NewVision(baseURL string, signer *principal.Signer) *Vision {
	v := &Vision{base: strings.TrimRight(baseURL, "/")}
	if signer != nil {
		v.client = newClient("vision", "", time.Minute, svcclient.Service(signer, "borrowing"))
	}
	return v
}

// post sends images in the multipart field, with the document kind when set.
func (v *Vision) post(ctx context.Context, path, kind, field string, imgs []Image, out any) error {
	if v.client == nil {
		return problem.Unavailable("vision is not configured")
	}
	// Writes to a buffer cannot fail.
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if kind != "" {
		_ = mw.WriteField("kind", kind)
	}
	for _, img := range imgs {
		w, _ := mw.CreateFormFile(field, img.Name)
		_, _ = w.Write(img.Data)
	}
	_ = mw.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.base+path, &body)
	if err != nil {
		return problem.Internal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	err = v.client.Do(req, out)
	if errors.Is(err, svcclient.ErrForbidden) || errors.Is(err, svcclient.ErrNotFound) {
		return problem.BadGateway("vision rejected the request").Wrap(err)
	}
	switch svcclient.Status(err) {
	case http.StatusRequestEntityTooLarge:
		return problem.PayloadTooLarge("image is too large")
	case http.StatusUnsupportedMediaType:
		return problem.UnsupportedMediaType("unsupported image format")
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return problem.Validation(map[string]string{"image": "invalid"})
	}
	return err
}

// ExtractIdentity reads first name, last name and birth date from an ID document photo.
// kind is auto, fr_id_card or epita_card.
func (v *Vision) ExtractIdentity(ctx context.Context, img Image, kind string) (Identity, error) {
	var out Identity
	err := v.post(ctx, "/v1/extract/identity", kind, "image", []Image{img}, &out)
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
	err := v.post(ctx, "/v1/detect/qr", "", "images", imgs, &out)
	return out.Codes, err
}
