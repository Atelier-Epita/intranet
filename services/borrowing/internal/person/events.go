package person

import (
	"context"
	"time"
)

// Event types published on borrowing.person.v1.
const (
	EventCreated       = "borrowing.person.created"
	EventUpdated       = "borrowing.person.updated"
	EventPhotoReplaced = "borrowing.person.photo_replaced"
	EventReactivated   = "borrowing.person.reactivated"
	EventArchived      = "borrowing.person.archived"
	EventShredded      = "borrowing.person.shredded"
)

// PII groups the identifying fields; in events and documents every value is sealed with the person key.
type PII struct {
	FirstName string `bson:"first_name,omitempty" json:"first_name,omitempty"`
	LastName  string `bson:"last_name,omitempty" json:"last_name,omitempty"`
	BirthDate string `bson:"birth_date,omitempty" json:"birth_date,omitempty"`
	Email     string `bson:"email,omitempty" json:"email,omitempty"`
	Phone     string `bson:"phone,omitempty" json:"phone,omitempty"`
}

func (p *PII) fields() []*string {
	return []*string{&p.FirstName, &p.LastName, &p.BirthDate, &p.Email, &p.Phone}
}

// CreatedData is the payload of borrowing.person.created.
type CreatedData struct {
	PII          PII      `bson:"pii" json:"pii"`
	DocumentType string   `bson:"document_type" json:"document_type"`
	MemberID     string   `bson:"member_id,omitempty" json:"member_id,omitempty"`
	SiteIDs      []string `bson:"site_ids" json:"site_ids"`
	HasPhoto     bool     `bson:"has_photo" json:"has_photo"`
}

// UpdatedData is the payload of borrowing.person.updated; Fields lists the changed fields.
type UpdatedData struct {
	Fields       []string `bson:"fields" json:"fields"`
	PII          PII      `bson:"pii" json:"pii"`
	DocumentType string   `bson:"document_type,omitempty" json:"document_type,omitempty"`
	MemberID     string   `bson:"member_id,omitempty" json:"member_id,omitempty"`
}

// PhotoReplacedData is the payload of borrowing.person.photo_replaced.
type PhotoReplacedData struct{}

// ReactivatedData is the payload of borrowing.person.reactivated.
type ReactivatedData struct{}

// ArchivedData is the payload of borrowing.person.archived (photo and contact deleted).
type ArchivedData struct {
	PhotoDeleted bool       `bson:"photo_deleted" json:"photo_deleted"`
	ShredAt      *time.Time `bson:"shred_at,omitempty" json:"shred_at,omitempty"`
}

// ShreddedData is the payload of borrowing.person.shredded.
type ShreddedData struct {
	ShreddedAt time.Time `bson:"shredded_at" json:"shredded_at"`
}

func (s *Service) seal(ctx context.Context, subject string, p PII) (PII, error) {
	for _, f := range p.fields() {
		v, err := s.Keys.SealString(ctx, subject, *f)
		if err != nil {
			return PII{}, err
		}
		*f = v
	}
	return p, nil
}

func (s *Service) open(ctx context.Context, subject string, p PII) (PII, error) {
	for _, f := range p.fields() {
		v, err := s.Keys.OpenString(ctx, subject, *f)
		if err != nil {
			return PII{}, err
		}
		*f = v
	}
	return p, nil
}

func (p Person) pii() PII {
	return PII{FirstName: p.FirstName, LastName: p.LastName, BirthDate: p.BirthDate, Email: p.Email, Phone: p.Phone}
}

func (p *Person) setPII(v PII) {
	p.FirstName, p.LastName, p.BirthDate, p.Email, p.Phone = v.FirstName, v.LastName, v.BirthDate, v.Email, v.Phone
}
