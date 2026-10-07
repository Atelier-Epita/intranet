// Package sheet implements the borrowing sheet aggregate:
// brouillon → en_attente_validation → en_cours → partiellement_rendu → rendu (+ annule).
//
// Borrower and signer names are sealed with the borrower subject key (member ID or external
// person ID) so that erasing a member or shredding a person turns them into pseudonyms.
package sheet

import (
	"regexp"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Statuses (French slugs).
const (
	StatusDraft     = "brouillon"
	StatusPending   = "en_attente_validation"
	StatusOngoing   = "en_cours"
	StatusPartial   = "partiellement_rendu"
	StatusReturned  = "rendu"
	StatusCancelled = "annule"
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

// Signature is the on-screen signature (a file of the sheet). SignerName is sealed.
type Signature struct {
	FileID     string    `bson:"file_id"`
	SignerName string    `bson:"signer_name"`
	SignedAt   time.Time `bson:"signed_at"`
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

// AcceptsFiles reports whether the borrower may still attach files: checkout photos and the
// signature before checkout, return photos while items are out.
func (s Sheet) AcceptsFiles() bool {
	return s.Status == StatusDraft || s.Status == StatusPending || s.Active()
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
	out := []arn.ARN{arn.New("settings", site, "site", site)}
	if project != "" {
		out = append(out, arn.New("projects", site, "project", project))
	}
	return out
}

// Parents returns the authz parents of s.
func (s Sheet) Parents() []arn.ARN { return Parents(s.SiteID, s.ProjectID) }

var (
	siteRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	memberRe = regexp.MustCompile(`^[0-9a-f-]{36}$`)
)

// ValidSite reports whether s is a site slug.
func ValidSite(s string) bool { return siteRe.MatchString(s) }

type fieldErrors map[string]string

func (f fieldErrors) check(ok bool, field, tag string) {
	if !ok {
		f[field] = tag
	}
}

func (f fieldErrors) err() error {
	if len(f) == 0 {
		return nil
	}
	return problem.Validation(f)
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

func validName(s string) bool { s = strings.TrimSpace(s); return s != "" && len([]rune(s)) <= 128 }

// shortID returns the pseudonymous suffix shown after erasure.
func shortID(id string) string {
	s := strings.ReplaceAll(id, "-", "")
	return strings.ToLower(s[:min(8, len(s))])
}
