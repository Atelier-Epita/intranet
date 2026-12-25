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
// Events never hold the contact, which is deleted long before the key: see withoutContact.
type PII struct {
	FirstName string `bson:"first_name,omitempty" json:"first_name,omitempty"`
	LastName  string `bson:"last_name,omitempty" json:"last_name,omitempty"`
	BirthDate string `bson:"birth_date,omitempty" json:"birth_date,omitempty"`
	Email     string `bson:"email,omitempty" json:"email,omitempty"`
	Phone     string `bson:"phone,omitempty" json:"phone,omitempty"`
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

// ArchivedData is the payload of borrowing.person.archived (photo and contact deleted).
type ArchivedData struct {
	PhotoDeleted bool       `bson:"photo_deleted" json:"photo_deleted"`
	ShredAt      *time.Time `bson:"shred_at,omitempty" json:"shred_at,omitempty"`
}

// ShreddedData is the payload of borrowing.person.shredded.
type ShreddedData struct {
	ShreddedAt time.Time `bson:"shredded_at" json:"shredded_at"`
}

// withoutContact returns p without e-mail and phone.
func (p PII) withoutContact() PII {
	p.Email, p.Phone = "", ""
	return p
}

// Names of the identity fields in the keyring.
const (
	fieldFirstName = "first_name"
	fieldLastName  = "last_name"
	fieldPhoto     = "photo"
)

// convert applies fn, SealField or OpenField of the keyring, to every field of p.
func (p PII) convert(ctx context.Context, subject string, fn func(ctx context.Context, subject, field, v string) (string, error)) (PII, error) {
	for name, f := range map[string]*string{fieldFirstName: &p.FirstName, fieldLastName: &p.LastName,
		"birth_date": &p.BirthDate, "email": &p.Email, "phone": &p.Phone} {
		v, err := fn(ctx, subject, name, *f)
		if err != nil {
			return PII{}, err
		}
		*f = v
	}
	return p, nil
}
