// Package sheet implements the borrowing sheet aggregate:
// draft → awaiting_signature → pending_approval → checked_out → partially_returned → returned
// (+ cancelled). The borrower signs a generated PDF through the signatures service (Documenso).
//
// Borrower and signer names are sealed with the borrower subject key (member ID or external
// person ID) so that erasing a member or shredding a person turns them into pseudonyms.
package sheet

import (
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/ids"
)

// Statuses.
const (
	StatusDraft     = "draft"
	StatusSigning   = "awaiting_signature"
	StatusPending   = "pending_approval"
	StatusOngoing   = "checked_out"
	StatusPartial   = "partially_returned"
	StatusReturned  = "returned"
	StatusCancelled = "cancelled"
)

// Borrower kinds.
const (
	KindMember   = "member"
	KindExternal = "external"
)

// Limits.
const (
	MaxItems   = 100
	MaxPhotos  = 20
	MaxDueDays = 366
)

// Borrower identifies who borrows. Name is sealed with Subject().
type Borrower struct {
	Kind     string `bson:"kind"`
	MemberID string `bson:"member_id,omitempty"`
	PersonID string `bson:"person_id,omitempty"`
	Name     string `bson:"name,omitempty"`
	Erased   bool   `bson:"erased,omitempty"`
}

// Subject returns the key subject of the borrower.
func (b Borrower) Subject() string {
	if b.Kind == KindMember {
		return b.MemberID
	}
	return b.PersonID
}

// Line is one borrowed item.
type Line struct {
	ItemID     string     `bson:"item_id" json:"item_id"`
	Name       string     `bson:"name" json:"name"`
	ShortCode  string     `bson:"short_code,omitempty" json:"short_code,omitempty"`
	ReturnedAt *time.Time `bson:"returned_at" json:"returned_at,omitempty"`
	ReturnID   string     `bson:"return_id,omitempty" json:"return_id,omitempty"`
}

// Return is one (possibly partial) return.
type Return struct {
	ID            string    `bson:"id" json:"id"`
	ItemIDs       []string  `bson:"item_ids" json:"item_ids"`
	PhotoIDs      []string  `bson:"photo_ids" json:"photo_ids"`
	ConditionNote string    `bson:"condition_note,omitempty" json:"condition_note,omitempty"`
	ReturnedBy    string    `bson:"returned_by" json:"returned_by"`
	At            time.Time `bson:"at" json:"at"`
}

// Signing is the signature request in progress (an envelope of the signatures service).
type Signing struct {
	EnvelopeID  string    `bson:"envelope_id"`
	RequestedBy string    `bson:"requested_by"`
	RequestedAt time.Time `bson:"requested_at"`
}

// Signature is the electronic signature of the sheet: the signed PDF and its signing
// certificate, which name the borrower, are deleted (empty IDs) by PurgeSigned.
// SignerName is sealed.
type Signature struct {
	EnvelopeID        string    `bson:"envelope_id,omitempty"`
	FileID            string    `bson:"file_id,omitempty"`
	CertificateFileID string    `bson:"certificate_file_id,omitempty"`
	SignerName        string    `bson:"signer_name"`
	SignedAt          time.Time `bson:"signed_at"`
}

// Reminders records the reminders already sent.
type Reminders struct {
	DueSoonAt *time.Time `bson:"due_soon_at,omitempty" json:"due_soon_at,omitempty"`
	OverdueAt *time.Time `bson:"overdue_at,omitempty" json:"overdue_at,omitempty"`
}

// Sheet is the current-state document.
type Sheet struct {
	ID               string     `bson:"_id"`
	Version          int64      `bson:"version"`
	SiteID           string     `bson:"site_id"`
	ProjectID        string     `bson:"project_id,omitempty"`
	Borrower         Borrower   `bson:"borrower"`
	Lines            []Line     `bson:"lines"`
	ItemIDs          []string   `bson:"item_ids"`
	DueAt            time.Time  `bson:"due_at"`
	Purpose          string     `bson:"purpose,omitempty"`
	Status           string     `bson:"status"`
	CheckoutPhotoIDs []string   `bson:"checkout_photo_ids"`
	Signing          *Signing   `bson:"signing,omitempty"`
	Signature        *Signature `bson:"signature,omitempty"`
	Returns          []Return   `bson:"returns"`
	SearchTerms      []string   `bson:"search_terms"`
	Reminders        Reminders  `bson:"reminders"`
	CreatedBy        string     `bson:"created_by"`
	CreatedAt        time.Time  `bson:"created_at"`
	UpdatedAt        time.Time  `bson:"updated_at"`
	SubmittedAt      *time.Time `bson:"submitted_at,omitempty"`
	ApprovedAt       *time.Time `bson:"approved_at,omitempty"`
	ApprovedBy       string     `bson:"approved_by,omitempty"`
	ReturnedAt       *time.Time `bson:"returned_at,omitempty"`
	CancelledAt      *time.Time `bson:"cancelled_at,omitempty"`
}

