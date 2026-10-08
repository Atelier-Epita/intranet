// Package person implements the ExternalPerson aggregate: a non-member borrower whose identity
// (names, birth date, contact) is encrypted with a per-person key and whose ID document photo is
// stored sealed in the identity bucket. Retention: the photo and contact are dropped once nothing
// is borrowed any more (archive), names and birth date are crypto-shredded after the archive period.
package person

import (
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Statuses (French slugs).
const (
	StatusActive   = "active"
	StatusArchived = "archived"
	StatusShredded = "erased"
)

// DocumentTypes lists the accepted identity documents.
var DocumentTypes = []string{"fr_id_card", "epita_card", "other"}

// Person is the current-state document. Identity fields hold sealed values.
type Person struct {
	ID           string     `bson:"_id"`
	Version      int64      `bson:"version"`
	FirstName    string     `bson:"first_name,omitempty"`
	LastName     string     `bson:"last_name,omitempty"`
	BirthDate    string     `bson:"birth_date,omitempty"`
	Email        string     `bson:"email,omitempty"`
	Phone        string     `bson:"phone,omitempty"`
	DocumentType string     `bson:"document_type"`
	MemberID     string     `bson:"member_id,omitempty"`
	SiteIDs      []string   `bson:"site_ids"`
	Channels     []string   `bson:"channels"`
	PhotoKey     string     `bson:"photo_key,omitempty"`
	PhotoType    string     `bson:"photo_type,omitempty"`
	Status       string     `bson:"status"`
	SearchTerms  []string   `bson:"search_terms"`
	ArchiveAt    *time.Time `bson:"archive_at,omitempty"`
	ShredAt      *time.Time `bson:"shred_at,omitempty"`
	ArchivedAt   *time.Time `bson:"archived_at,omitempty"`
	ShreddedAt   *time.Time `bson:"shredded_at,omitempty"`
	CreatedBy    string     `bson:"created_by"`
	CreatedAt    time.Time  `bson:"created_at"`
	UpdatedAt    time.Time  `bson:"updated_at"`
}

// View is the API representation without identity data.
type View struct {
	ID           string     `json:"id"`
	DisplayName  string     `json:"display_name"`
	DocumentType string     `json:"document_type"`
	MemberID     string     `json:"member_id,omitempty"`
	SiteIDs      []string   `json:"site_ids"`
	Channels     []string   `json:"channels"`
	HasPhoto     bool       `json:"has_photo"`
	Status       string     `json:"status"`
	ArchiveAt    *time.Time `json:"archive_at,omitempty"`
	ShredAt      *time.Time `json:"shred_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Identity is the decrypted identity, only served with borrowing.identity.read.
type Identity struct {
	ID           string `json:"id"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	BirthDate    string `json:"birth_date"`
	Email        string `json:"email,omitempty"`
	Phone        string `json:"phone,omitempty"`
	DocumentType string `json:"document_type"`
	HasPhoto     bool   `json:"has_photo"`
}

// Input describes a person to create.
type Input struct {
	FirstName    string `json:"first_name" form:"first_name"`
	LastName     string `json:"last_name" form:"last_name"`
	BirthDate    string `json:"birth_date" form:"birth_date"`
	Email        string `json:"email" form:"email"`
	Phone        string `json:"phone" form:"phone"`
	DocumentType string `json:"document_type" form:"document_type"`
	MemberID     string `json:"member_id" form:"member_id"`
	SiteID       string `json:"site_id" form:"site_id"`
}

// Patch is a partial update; nil fields are unchanged.
type Patch struct {
	FirstName    *string `json:"first_name"`
	LastName     *string `json:"last_name"`
	BirthDate    *string `json:"birth_date"`
	Email        *string `json:"email"`
	Phone        *string `json:"phone"`
	DocumentType *string `json:"document_type"`
	MemberID     *string `json:"member_id"`
}

// Photo is an uploaded identity document picture.
type Photo struct {
	Data        []byte
	ContentType string
}

// ARN returns the resource identifier of a person.
func ARN(id string) arn.ARN { return arn.New("borrowing", arn.Wildcard, "person", id) }

// Collection is the ARN covering every person.
var Collection = ARN(arn.Wildcard)

// Parents returns the site ARNs of a person.
func (p Person) Parents() []arn.ARN {
	out := make([]arn.ARN, 0, len(p.SiteIDs))
	for _, s := range p.SiteIDs {
		out = append(out, arn.New("settings", s, "site", s))
	}
	return out
}

// Pseudonym is the name shown once an identity is shredded.
func Pseudonym(id string) string {
	return "Personne externe #" + strings.ToLower(id[max(0, len(id)-6):])
}

var (
	phoneRe  = regexp.MustCompile(`^\+?[0-9 ().-]{6,24}$`)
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

func validName(s string) bool { s = strings.TrimSpace(s); return s != "" && len([]rune(s)) <= 64 }

func validEmail(s string) bool {
	if s == "" {
		return true
	}
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && len(s) <= 254
}

func validBirthDate(s string) bool {
	t, err := time.Parse(time.DateOnly, s)
	return err == nil && t.Year() >= 1900 && t.Before(time.Now())
}

func (f fieldErrors) contact(email, phone, doc, member string) {
	f.check(validEmail(email), "email", "email")
	f.check(phone == "" || phoneRe.MatchString(phone), "phone", "phone")
	f.check(slices.Contains(DocumentTypes, doc), "document_type", "oneof")
	f.check(member == "" || memberRe.MatchString(member), "member_id", "format")
}

// Validate checks an input.
func (in Input) Validate() error {
	f := fieldErrors{}
	f.check(validName(in.FirstName), "first_name", "required")
	f.check(validName(in.LastName), "last_name", "required")
	f.check(validBirthDate(in.BirthDate), "birth_date", "date")
	f.contact(in.Email, in.Phone, in.DocumentType, in.MemberID)
	f.check(siteRe.MatchString(in.SiteID), "site_id", "site")
	return f.err()
}

func deref(p *string, def string) string {
	if p == nil {
		return def
	}
	return *p
}

// Validate checks a patch.
func (p Patch) Validate() error {
	f := fieldErrors{}
	if p.FirstName != nil {
		f.check(validName(*p.FirstName), "first_name", "required")
	}
	if p.LastName != nil {
		f.check(validName(*p.LastName), "last_name", "required")
	}
	if p.BirthDate != nil {
		f.check(validBirthDate(*p.BirthDate), "birth_date", "date")
	}
	f.contact(deref(p.Email, ""), deref(p.Phone, ""), deref(p.DocumentType, "other"), deref(p.MemberID, ""))
	return f.err()
}

func channels(email, phone string) []string {
	out := []string{}
	if email != "" {
		out = append(out, "email")
	}
	if phone != "" {
		out = append(out, "phone")
	}
	return out
}

func photoKey(id string) string { return "persons/" + id + "/" + ids.New() }
