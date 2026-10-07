package project

import (
	"context"
	"errors"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// Membership mirrors one authz assignment of a project role to a user.
type Membership struct {
	ID        string    `bson:"_id"`
	ProjectID string    `bson:"project_id"`
	RoleID    string    `bson:"role_id"`
	UserID    string    `bson:"user_id"`
	Active    bool      `bson:"active"`
	UpdatedAt time.Time `bson:"updated_at"`
}

// RoleEvent is an authz role change.
type RoleEvent struct {
	ID        string
	Name      string
	Scope     string
	ProjectID string
	Deleted   bool
}

// Assignment is an authz assignment change.
type Assignment struct {
	ID          string
	RoleID      string
	SubjectKind string
	SubjectID   string
	Active      bool
}

// RoleChanged records the project of a role; deleting a role ends its memberships.
func (s *Service) RoleChanged(ctx context.Context, r RoleEvent) error {
	if r.Scope != "project" || r.ProjectID == "" {
		return unavailableIf(s.remember(ctx, RoleMapping{ID: r.ID}))
	}
	if err := s.remember(ctx, RoleMapping{ID: r.ID, ProjectID: r.ProjectID, Name: r.Name, Deleted: r.Deleted}); err != nil {
		return unavailable(err)
	}
	if !r.Deleted {
		return nil
	}
	if _, err := s.Store.Memberships.UpdateMany(ctx, bson.D{{Key: "role_id", Value: r.ID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "active", Value: false}, {Key: "updated_at", Value: s.now()}}}}); err != nil {
		return unavailable(err)
	}
	return s.SyncMembers(ctx, r.ProjectID)
}

// roleProject returns the project of a role ("" for global or unknown roles), asking authz once
// for roles not seen yet.
func (s *Service) roleProject(ctx context.Context, roleID string) (string, error) {
	m, found, err := store.Get[RoleMapping](ctx, s.Store.Roles, store.ByID(roleID))
	if err != nil {
		return "", unavailable(err)
	}
	if found {
		return m.ProjectID, nil
	}
	r, err := s.Roles.Role(ctx, roleID)
	switch {
	case errors.Is(err, clients.ErrNotFound):
		return "", nil
	case err != nil:
		return "", err
	}
	m = RoleMapping{ID: r.ID, Name: r.Name}
	if r.Scope == "project" {
		m.ProjectID = r.ProjectID
	}
	return m.ProjectID, unavailableIf(s.remember(ctx, m))
}

// AssignmentChanged mirrors a user assignment of a project role and syncs the member list.
func (s *Service) AssignmentChanged(ctx context.Context, a Assignment) error {
	if a.SubjectKind != "user" || a.SubjectID == "" || a.RoleID == "" {
		return nil
	}
	pid, err := s.roleProject(ctx, a.RoleID)
	if err != nil || pid == "" {
		return err
	}
	m := Membership{ID: a.ID, ProjectID: pid, RoleID: a.RoleID, UserID: a.SubjectID, Active: a.Active, UpdatedAt: s.now()}
	if _, err := s.Store.Memberships.ReplaceOne(ctx, store.ByID(a.ID), m, options.Replace().SetUpsert(true)); err != nil {
		return unavailable(err)
	}
	return s.SyncMembers(ctx, pid)
}

// SyncMembers recomputes member_ids (owner + active role holders) and publishes the differences.
func (s *Service) SyncMembers(ctx context.Context, projectID string) error {
	var holders []string
	if err := s.Store.Memberships.Distinct(ctx, "user_id",
		bson.D{{Key: "project_id", Value: projectID}, {Key: "active", Value: true}}).Decode(&holders); err != nil {
		return unavailable(err)
	}
	_, err := s.mutate(ctx, projectID, func(p *Project) (string, []eventstore.Change, error) {
		changes := applyMembers(p, holders)
		if len(changes) == 0 {
			return "", nil, nil
		}
		return "member_sync", changes, nil
	})
	if errors.Is(err, errNotFound) {
		return nil
	}
	return err
}

// applyMembers sets the member list of p to its owner plus holders and returns the events.
func applyMembers(p *Project, holders []string) []eventstore.Change {
	want := []string{}
	if !p.OwnerErased {
		want = append(want, p.OwnerID)
	}
	sorted := slices.Clone(holders)
	slices.Sort(sorted)
	for _, u := range sorted {
		if !slices.Contains(want, u) {
			want = append(want, u)
		}
	}
	var changes []eventstore.Change
	for _, u := range want {
		if !slices.Contains(p.MemberIDs, u) {
			changes = append(changes, eventstore.Change{Type: EventMemberAdded, Data: MemberData{ProjectID: p.ID, SiteID: p.SiteID, UserID: u}})
		}
	}
	for _, u := range p.MemberIDs {
		if !slices.Contains(want, u) {
			changes = append(changes, eventstore.Change{Type: EventMemberRemoved, Data: MemberData{ProjectID: p.ID, SiteID: p.SiteID, UserID: u}})
		}
	}
	p.MemberIDs = want
	return changes
}

// EraseMember removes an erased member from every project (authz already removed the
// assignments); owned projects are kept and flagged owner_erased.
func (s *Service) EraseMember(ctx context.Context, uid string) error {
	if _, err := s.Store.Memberships.UpdateMany(ctx, bson.D{{Key: "user_id", Value: uid}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "active", Value: false}, {Key: "updated_at", Value: s.now()}}}}); err != nil {
		return unavailable(err)
	}
	found, err := store.Find[Project](ctx, s.Store.Projects, bson.D{{Key: "deleted_at", Value: nil}, {Key: "$or", Value: bson.A{
		bson.D{{Key: "member_ids", Value: uid}}, bson.D{{Key: "owner_id", Value: uid}, {Key: "owner_erased", Value: bson.D{{Key: "$ne", Value: true}}}},
	}}}, options.Find().SetProjection(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return unavailable(err)
	}
	for _, f := range found {
		_, err := s.mutate(ctx, f.ID, func(p *Project) (string, []eventstore.Change, error) {
			var changes []eventstore.Change
			if p.OwnerID == uid && !p.OwnerErased {
				p.OwnerErased = true
				changes = append(changes, eventstore.Change{Type: EventUpdated, Data: UpdatedData{
					ProjectID: p.ID, Fields: []string{"owner_erased"}, Name: p.Name, CustomerID: p.CustomerID, Tags: p.Tags,
				}})
			}
			members := slices.DeleteFunc(slices.Clone(p.MemberIDs), func(m string) bool { return m == uid || m == p.OwnerID })
			changes = append(changes, applyMembers(p, members)...)
			if len(changes) == 0 {
				return "", nil, nil
			}
			return "erase_member", changes, nil
		})
		if err != nil && !errors.Is(err, errNotFound) {
			return err
		}
	}
	return nil
}

func unavailableIf(err error) error {
	if err != nil {
		return unavailable(err)
	}
	return nil
}