// Active reports whether items are out.
func (s Sheet) Active() bool { return s.Status == StatusOngoing || s.Status == StatusPartial }

// AcceptsFiles reports whether the borrower may still attach files: checkout photos before
// checkout, return photos while items are out.
func (s Sheet) AcceptsFiles() bool {
	return s.Open() || s.Active()
}

// Open reports whether the sheet is not checked out yet (cancellable).
func (s Sheet) Open() bool {
	return s.Status == StatusDraft || s.Status == StatusSigning || s.Status == StatusPending
}

// OpenItemIDs returns the items not returned yet.
func (s Sheet) OpenItemIDs() []string {
	out := []string{}
	for _, l := range s.Lines {
		if l.ReturnedAt == nil {
			out = append(out, l.ItemID)
		}
	}
	return out
}

// ARN returns the resource identifier of a sheet.
func ARN(site, id string) arn.ARN { return arn.New("borrowing", site, "sheet", id) }

// ARN returns the resource identifier of s.
func (s Sheet) ARN() arn.ARN { return ARN(s.SiteID, s.ID) }

// Parents returns the authz parents of a sheet of site, optionally linked to a project.
func Parents(site, project string) []arn.ARN {
	out := []arn.ARN{arn.Site(site)}
	if project != "" {
		out = append(out, arn.Project(site, project))
	}
	return out
}

// Parents returns the authz parents of s.
func (s Sheet) Parents() []arn.ARN { return Parents(s.SiteID, s.ProjectID) }

// signatureARN returns a new owner for the signed copies of s. A sub-resource has no permission in the
// catalogue: the files service always asks borrowing about it.
func (s Sheet) signatureARN() arn.ARN {
	return arn.New("borrowing", s.SiteID, "sheet", s.ID, "signature", ids.New())
}

// OwnerOf returns the ID of the sheet a file owner belongs to: the sheet itself (photos, and the signed
// copies of older sheets) or, when signed is set, one of its signatures. ok is false for other resources.
func OwnerOf(a arn.ARN) (id string, signed, ok bool) {
	if a.Service != "borrowing" || len(a.Path) == 0 || len(a.Path) > 2 || a.Path[0].Type != "sheet" || !ids.Valid(a.Path[0].ID) {
		return "", false, false
	}
	signed = len(a.Path) == 2
	return a.Path[0].ID, signed, !signed || a.Path[1].Type == "signature" && ids.Valid(a.Path[1].ID)
}

// Filters on the statuses of the sheets not checked out yet and of those holding items.
var (
	openStatus   = bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{StatusDraft, StatusSigning, StatusPending}}}}
	activeStatus = bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{StatusOngoing, StatusPartial}}}}
)

var memberRe = regexp.MustCompile(`^[0-9a-f-]{36}$`)

type fieldErrors map[string]string

func (f fieldErrors) check(ok bool, field, tag string) {
	if !ok {
		f[field] = tag
	}
}

func validIDs(list []string, maxLen int) bool {
	if len(list) > maxLen {
		return false
	}
	seen := map[string]bool{}
	for _, id := range list {
		if !ids.Valid(id) || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

func validDue(due, now time.Time) bool {
	return due.After(now) && due.Before(now.AddDate(0, 0, MaxDueDays))
}

func validText(s string, maxLen int) bool { return len([]rune(s)) <= maxLen }

// shortID returns the pseudonymous suffix shown after erasure.
func shortID(id string) string {
	s := strings.ReplaceAll(id, "-", "")
	return strings.ToLower(s[:min(8, len(s))])
}
