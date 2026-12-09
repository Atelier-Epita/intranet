package project

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// ParticipantPermissions are the grants of the default Participant role.
var ParticipantPermissions = []string{
	"projects.project.read", "projects.file.read", "projects.file.write",
	"events.event.create", "inventory.issue.report", "finance.purchase.request",
	"sales.item.read", "sales.item.update_task", "sales.item.report_failure", "sales.item.print",
}

// ManagerPermissions returns the grants of the default manager role: every project permission.
func ManagerPermissions() []string {
	var out []string
	for _, p := range catalog.All() {
		if p.Scope == catalog.Project {
			out = append(out, p.Name)
		}
	}
	return out
}

// Provisioning retry bounds.
const (
	retryBase = 30 * time.Second
	retryMax  = time.Hour
	// MaxProvisionBatch bounds the projects provisioned by one job run.
	MaxProvisionBatch = 100
)

// backoff returns the delay before attempt n+1.
func backoff(attempts int) time.Duration {
	d := retryBase
	for i := 1; i < attempts && d < retryMax; i++ {
		d *= 2
	}
	return min(d, retryMax)
}

func grants(p Project, perms []string) []clients.Grant {
	out := make([]clients.Grant, len(perms))
	for i, perm := range perms {
		out[i] = clients.Grant{Permission: perm, Resource: p.GrantPattern()}
	}
	return out
}

// RoleMapping maps a role to its project (project_id empty for global roles).
type RoleMapping struct {
	ID        string `bson:"_id"`
	ProjectID string `bson:"project_id"`
	Name      string `bson:"name,omitempty"`
	Deleted   bool   `bson:"deleted,omitempty"`
}

// remember upserts a role mapping.
func (s *Service) remember(ctx context.Context, m RoleMapping) error {
	_, err := s.Store.Roles.ReplaceOne(ctx, store.ByID(m.ID), m, options.Replace().SetUpsert(true))
	return err
}

// ensureRoles creates the missing default roles of p (reusing roles with the same names) and
// assigns the owner to the manager role. Every step is idempotent.
func (s *Service) ensureRoles(ctx context.Context, p Project) (Roles, error) {
	existing, err := s.Roles.ProjectRoles(ctx, p.SiteID, p.ID)
	if err != nil {
		return Roles{}, err
	}
	byName := map[string]string{}
	for _, r := range existing {
		byName[r.Name] = r.ID
	}
	defaults := []struct {
		name, desc string
		perms      []string
	}{
		{RoleManager, "Toutes les permissions du projet", ManagerPermissions()},
		{RoleParticipant, "Lecture, fichiers, besoins et produits du projet", ParticipantPermissions},
	}
	for _, d := range defaults {
		if byName[d.name] != "" {
			continue
		}
		r, err := s.Roles.CreateProjectRole(ctx, p.SiteID, p.ID, clients.RoleInput{Name: d.name, Description: d.desc, Grants: grants(p, d.perms)})
		if err != nil {
			return Roles{}, err
		}
		byName[d.name] = r.ID
	}
	for _, d := range defaults {
		if err := s.remember(ctx, RoleMapping{ID: byName[d.name], ProjectID: p.ID, Name: d.name}); err != nil {
			return Roles{}, unavailable(err)
		}
	}
	if !p.OwnerErased {
		if err := s.Roles.AssignProjectRole(ctx, p.SiteID, p.ID, byName[RoleManager], []string{p.OwnerID}); err != nil {
			return Roles{}, err
		}
	}
	return Roles{State: RolesReady, ManagerID: byName[RoleManager], ParticipantID: byName[RoleParticipant],
		Attempts: p.Roles.Attempts + 1}, nil
}

// Provision creates the default roles of a pending project now. Failures are recorded on the
// project (next attempt scheduled with a backoff) and returned.
func (s *Service) Provision(ctx context.Context, id string) (Project, error) {
	p, err := s.Load(ctx, id)
	if err != nil || p.Roles.State == RolesReady {
		return p, err
	}
	roles, perr := s.ensureRoles(ctx, p)
	if perr == nil {
		return s.mutate(ctx, id, func(p *Project) (string, []eventstore.Change, error) {
			p.Roles = roles
			return "provision", []eventstore.Change{{Type: EventUpdated, Data: UpdatedData{
				ProjectID: p.ID, Fields: []string{"roles"}, Name: p.Name, CustomerID: p.CustomerID, Tags: p.Tags, Roles: &roles,
			}}}, nil
		})
	}
	s.Log.WarnContext(ctx, "project roles provisioning failed", "project", id, "err", perr)
	for range 5 {
		p, err = s.Load(ctx, id)
		if err != nil {
			return p, err
		}
		expected := p.Version
		next := s.now().Add(backoff(p.Roles.Attempts + 1))
		p.Roles.Attempts++
		p.Roles.LastError = failure(perr)
		p.Roles.NextAttemptAt = &next
		err = s.saveOutcome(ctx, &p, expected, "provision", audit.Failure)
		if !errors.Is(err, errConcurrent) {
			break
		}
	}
	if err != nil {
		return p, err
	}
	return p, problem.Unavailable("project roles could not be created, retry later").Wrap(perr)
}

// ProvisionDue retries the pending projects whose next attempt is due; it returns the number of
// projects provisioned.
func (s *Service) ProvisionDue(ctx context.Context) (int, error) {
	due, err := store.Find[Project](ctx, s.Store.Projects, bson.D{
		{Key: "roles.state", Value: RolesPending}, {Key: "deleted_at", Value: nil},
		{Key: "roles.next_attempt_at", Value: bson.D{{Key: "$lte", Value: s.now()}}},
	}, options.Find().SetSort(bson.D{{Key: "roles.next_attempt_at", Value: 1}}).SetLimit(MaxProvisionBatch))
	if err != nil {
		return 0, unavailable(err)
	}
	n := 0
	for _, p := range due {
		if _, err := s.Provision(ctx, p.ID); err == nil {
			n++
		}
	}
	return n, nil
}

// failure returns a short, non-personal description of a provisioning error.
func failure(err error) string {
	switch {
	case errors.Is(err, clients.ErrForbidden):
		return "authz_forbidden"
	case errors.Is(err, clients.ErrNotFound):
		return "authz_not_found"
	}
	return problem.From(err).Code
}
