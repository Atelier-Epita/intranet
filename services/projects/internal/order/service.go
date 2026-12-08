package order

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// Service handles the production tracking of orders.
type Service struct {
	Store *store.Store
	Now   func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func unavailable(err error) error { return problem.Unavailable("project store unavailable").Wrap(err) }

func notFound(typ string) error { return problem.NotFound(typ+"_not_found", typ+" not found") }

// fail keeps problem errors raised inside a transaction and hides the others.
func fail(err error) error {
	var p *problem.Problem
	if err == nil || errors.As(err, &p) {
		return err
	}
	return unavailable(err)
}

func record(ctx context.Context, typ, action string, p project.Project, id string) audit.Record {
	return store.Record(ctx, "projects."+typ+"."+action, p.SubARN(typ, id).String()).
		WithRef("project", p.ARN().String())
}

// tx runs fn in a transaction with the audit records.
func (s *Service) tx(ctx context.Context, recs []audit.Record, fn func(ctx context.Context) error) error {
	return fail(s.Store.Tx(ctx, recs, fn))
}

// get loads a document of p from c.
func get[T any](ctx context.Context, c *mongo.Collection, typ string, p project.Project, id string) (T, error) {
	var zero T
	if !ids.Valid(id) {
		return zero, notFound(typ)
	}
	v, found, err := store.Get[T](ctx, c, scoped(p, id))
	switch {
	case err != nil:
		return v, unavailable(err)
	case !found:
		return v, notFound(typ)
	}
	return v, nil
}
