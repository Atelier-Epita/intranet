package member

import (
	"context"
	"time"
)

// Event types published on members.member.v1.
const (
	EventCreated       = "members.member.created"
	EventUpdated       = "members.member.updated"
	EventStatusChanged = "members.member.status_changed"
	EventBlameChanged  = "members.member.blame_changed"
	EventDeleted       = "members.member.deleted"
	EventRestored      = "members.member.restored"
	EventErased        = "members.member.erased"
)

// PII groups the identifying fields; in events every value is sealed with the member key.
type PII struct {
	FirstName      string `bson:"first_name,omitempty" json:"first_name,omitempty"`
	LastName       string `bson:"last_name,omitempty" json:"last_name,omitempty"`
	DisplayName    string `bson:"display_name,omitempty" json:"display_name,omitempty"`
	WorkspaceEmail string `bson:"workspace_email,omitempty" json:"workspace_email,omitempty"`
	PersonalEmail  string `bson:"personal_email,omitempty" json:"personal_email,omitempty"`
	Phone          string `bson:"phone,omitempty" json:"phone,omitempty"`
	BirthDate      string `bson:"birth_date,omitempty" json:"birth_date,omitempty"`
	Pronouns       string `bson:"pronouns,omitempty" json:"pronouns,omitempty"`
}

func (p *PII) fields() []*string {
	return []*string{&p.FirstName, &p.LastName, &p.DisplayName, &p.WorkspaceEmail, &p.PersonalEmail, &p.Phone,
		&p.BirthDate, &p.Pronouns}
}

// CreatedData is the payload of members.member.created.
type CreatedData struct {
	PII             PII      `bson:"pii" json:"pii"`
	WorkspaceUserID string   `bson:"workspace_user_id,omitempty" json:"workspace_user_id,omitempty"`
	Locale          string   `bson:"locale" json:"locale"`
	Poles           []string `bson:"poles" json:"poles"`
	SiteIDs         []string `bson:"site_ids" json:"site_ids"`
	Status          string   `bson:"status" json:"status"`
	Source          string   `bson:"source" json:"source"`
}

// UpdatedData is the payload of members.member.updated; Fields lists the changed fields.
type UpdatedData struct {
	Fields    []string `bson:"fields" json:"fields"`
	PII       PII      `bson:"pii" json:"pii"`
	Locale    string   `bson:"locale,omitempty" json:"locale,omitempty"`
	AvatarKey string   `bson:"avatar_key,omitempty" json:"avatar_key,omitempty"`
	Poles     []string `bson:"poles,omitempty" json:"poles,omitempty"`
	SiteIDs   []string `bson:"site_ids,omitempty" json:"site_ids,omitempty"`
}

// StatusChangedData is the payload of members.member.status_changed.
type StatusChangedData struct {
	From string `bson:"from" json:"from"`
	To   string `bson:"to" json:"to"`
}

// BlameChangedData records a counter adjustment without personal information.
type BlameChangedData struct {
	From  int `bson:"from" json:"from"`
	To    int `bson:"to" json:"to"`
	Delta int `bson:"delta" json:"delta"`
}

// DeletedData is the payload of members.member.deleted.
type DeletedData struct {
	PurgeAt time.Time `bson:"purge_at" json:"purge_at"`
}

// RestoredData is the payload of members.member.restored.
type RestoredData struct{}

// ErasedData is the payload of members.member.erased.
type ErasedData struct {
	ErasedAt time.Time `bson:"erased_at" json:"erased_at"`
	Forced   bool      `bson:"forced" json:"forced"`
}

// seal encrypts every non-empty field of p for subject.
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

// open decrypts every non-empty field of p.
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
