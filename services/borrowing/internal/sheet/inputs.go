package sheet

import (
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// BorrowerView is the API representation of a borrower.
type BorrowerView struct {
	Kind        string `json:"kind"`
	MemberID    string `json:"member_id,omitempty"`
	PersonID    string `json:"person_id,omitempty"`
	DisplayName string `json:"display_name"`
	Erased      bool   `json:"erased,omitempty"`
}

// SignatureView is the API representation of a signature.
type SignatureView struct {
	FileID            string    `json:"file_id"`
	CertificateFileID string    `json:"certificate_file_id,omitempty"`
	SignerName        string    `json:"signer_name"`
	SignedAt          time.Time `json:"signed_at"`
}

// SigningView is the signature request in progress (without its secret token).
type SigningView struct {
	RequestedAt time.Time `json:"requested_at"`
}

// View is the API representation of a sheet.
type View struct {
	ID               string         `json:"id"`
	Version          int64          `json:"version"`
	SiteID           string         `json:"site_id"`
	ProjectID        string         `json:"project_id,omitempty"`
	Borrower         BorrowerView   `json:"borrower"`
	Lines            []Line         `json:"lines"`
	DueAt            time.Time      `json:"due_at"`
	Overdue          bool           `json:"overdue"`
	Purpose          string         `json:"purpose,omitempty"`
	Status           string         `json:"status"`
	CheckoutPhotoIDs []string       `json:"checkout_photo_ids"`
	Signing          *SigningView   `json:"signing,omitempty"`
	Signature        *SignatureView `json:"signature,omitempty"`
	Returns          []Return       `json:"returns"`
	Reminders        Reminders      `json:"reminders"`
	CreatedBy        string         `json:"created_by"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	SubmittedAt      *time.Time     `json:"submitted_at,omitempty"`
	ApprovedAt       *time.Time     `json:"approved_at,omitempty"`
	ApprovedBy       string         `json:"approved_by,omitempty"`
	ReturnedAt       *time.Time     `json:"returned_at,omitempty"`
	CancelledAt      *time.Time     `json:"cancelled_at,omitempty"`
}

// BorrowerInput selects the borrower of a new sheet. DisplayName is required for members
// (snapshot of the member profile name); externals reference an existing person.
type BorrowerInput struct {
	Kind        string `json:"kind"`
	MemberID    string `json:"member_id"`
	PersonID    string `json:"person_id"`
	DisplayName string `json:"display_name"`
}

// Input describes a sheet to create. Drafts may have no items yet (e.g. before a QR detection);
// submitting requires at least one.
type Input struct {
	SiteID    string        `json:"site_id"`
	ProjectID string        `json:"project_id"`
	Borrower  BorrowerInput `json:"borrower"`
	ItemIDs   []string      `json:"item_ids"`
	DueAt     time.Time     `json:"due_at"`
	Purpose   string        `json:"purpose"`
}

// Patch updates a draft; nil fields are unchanged.
type Patch struct {
	ItemIDs          *[]string  `json:"item_ids"`
	DueAt            *time.Time `json:"due_at"`
	Purpose          *string    `json:"purpose"`
	CheckoutPhotoIDs *[]string  `json:"checkout_photo_ids"`
}

// ReturnInput records returned items.
type ReturnInput struct {
	ItemIDs       []string `json:"item_ids"`
	PhotoIDs      []string `json:"photo_ids"`
	ConditionNote string   `json:"condition_note"`
}

// Validate checks an input at time now.
func (in Input) Validate(now time.Time) error {
	f := fieldErrors{}
	f.check(arn.ValidSlug(in.SiteID), "site_id", "site")
	f.check(in.ProjectID == "" || ids.Valid(in.ProjectID), "project_id", "format")
	switch in.Borrower.Kind {
	case KindMember:
		f.check(memberRe.MatchString(in.Borrower.MemberID), "borrower.member_id", "format")
		f.check(validName(in.Borrower.DisplayName), "borrower.display_name", "required")
	case KindExternal:
		f.check(ids.Valid(in.Borrower.PersonID), "borrower.person_id", "format")
	default:
		f["borrower.kind"] = "oneof"
	}
	f.check(validIDs(in.ItemIDs, MaxItems), "item_ids", "items")
	f.check(validDue(in.DueAt, now), "due_at", "future")
	f.check(validText(in.Purpose, 500), "purpose", "max")
	return problem.Invalid(f)
}

// Validate checks a patch at time now.
func (p Patch) Validate(now time.Time) error {
	f := fieldErrors{}
	if p.ItemIDs != nil {
		f.check(validIDs(*p.ItemIDs, MaxItems), "item_ids", "items")
	}
	if p.DueAt != nil {
		f.check(validDue(*p.DueAt, now), "due_at", "future")
	}
	if p.Purpose != nil {
		f.check(validText(*p.Purpose, 500), "purpose", "max")
	}
	if p.CheckoutPhotoIDs != nil {
		f.check(validIDs(*p.CheckoutPhotoIDs, MaxPhotos), "checkout_photo_ids", "files")
	}
	return problem.Invalid(f)
}

// Validate checks a return against the open items of s.
func (in ReturnInput) Validate(s Sheet) error {
	f := fieldErrors{}
	open := s.OpenItemIDs()
	ok := len(in.ItemIDs) > 0 && validIDs(in.ItemIDs, MaxItems)
	for _, id := range in.ItemIDs {
		ok = ok && slices.Contains(open, id)
	}
	f.check(ok, "item_ids", "open_items")
	f.check(validIDs(in.PhotoIDs, MaxPhotos), "photo_ids", "files")
	f.check(validText(in.ConditionNote, 1000), "condition_note", "max")
	return problem.Invalid(f)
}
