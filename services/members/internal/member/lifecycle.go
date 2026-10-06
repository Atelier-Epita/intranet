package member

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/provision"
)

var (
	errDeleted = problem.Conflict("member_deleted", "member is deleted")
	errErased  = problem.Conflict("member_erased", "member was erased")
)

func providerDown(err error) error {
	return problem.Unavailable("account provider unavailable").Wrap(err)
}

// Delete starts a departure: accounts are disabled and the member is purged after the delay.
// Membership terms are kept: removing the account does not remove the membership history.
func (s *Service) Delete(ctx context.Context, id string) (View, error) {
	m, err := s.Load(ctx, id)
	if err != nil {
		return View{}, err
	}
	if m.DeletedAt != nil {
		return View{}, errDeleted
	}
	if err := s.setAccounts(ctx, m, false); err != nil {
		return View{}, err
	}
	now := s.now()
	purge := now.Add(s.PurgeDelay)
	expected := m.Version
	m.DeletedAt, m.PurgeAt = &now, &purge
	if err := s.save(ctx, &m, expected, "delete", eventstore.Change{Type: EventDeleted, Data: DeletedData{PurgeAt: purge}}); err != nil {
		return View{}, err
	}
	return s.View(ctx, m, false)
}

// Restore cancels a departure before the purge.
func (s *Service) Restore(ctx context.Context, id string) (View, error) {
	m, err := s.Load(ctx, id)
	if err != nil {
		return View{}, err
	}
	switch {
	case m.ErasedAt != nil:
		return View{}, errErased
	case m.DeletedAt == nil:
		return View{}, problem.Conflict("member_not_deleted", "member is not deleted")
	}
	if err := s.setAccounts(ctx, m, true); err != nil {
		return View{}, err
	}
	expected := m.Version
	m.DeletedAt, m.PurgeAt = nil, nil
	if err := s.save(ctx, &m, expected, "restore", eventstore.Change{Type: EventRestored, Data: RestoredData{}}); err != nil {
		return View{}, err
	}
	return s.View(ctx, m, false)
}

// setAccounts suspends or reactivates the Workspace and Keycloak accounts.
func (s *Service) setAccounts(ctx context.Context, m Member, active bool) error {
	if m.WorkspaceEmail != "" {
		if err := s.Workspace.SetSuspended(ctx, m.WorkspaceEmail, !active); err != nil {
			return providerDown(err)
		}
	}
	if err := s.Directory.SetEnabled(ctx, m.ID, active); err != nil && !errors.Is(err, provision.ErrNotFound) {
		return providerDown(err)
	}
	return nil
}

// Erase destroys the member key and identifying data, leaving a pseudonymous stub so that
// references held by other services still resolve. The Workspace account is only suspended.
func (s *Service) Erase(ctx context.Context, id string, forced bool) (View, error) {
	m, err := s.Load(ctx, id)
	if err != nil {
		return View{}, err
	}
	if m.ErasedAt != nil {
		return View{}, errErased
	}
	if m.DeletedAt == nil && m.WorkspaceEmail != "" {
		if err := s.Workspace.SetSuspended(ctx, m.WorkspaceEmail, true); err != nil {
			return View{}, providerDown(err)
		}
	}
	if err := s.Directory.DeleteUser(ctx, id); err != nil {
		return View{}, providerDown(err)
	}
	if err := s.Keys.Shred(ctx, id); err != nil {
		return View{}, problem.Unavailable("keyring unavailable").Wrap(err)
	}
	now := s.now()
	deleted := m.DeletedAt
	if deleted == nil {
		deleted = &now
	}
	stub := Member{
		ID: m.ID, DisplayName: "Ancien membre #" + shortID(m.ID), Locale: "fr", Status: m.Status,
		CreatedAt: m.CreatedAt, DeletedAt: deleted, ErasedAt: &now,
	}
	if err := s.save(ctx, &stub, m.Version, "erase", eventstore.Change{Type: EventErased, Data: ErasedData{ErasedAt: now, Forced: forced}}); err != nil {
		return View{}, err
	}
	return s.View(ctx, stub, false)
}

// PurgeDue erases members whose purge delay has elapsed; it returns the number erased.
func (s *Service) PurgeDue(ctx context.Context) (int, error) {
	ctx = principal.WithContext(ctx, principal.Principal{ID: "members", Kind: principal.KindService})
	filter := bson.D{{Key: "purge_at", Value: bson.D{{Key: "$lte", Value: s.now()}}}, {Key: "erased_at", Value: nil}}
	cur, err := mongox.Primary(s.Store.Members).Find(ctx, filter,
		options.Find().SetProjection(bson.D{{Key: "_id", Value: 1}}).SetLimit(500))
	if err != nil {
		return 0, err
	}
	var due []struct {
		ID string `bson:"_id"`
	}
	if err := cur.All(ctx, &due); err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, d := range due {
		if _, err := s.Erase(ctx, d.ID, false); err != nil {
			errs = append(errs, err)
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}
