// Package work implements the project sub-resources: needs, products to make and manual cost
// entries (plain CRUD documents written with their audit records in one transaction).
package work

import (
	"context"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// Sub-resource types (ARN segments and audit actions).
const (
	TypeNeed    = "need"
	TypeProduct = "product"
	TypeCost    = "cost"
)

// Inventory reads the inventory consumption of a project with the caller principal.
type Inventory interface {
	ProjectCosts(ctx context.Context, projectID string) (clients.Costs, error)
}

// Service handles needs, products and cost entries.
type Service struct {
	Store     *store.Store
	Inventory Inventory
	Log       *slog.Logger
	Now       func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func unavailable(err error) error { return problem.Unavailable("project store unavailable").Wrap(err) }

func (s *Service) coll(typ string) *mongo.Collection {
	switch typ {
	case TypeNeed:
		return s.Store.Needs
	case TypeProduct:
		return s.Store.Products
	}
	return s.Store.Costs
}

func notFound(typ string) error { return problem.NotFound(typ+"_not_found", typ+" not found") }

func scoped(p project.Project, id string) bson.D {
	return bson.D{{Key: "_id", Value: id}, {Key: "project_id", Value: p.ID}}
}

// get loads a sub-resource of p.
func get[T any](ctx context.Context, s *Service, typ string, p project.Project, id string) (T, error) {
	var zero T
	if !ids.Valid(id) {
		return zero, notFound(typ)
	}
	v, found, err := store.Get[T](ctx, s.coll(typ), scoped(p, id))
	switch {
	case err != nil:
		return v, unavailable(err)
	case !found:
		return v, notFound(typ)
	}
	return v, nil
}

// list returns a page of sub-resources of p matching extra filters.
func list[T any](ctx context.Context, s *Service, typ string, p project.Project, extra bson.D, after string, limit int) ([]T, error) {
	f := append(bson.D{{Key: "project_id", Value: p.ID}}, extra...)
	out, err := store.Page[T](ctx, s.coll(typ), f, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

// write runs fn in a transaction with the audit record of action on the sub-resource id.
func (s *Service) write(ctx context.Context, typ, action string, p project.Project, id string, fn func(ctx context.Context, c *mongo.Collection) error) error {
	rec := audit.New(ctx, store.Service, "projects."+typ+"."+action, p.SubARN(typ, id).String(), audit.Success).
		WithRef("project", p.ARN().String())
	err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error { return fn(ctx, s.coll(typ)) })
	if err != nil {
		if problem.From(err).Status == 404 {
			return err
		}
		return unavailable(err)
	}
	return nil
}

func insert(doc any) func(context.Context, *mongo.Collection) error {
	return func(ctx context.Context, c *mongo.Collection) error {
		_, err := c.InsertOne(ctx, doc)
		return err
	}
}

func replace(typ string, p project.Project, id string, doc any) func(context.Context, *mongo.Collection) error {
	return func(ctx context.Context, c *mongo.Collection) error {
		res, err := c.ReplaceOne(ctx, scoped(p, id), doc)
		if err == nil && res.MatchedCount == 0 {
			return notFound(typ)
		}
		return err
	}
}

// Delete removes a sub-resource of p.
func (s *Service) Delete(ctx context.Context, typ string, p project.Project, id string) error {
	if !ids.Valid(id) {
		return notFound(typ)
	}
	return s.write(ctx, typ, "delete", p, id, func(ctx context.Context, c *mongo.Collection) error {
		res, err := c.DeleteOne(ctx, scoped(p, id))
		if err == nil && res.DeletedCount == 0 {
			return notFound(typ)
		}
		return err
	})
}
