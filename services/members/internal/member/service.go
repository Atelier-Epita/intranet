package member

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
	"github.com/Atelier-Epita/intranet/services/members/internal/provision"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

// Service handles member commands and queries.
type Service struct {
	Store      *store.Store
	Keys       *cryptox.Keyring
	Workspace  provision.Workspace
	Directory  provision.Directory
	Membership *membership.Service
	Domain     string
	PurgeDelay time.Duration
	// ProvisioningTTL is how long a failed creation waits for a retry.
	ProvisioningTTL time.Duration
	DefaultStatus   string
	Log             *slog.Logger
	Now             clock.Func
}

// ErrNotFound is returned for unknown members.
var ErrNotFound = problem.NotFound("member_not_found", "member not found")

// unavailable maps a store failure to a 503.
func unavailable(err error) error {
	if err == nil {
		return nil
	}
	return problem.Unavailable("member store unavailable").Wrap(err)
}

// Load returns the member state or a not found problem.
func (s *Service) Load(ctx context.Context, id string) (Member, error) {
	m, found, err := mongox.Get[Member](ctx, s.Store.Members, mongox.ByID(id))
	switch {
	case err != nil:
		return m, unavailable(err)
	case !found:
		return m, ErrNotFound
	}
	return m, nil
}

// save commits events and the new state; m.Version is updated.
func (s *Service) save(ctx context.Context, m *Member, expected int64, action string, changes ...eventstore.Change) error {
	m.UpdatedAt = s.Now.Now()
	m.SearchTerms = searchTerms(m)
	m.Poles, m.SiteIDs = nonNil(m.Poles), nonNil(m.SiteIDs)
	site := ""
	if len(m.SiteIDs) == 1 {
		site = m.SiteIDs[0]
	}
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: "member", AggregateID: m.ID, Site: site, ExpectedVersion: expected, Changes: changes,
		State: m, StateColl: s.Store.Members,
		Audit: []audit.Record{s.Store.Record(ctx, "members.member."+action, ARN(m.ID).String())},
	})
	if errors.Is(err, eventstore.ErrConcurrency) {
		return problem.Conflict("concurrent_modification", "member was modified concurrently, retry")
	}
	if err != nil {
		return unavailable(err)
	}
	m.Version = v
	return nil
}

// ViewOf converts a state document, without its private fields. Commands always return it: a write
// permission does not allow reading private data.
func ViewOf(m Member) View {
	return View{
		ID: m.ID, FirstName: m.FirstName, LastName: m.LastName, DisplayName: m.DisplayName,
		WorkspaceEmail: m.WorkspaceEmail, Pronouns: m.Pronouns, Locale: m.Locale, Poles: nonNil(m.Poles),
		SiteIDs: nonNil(m.SiteIDs), Status: m.Status, AvatarKey: m.AvatarKey, CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt, DeletedAt: m.DeletedAt, PurgeAt: m.PurgeAt, Erased: m.ErasedAt != nil,
		OnboardingRequired: m.OnboardingRequired,
	}
}

// PrivateView is ViewOf with the decrypted private fields. Callers must have checked that the reader
// is the member, or holds (audited) members.member.read_private or members.member.export.
func (s *Service) PrivateView(ctx context.Context, m Member) (View, error) {
	v := ViewOf(m)
	if m.ErasedAt != nil {
		return v, nil
	}
	p, err := s.open(ctx, m.ID, PII{PersonalEmail: m.PersonalEmail, Phone: m.Phone, BirthDate: m.BirthDate})
	if errors.Is(err, cryptox.ErrShredded) {
		return v, nil
	}
	if err != nil {
		return v, problem.Internal(err)
	}
	v.Theme = m.Theme
	v.Private = &Private{PersonalEmail: p.PersonalEmail, Phone: p.Phone, BirthDate: p.BirthDate}
	return v, nil
}

// AuditRead records a sensitive read (private data, exports).
func (s *Service) AuditRead(ctx context.Context, action, resource string) error {
	eff := docstore.Effects{Audit: []audit.Record{s.Store.Record(ctx, action, resource)}}
	if err := s.Store.Enqueue(ctx, eff); err != nil {
		return problem.Unavailable("audit unavailable").Wrap(err)
	}
	return nil
}

func (s *Service) checkStatus(ctx context.Context, status string) error {
	ok, err := s.Membership.StatusExists(ctx, status)
	if err != nil {
		return problem.Unavailable("status store unavailable").Wrap(err)
	}
	if !ok {
		return problem.Validation(map[string]string{"status": "unknown"})
	}
	return nil
}

// ensureTerm opens the current membership term; failures are retried by the renewal job.
func (s *Service) ensureTerm(ctx context.Context, m Member) {
	if err := s.Membership.EnsureCurrentTerm(ctx, m.ID, m.Status); err != nil {
		s.Log.WarnContext(ctx, "membership term not opened", "member", m.ID, "err", err)
	}
}
