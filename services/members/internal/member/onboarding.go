package member

import (
	"context"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Onboarding is the form a member fills at first login, or again when an administrator asks.
type Onboarding struct {
	FirstName     string  `json:"first_name"`
	LastName      string  `json:"last_name"`
	PersonalEmail string  `json:"personal_email"`
	Phone         string  `json:"phone"`
	AvatarKey     *string `json:"avatar_key"`
	// Draft saves the profile but keeps the onboarding pending (a step remains).
	Draft bool `json:"draft"`
}

// RequestOnboarding makes the member fill the onboarding form the next time they open the intranet.
func (s *Service) RequestOnboarding(ctx context.Context, id string) (View, error) {
	required := true
	return s.Update(ctx, id, Patch{onboarding: &required})
}

// CompleteOnboarding saves the form of a member asked to fill it; names are only editable then.
func (s *Service) CompleteOnboarding(ctx context.Context, id string, in Onboarding) (View, error) {
	in.FirstName, in.LastName = strings.TrimSpace(in.FirstName), strings.TrimSpace(in.LastName)
	f := fieldErrors{}
	f.check(in.PersonalEmail != "", "personal_email", "required")
	f.check(in.Phone != "", "phone", "required")
	if err := f.err(); err != nil {
		return View{}, err
	}
	m, err := s.Load(ctx, id)
	if err != nil {
		return View{}, err
	}
	if !m.OnboardingRequired {
		return View{}, problem.Conflict("onboarding_not_required", "the onboarding form is already completed")
	}
	required := in.Draft
	p := Patch{FirstName: &in.FirstName, LastName: &in.LastName, PersonalEmail: &in.PersonalEmail, Phone: &in.Phone,
		AvatarKey: in.AvatarKey, onboarding: &required}
	// A generated display name follows the names; a chosen one is kept.
	if m.DisplayName == strings.TrimSpace(m.FirstName+" "+m.LastName) || m.DisplayName == defaultName(id) {
		if name := in.FirstName + " " + in.LastName; len([]rune(name)) <= 64 {
			p.DisplayName = &name
		}
	}
	return s.UpdateOwn(ctx, id, p) //nolint:forbidigo // own profile
}
