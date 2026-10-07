// Package file implements the files domain: uploads, metadata, access control,
// download URLs, soft deletion and purge.
package file

import (
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/files/internal/media"
)

// Event types published on files.file.v1.
const (
	EventUploaded = "files.file.uploaded"
	EventDeleted  = "files.file.deleted"
)

// Audit actions.
const (
	ActionUpload = "files.file.upload"
	ActionDelete = "files.file.delete"
	ActionPurge  = "files.file.purge"
)

var (
	errNotFound       = problem.NotFound("file_not_found", "file not found")
	errVariant        = problem.NotFound("variant_not_found", "variant not found")
	errEmpty          = problem.Validation(map[string]string{"file": "required"})
	errUnsupported    = problem.UnsupportedMediaType("file type is not allowed")
	errInvalidContent = problem.Validation(map[string]string{"file": "unreadable"})
	errTooManyPixels  = problem.PayloadTooLarge("image dimensions are too large")
	errStorage        = problem.Unavailable("file storage unavailable")
	errDatabase       = problem.Unavailable("file database unavailable")
)

// Variant is a stored rendition of a file.
type Variant struct {
	Name        string `bson:"name" json:"name"`
	Key         string `bson:"key" json:"-"`
	ContentType string `bson:"content_type" json:"content_type"`
	Size        int64  `bson:"size" json:"size"`
	Width       int    `bson:"width,omitempty" json:"width,omitempty"`
	Height      int    `bson:"height,omitempty" json:"height,omitempty"`
}

// File is the metadata of an uploaded file. Size, content type and SHA-256 describe the
// stored original variant (after conversion), i.e. what a download returns.
type File struct {
	ID          string     `bson:"_id" json:"id"`
	Owner       string     `bson:"owner" json:"owner"`
	Parents     []string   `bson:"parents,omitempty" json:"parents,omitempty"`
	SiteID      string     `bson:"site_id" json:"site_id"`
	Name        string     `bson:"name" json:"name"`
	ContentType string     `bson:"content_type" json:"content_type"`
	Size        int64      `bson:"size" json:"size"`
	SHA256      string     `bson:"sha256" json:"sha256"`
	Variants    []Variant  `bson:"variants" json:"variants"`
	Purpose     string     `bson:"purpose,omitempty" json:"purpose,omitempty"`
	UploadedBy  string     `bson:"uploaded_by" json:"uploaded_by"`
	CreatedAt   time.Time  `bson:"created_at" json:"created_at"`
	DeletedAt   *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
	PurgeAt     *time.Time `bson:"purge_at,omitempty" json:"purge_at,omitempty"`
}

// ARN returns the file resource identifier (site of its owner).
func (f File) ARN() string { return arn.New("files", f.SiteID, "file", f.ID).String() }

// Variant returns the named variant; vector images serve their original as thumbnail.
func (f File) Variant(name string) (Variant, bool) {
	for _, v := range f.Variants {
		if v.Name == name {
			return v, true
		}
	}
	if name == media.Thumb && f.ContentType == media.SVG.ContentType {
		return f.Variant(media.Original)
	}
	return Variant{}, false
}

// Link is a short-lived download URL.
type Link struct {
	URL       string    `json:"url"`
	Variant   string    `json:"variant"`
	ExpiresAt time.Time `json:"expires_at"`
}

// UploadedData is the payload of files.file.uploaded (identifiers only, no file name).
type UploadedData struct {
	ID          string   `json:"id"`
	Owner       string   `json:"owner"`
	SiteID      string   `json:"site_id"`
	ContentType string   `json:"content_type"`
	Size        int64    `json:"size"`
	Purpose     string   `json:"purpose,omitempty"`
	Variants    []string `json:"variants"`
}

// DeletedData is the payload of files.file.deleted.
type DeletedData struct {
	ID      string    `json:"id"`
	Owner   string    `json:"owner"`
	SiteID  string    `json:"site_id"`
	PurgeAt time.Time `json:"purge_at"`
}
