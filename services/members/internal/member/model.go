// Package member implements the member aggregate: provisioning, profile, departure and erasure.
package member

import (
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Poles are the fixed member labels.
var Poles = []string{"tech", "bike", "textile", "mechanics", "printing_3d", "communication"}

// Member is the current-state document. Private fields hold sealed values.
type Member struct {
	ID              string     `bson:"_id"`
	Version         int64      `bson:"version"`
	FirstName       string     `bson:"first_name"`
	LastName        string     `bson:"last_name"`
	DisplayName     string     `bson:"display_name"`
	WorkspaceEmail  string     `bson:"workspace_email,omitempty"`
	WorkspaceUserID string     `bson:"workspace_user_id,omitempty"`
	SearchTerms     []string   `bson:"search_terms"`
	PersonalEmail   string     `bson:"personal_email,omitempty"`
	Phone           string     `bson:"phone,omitempty"`
	BirthDate       string     `bson:"birth_date,omitempty"`
	Pronouns        string     `bson:"pronouns,omitempty"`
	Locale          string     `bson:"locale"`
	Theme           string     `bson:"theme,omitempty"`
	Poles           []string   `bson:"poles"`
	SiteIDs         []string   `bson:"site_ids"`
	Status          string     `bson:"status"`
	AvatarKey       string     `bson:"avatar_key,omitempty"`
	CreatedAt       time.Time  `bson:"created_at"`
	UpdatedAt       time.Time  `bson:"updated_at"`
	DeletedAt       *time.Time `bson:"deleted_at,omitempty"`
	PurgeAt         *time.Time `bson:"purge_at,omitempty"`
	ErasedAt        *time.Time `bson:"erased_at,omitempty"`
	// OnboardingRequired makes the web app ask for the onboarding form.
	OnboardingRequired bool `bson:"onboarding_required,omitempty"`
}

// Private holds the fields only shown to the member or with members.member.read_private.
type Private struct {
	PersonalEmail string `json:"personal_email"`
	Phone         string `json:"phone"`
	BirthDate     string `json:"birth_date"`
}

// View is the API representation of a member.
type View struct {
	ID             string     `json:"id"`
	FirstName      string     `json:"first_name"`
	LastName       string     `json:"last_name"`
	DisplayName    string     `json:"display_name"`
	WorkspaceEmail string     `json:"workspace_email,omitempty"`
	Pronouns       string     `json:"pronouns,omitempty"`
	Locale         string     `json:"locale"`
	Poles          []string   `json:"poles"`
	SiteIDs        []string   `json:"site_ids"`
	Status         string     `json:"status"`
	AvatarKey      string     `json:"avatar_key,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
	PurgeAt        *time.Time `json:"purge_at,omitempty"`
	Erased         bool       `json:"erased,omitempty"`
	Private        *Private   `json:"private,omitempty"`
	// Theme is only set with the private fields; empty until the member uses the web app.
	Theme string `json:"theme,omitempty"`

	OnboardingRequired bool `json:"onboarding_required,omitempty"`
}

// Input describes a member to create.
type Input struct {
	FirstName     string   `json:"first_name"`
	LastName      string   `json:"last_name"`
	DisplayName   string   `json:"display_name"`
	PersonalEmail string   `json:"personal_email"`
	Phone         string   `json:"phone"`
	BirthDate     string   `json:"birth_date"`
	Pronouns      string   `json:"pronouns"`
	Locale        string   `json:"locale"`
	Poles         []string `json:"poles"`
	SiteIDs       []string `json:"site_ids"`
	Status        string   `json:"status"`
}

// Patch is a partial profile update; nil fields are unchanged.
type Patch struct {
	FirstName     *string   `json:"first_name"`
	LastName      *string   `json:"last_name"`
	DisplayName   *string   `json:"display_name"`
	PersonalEmail *string   `json:"personal_email"`
	Phone         *string   `json:"phone"`
	BirthDate     *string   `json:"birth_date"`
	Pronouns      *string   `json:"pronouns"`
	Locale        *string   `json:"locale"`
	Theme         *string   `json:"theme"`
	AvatarKey     *string   `json:"avatar_key"`
	Poles         *[]string `json:"poles"`
	SiteIDs       *[]string `json:"site_ids"`

	onboarding *bool // set by the onboarding commands only
}

// AdminOnly reports whether the patch touches fields a member cannot change on their own profile.
func (p Patch) AdminOnly() bool {
	return p.FirstName != nil || p.LastName != nil || p.Poles != nil || p.SiteIDs != nil
}

// ARN returns the resource identifier of a member.
func ARN(id string) arn.ARN { return arn.New("members", arn.Wildcard, "member", id) }

// Collection is the ARN covering every member.
var Collection = ARN(arn.Wildcard)

// SiteParents returns the site ARNs of the given site IDs.
func SiteParents(sites []string) []arn.ARN {
	out := make([]arn.ARN, 0, len(sites))
	for _, s := range sites {
		out = append(out, arn.Site(s))
	}
	return out
}

var phoneRe = regexp.MustCompile(`^\+?[0-9 ().-]{6,24}$`)

// fieldErrors accumulates validation failures.
type fieldErrors map[string]string

func (f fieldErrors) check(ok bool, field, tag string) {
	if !ok {
		f[field] = tag
	}
}

func (f fieldErrors) err() error { return problem.Invalid(f) }

func validName(s string) bool { s = strings.TrimSpace(s); return s != "" && len([]rune(s)) <= 64 }

func validEmail(s string) bool {
	if s == "" {
		return true
	}
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && len(s) <= 254
}

func validDate(s string) bool {
	if s == "" {
		return true
	}
	t, err := time.Parse(time.DateOnly, s)
	return err == nil && t.Year() >= 1900 && t.Before(time.Now())
}

// ValidPoles reports whether every pole is known.
func ValidPoles(ps []string) bool {
	unknown := func(p string) bool { return !slices.Contains(Poles, p) }
	return len(ps) <= len(Poles) && !slices.ContainsFunc(ps, unknown)
}

// ValidSites reports whether every site ID is well formed.
func ValidSites(ss []string) bool {
	return len(ss) <= 20 && !slices.ContainsFunc(ss, func(s string) bool { return !arn.ValidSlug(s) })
}

func (f fieldErrors) profile(personalEmail, phone, birth, pronouns, locale, display string) {
	f.check(validEmail(personalEmail), "personal_email", "email")
	f.check(phone == "" || phoneRe.MatchString(phone), "phone", "phone")
	f.check(validDate(birth), "birth_date", "date")
	f.check(len([]rune(pronouns)) <= 32, "pronouns", "max")
	f.check(locale == "" || locale == "fr" || locale == "en", "locale", "oneof")
	f.check(len([]rune(display)) <= 64, "display_name", "max")
}

// Validate checks an input (status existence is checked by the service).
func (in Input) Validate() error {
	f := fieldErrors{}
	f.check(validName(in.FirstName), "first_name", "required")
	f.check(validName(in.LastName), "last_name", "required")
	f.profile(in.PersonalEmail, in.Phone, in.BirthDate, in.Pronouns, in.Locale, in.DisplayName)
	f.check(ValidPoles(in.Poles), "poles", "oneof")
	f.check(ValidSites(in.SiteIDs), "site_ids", "site")
	return f.err()
}

func deref(p *string) string {
	if p == nil {
		return ""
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
	f.profile(deref(p.PersonalEmail), deref(p.Phone), deref(p.BirthDate), deref(p.Pronouns), deref(p.Locale), deref(p.DisplayName))
	f.check(p.Theme == nil || *p.Theme == "light" || *p.Theme == "dark", "theme", "oneof")
	f.check(len(deref(p.AvatarKey)) <= 256, "avatar_key", "max")
	if p.Poles != nil {
		f.check(ValidPoles(*p.Poles), "poles", "oneof")
	}
	if p.SiteIDs != nil {
		f.check(ValidSites(*p.SiteIDs), "site_ids", "site")
	}
	return f.err()
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// defaultName is the display name of a member whose names are unknown.
func defaultName(id string) string { return "Membre #" + shortID(id) }

// shortID returns the pseudonymous suffix used after erasure.
func shortID(id string) string {
	s := strings.ReplaceAll(id, "-", "")
	return s[:min(8, len(s))]
}
