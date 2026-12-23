// Package agreement manages the documents members sign (member charter, workshop rules): staff
// publish versions as PDF files, members sign them in Documenso, and a new version may ask for a
// new signature.
package agreement

import (
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// EnvelopeKind is the kind of the envelopes of members documents.
const EnvelopeKind = "member_document"

// MaxPDFBytes bounds a published PDF; the signatures service accepts 10 MiB with the signature page.
const MaxPDFBytes = 8 << 20

const (
	maxTitle = 160
	maxNote  = 1000
)

// Events published on members.document.v1.
const (
	EventCreated   = "members.document.created"
	EventUpdated   = "members.document.updated"
	EventPublished = "members.document.published"
	EventSigned    = "members.document.signed"
)

// States of a document for a member.
const (
	StateRequired = "required" // never signed
	StateOutdated = "outdated" // signed before a version asking for a new signature
	StateSigned   = "signed"
)

// Signature statuses.
const (
	statusPending = "pending"
	statusSigned  = "signed"
)

// Version is a published PDF. Versions never change.
type Version struct {
	ID                string    `bson:"_id" json:"id"`
	DocumentID        string    `bson:"document_id" json:"document_id"`
	Number            int       `bson:"number" json:"number"`
	FileID            string    `bson:"file_id" json:"file_id"`
	SHA256            string    `bson:"sha256" json:"sha256"`
	ChangeNote        string    `bson:"change_note" json:"change_note"`
	RequiresSignature bool      `bson:"requires_signature" json:"requires_signature"`
	PublishedAt       time.Time `bson:"published_at" json:"published_at"`
	PublishedBy       string    `bson:"published_by" json:"-"`
}

// Document is a document to sign. Current is absent until a first version is published.
type Document struct {
	ID    string `bson:"_id" json:"id"`
	Rev   int64  `bson:"rev" json:"-"`
	Title string `bson:"title" json:"title"`
	// Blocking documents are signed before using the intranet; others are only reminded.
	Blocking bool     `bson:"blocking" json:"blocking"`
	Current  *Version `bson:"current,omitempty" json:"current,omitempty"`
	// Required is the last version that asked for a new signature: signing it or a later one is enough.
	Required   int        `bson:"required" json:"required_version"`
	CreatedAt  time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time  `bson:"updated_at" json:"updated_at"`
	ArchivedAt *time.Time `bson:"archived_at,omitempty" json:"archived_at,omitempty"`
}

// Open reports whether members may sign d.
func (d Document) Open() bool { return d.Current != nil && d.ArchivedAt == nil }

// Signature is the signature of a version by a member, pending until it is completed.
type Signature struct {
	ID                string     `bson:"_id" json:"id"`
	DocumentID        string     `bson:"document_id" json:"document_id"`
	MemberID          string     `bson:"member_id" json:"member_id"`
	Version           int        `bson:"version" json:"version"`
	Status            string     `bson:"status" json:"-"`
	EnvelopeID        string     `bson:"envelope_id" json:"-"`
	RequestedAt       time.Time  `bson:"requested_at" json:"-"`
	SignedAt          *time.Time `bson:"signed_at,omitempty" json:"signed_at,omitempty"`
	FileID            string     `bson:"file_id,omitempty" json:"file_id,omitempty"`
	CertificateFileID string     `bson:"certificate_file_id,omitempty" json:"certificate_file_id,omitempty"`
}

// MemberDocument is a document seen by a member, with the last version they signed.
type MemberDocument struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Blocking  bool       `json:"blocking"`
	Current   Version    `json:"current"`
	State     string     `json:"state"`
	Pending   bool       `json:"pending"`
	Signature *Signature `json:"signature,omitempty"`
}

// Signatory is a member with the last version they signed.
type Signatory struct {
	MemberID    string     `json:"member_id"`
	DisplayName string     `json:"display_name"`
	Signature   *Signature `json:"signature,omitempty"`
}

// Input creates a document.
type Input struct {
	Title    string `json:"title"`
	Blocking bool   `json:"blocking"`
}

// Patch changes a document; nil fields are kept.
type Patch struct {
	Title    *string `json:"title"`
	Blocking *bool   `json:"blocking"`
	Archived *bool   `json:"archived"`
}

// PublishInput publishes the PDF FileID, a file attached to the document.
type PublishInput struct {
	FileID     string `json:"file_id" binding:"required,max=64"`
	ChangeNote string `json:"change_note"`
	// RequiresSignature asks everyone to sign again; the first version always does.
	RequiresSignature bool `json:"requires_signature"`
}

// EventData is the payload of the document events.
type EventData struct {
	DocumentID        string `json:"document_id"`
	Title             string `json:"title,omitempty"`
	Blocking          bool   `json:"blocking"`
	Version           int    `json:"version,omitempty"`
	RequiresSignature bool   `json:"requires_signature"`
	MemberID          string `json:"member_id,omitempty"`
}

// ARN identifies a document; its PDF versions are files of it.
func ARN(id string) arn.ARN { return arn.New("members", arn.Wildcard, "document", id) }

// SignatureARN identifies a signature under its member: the signed copies follow their erasure.
func SignatureARN(memberID, id string) arn.ARN {
	return arn.New("members", arn.Wildcard, "member", memberID, "signature", id)
}

// SignatureOwner returns the member of a signature ARN.
func SignatureOwner(a arn.ARN) (memberID string, ok bool) {
	if len(a.Path) != 2 || a.Path[0].ID == arn.Wildcard || a.Path[1].ID == arn.Wildcard ||
		a.String() != SignatureARN(a.Path[0].ID, a.Path[1].ID).String() {
		return "", false
	}
	return a.Path[0].ID, true
}

// Problems of the package.
var (
	ErrNotFound     = problem.NotFound("document_not_found", "document not found")
	errConflict     = problem.Conflict("concurrent_modification", "modified concurrently, retry")
	errNotPublished = problem.Conflict("document_not_open", "the document is archived or has no published version")
	errSigned       = problem.Conflict("already_signed", "the document is already signed")
	errNotRequested = problem.Conflict("signature_not_requested", "no signature is in progress on this document")
)

func cleanTitle(s string) (string, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return s, problem.Validation(map[string]string{"title": "required"})
	case len([]rune(s)) > maxTitle:
		return s, problem.Validation(map[string]string{"title": "max"})
	}
	return s, nil
}

func unavailable(err error) error {
	if err == nil {
		return nil
	}
	return problem.Unavailable("document store unavailable").Wrap(err)
}
