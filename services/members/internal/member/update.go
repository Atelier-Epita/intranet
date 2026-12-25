package member

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/provision"
)

// Update applies a profile patch. The result has no private field, see UpdateOwn.
func (s *Service) Update(ctx context.Context, id string, p Patch) (View, error) {
	m, err := s.update(ctx, id, p)
	if err != nil {
		return View{}, err
	}
	return ViewOf(m), nil
}

// UpdateOwn is Update for members patching their own profile: the result has their private fields.
func (s *Service) UpdateOwn(ctx context.Context, id string, p Patch) (View, error) {
	m, err := s.update(ctx, id, p)
	if err != nil {
		return View{}, err
	}
	return s.PrivateView(ctx, m) //nolint:forbidigo // own profile
}

func (s *Service) update(ctx context.Context, id string, p Patch) (Member, error) {
	if err := p.Validate(); err != nil {
		return Member{}, err
	}
	m, err := s.Load(ctx, id)
	if err != nil {
		return Member{}, err
	}
	if m.DeletedAt != nil {
		return Member{}, errDeleted
	}
	d := UpdatedData{}
	var clear PII
	str := func(field string, in *string, cur *string, pii *string) {
		if in == nil || *in == *cur {
			return
		}
		d.Fields = append(d.Fields, field)
		*cur = *in
		if pii != nil {
			*pii = *in
		}
	}
	str("first_name", p.FirstName, &m.FirstName, &clear.FirstName)
	str("last_name", p.LastName, &m.LastName, &clear.LastName)
	str("display_name", p.DisplayName, &m.DisplayName, &clear.DisplayName)
	str("pronouns", p.Pronouns, &m.Pronouns, &clear.Pronouns)
	str("locale", p.Locale, &m.Locale, &d.Locale)
	str("theme", p.Theme, &m.Theme, &d.Theme)
	str("avatar_key", p.AvatarKey, &m.AvatarKey, &d.AvatarKey)
	private, err := s.open(ctx, m.ID, PII{PersonalEmail: m.PersonalEmail, Phone: m.Phone, BirthDate: m.BirthDate})
	if err != nil {
		return Member{}, problem.Internal(err)
	}
	str("personal_email", p.PersonalEmail, &private.PersonalEmail, &clear.PersonalEmail)
	str("phone", p.Phone, &private.Phone, &clear.Phone)
	str("birth_date", p.BirthDate, &private.BirthDate, &clear.BirthDate)
	if p.Poles != nil && !slices.Equal(*p.Poles, m.Poles) {
		d.Fields, m.Poles, d.Poles = append(d.Fields, "poles"), nonNil(*p.Poles), nonNil(*p.Poles)
	}
	if p.SiteIDs != nil && !slices.Equal(*p.SiteIDs, m.SiteIDs) {
		d.Fields, m.SiteIDs, d.SiteIDs = append(d.Fields, "site_ids"), nonNil(*p.SiteIDs), nonNil(*p.SiteIDs)
	}
	if p.onboarding != nil && *p.onboarding != m.OnboardingRequired {
		d.Fields, m.OnboardingRequired = append(d.Fields, "onboarding_required"), *p.onboarding
	}
	if len(d.Fields) == 0 {
		return m, nil
	}
	if d.PII, err = s.seal(ctx, m.ID, clear); err != nil {
		return Member{}, problem.Internal(err)
	}
	sealed, err := s.seal(ctx, m.ID, private)
	if err != nil {
		return Member{}, problem.Internal(err)
	}
	m.PersonalEmail, m.Phone, m.BirthDate = sealed.PersonalEmail, sealed.Phone, sealed.BirthDate
	if err := s.save(ctx, &m, m.Version, "update", eventstore.Change{Type: EventUpdated, Data: d}); err != nil {
		return Member{}, err
	}
	return m, nil
}

// ChangeStatus sets the membership status of a member.
func (s *Service) ChangeStatus(ctx context.Context, id, status string) (View, error) {
	if err := s.checkStatus(ctx, status); err != nil {
		return View{}, err
	}
	m, err := s.Load(ctx, id)
	if err != nil {
		return View{}, err
	}
	if m.ErasedAt != nil {
		return View{}, errErased
	}
	if m.Status != status {
		from := m.Status
		m.Status = status
		if err := s.save(ctx, &m, m.Version, "status_change",
			eventstore.Change{Type: EventStatusChanged, Data: StatusChangedData{From: from, To: status}}); err != nil {
			return View{}, err
		}
	}
	return ViewOf(m), nil
}

// EnsureSelf returns the member of the given user, creating a minimal profile at first login.
func (s *Service) EnsureSelf(ctx context.Context, id string) (Member, error) {
	m, err := s.Load(ctx, id)
	if !errors.Is(err, ErrNotFound) {
		return m, err
	}
	u, err := s.Directory.GetUser(ctx, id)
	if err != nil && !errors.Is(err, provision.ErrNotFound) {
		return m, providerDown(err)
	}
	return s.createAtLogin(ctx, id, u)
}

// EnsureFromLogin creates the missing profile of a user who logged in. Unlike EnsureSelf it skips
// users without a Keycloak account: login events may be replayed after the account was deleted.
func (s *Service) EnsureFromLogin(ctx context.Context, id string) error {
	_, err := s.Load(ctx, id)
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	u, err := s.Directory.GetUser(ctx, id)
	if errors.Is(err, provision.ErrNotFound) {
		return nil
	}
	if err != nil {
		return providerDown(err)
	}
	_, err = s.createAtLogin(ctx, id, u)
	return err
}

// createAtLogin creates a first login profile, tolerating a concurrent creation.
func (s *Service) createAtLogin(ctx context.Context, id string, u provision.User) (Member, error) {
	m, err := s.createFromDirectory(ctx, id, u, "first_login")
	var p *problem.Problem
	if errors.As(err, &p) && p.Code == "concurrent_modification" {
		return s.Load(ctx, id)
	}
	return m, err
}

// Sync creates or refreshes a member from its Keycloak account.
func (s *Service) Sync(ctx context.Context, id string) (View, error) {
	u, err := s.Directory.GetUser(ctx, id)
	if errors.Is(err, provision.ErrNotFound) {
		return View{}, problem.NotFound("account_not_found", "no Keycloak account with this ID")
	}
	if err != nil {
		return View{}, providerDown(err)
	}
	_, err = s.Load(ctx, id)
	if errors.Is(err, ErrNotFound) {
		m, err := s.createFromDirectory(ctx, id, u, "sync")
		if err != nil {
			return View{}, err
		}
		return ViewOf(m), nil
	}
	if err != nil {
		return View{}, err
	}
	return s.Update(ctx, id, Patch{FirstName: nonEmpty(u.FirstName), LastName: nonEmpty(u.LastName)})
}

func nonEmpty(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

func (s *Service) createFromDirectory(ctx context.Context, id string, u provision.User, source string) (Member, error) {
	pii := PII{FirstName: u.FirstName, LastName: u.LastName, DisplayName: strings.TrimSpace(u.FirstName + " " + u.LastName)}
	if strings.HasSuffix(u.Email, "@"+s.Domain) {
		pii.WorkspaceEmail = u.Email
	}
	if pii.DisplayName == "" {
		pii.DisplayName = defaultName(id)
	}
	return s.createMember(ctx, id, pii, CreatedData{Locale: "fr", Status: s.DefaultStatus, Source: source})
}
