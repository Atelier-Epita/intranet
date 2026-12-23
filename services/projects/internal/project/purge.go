package project

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

// MaxPurgeBatch bounds the projects purged by one job run.
const MaxPurgeBatch = 100

// PurgeDue removes the projects deleted before their purge date: their project roles in authz,
// then their state and sub-resources (the event log is kept). Projects whose roles cannot be
// deleted yet are retried on the next run.
func (s *Service) PurgeDue(ctx context.Context) (int, error) {
	due, err := mongox.Find[Project](ctx, s.Store.Projects,
		bson.D{{Key: "purge_at", Value: bson.D{{Key: "$lte", Value: s.Clock.Now()}}}})
	if err != nil {
		return 0, unavailable(err)
	}
	n := 0
	for _, p := range due[:min(len(due), MaxPurgeBatch)] {
		if err := s.deleteRoles(ctx, p); err != nil {
			s.Log.WarnContext(ctx, "project roles not deleted, purge postponed", "project", p.ID, "err", err)
			continue
		}
		rec := s.Store.Record(ctx, "projects.project.purge", p.ARN().String())
		err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
			byProject := bson.D{{Key: "project_id", Value: p.ID}}
			for _, c := range []*mongo.Collection{s.Store.Needs, s.Store.Products, s.Store.Costs, s.Store.Memberships, s.Store.Roles,
				s.Store.Items, s.Store.Tasks, s.Store.ItemEvents, s.Store.Designs} {
				if _, err := c.DeleteMany(ctx, byProject); err != nil {
					return err
				}
			}
			if _, err := s.Store.Production.DeleteOne(ctx, mongox.ByID(p.ID)); err != nil {
				return err
			}
			_, err := s.Store.Projects.DeleteOne(ctx, bson.D{{Key: "_id", Value: p.ID}, {Key: "version", Value: p.Version}})
			return err
		})
		if err != nil {
			return n, unavailable(err)
		}
		n++
	}
	return n, nil
}

// deleteRoles deletes every known project role of p in authz (already deleted roles are fine).
func (s *Service) deleteRoles(ctx context.Context, p Project) error {
	roles, err := mongox.Find[RoleMapping](ctx, s.Store.Roles, bson.D{{Key: "project_id", Value: p.ID}, {Key: "deleted", Value: bson.D{{Key: "$ne", Value: true}}}})
	if err != nil {
		return err
	}
	for _, r := range roles {
		if err := s.Roles.DeleteProjectRole(ctx, p.SiteID, p.ID, r.ID); err != nil && !errors.Is(err, svcclient.ErrNotFound) {
			return err
		}
	}
	return nil
}
