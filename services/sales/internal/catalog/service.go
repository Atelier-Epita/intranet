// Package catalog implements the sales catalogue: categories with their attribute schemas,
// products (variants, bundles, task templates) and the assets attached to them. Catalogue
// documents are global (site "*"), versioned and soft deleted.
package catalog

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Resource types (ARN segments, event and audit names).
const (
	TypeCategory = "category"
	TypeProduct  = "product"
	TypeAsset    = "asset"
)

// Actions recorded in events and audit records.
const (
	actionCreate  = "create"
	actionUpdate  = "update"
	actionDelete  = "delete"
	actionRestore = "restore"
	actionPurge   = "purge"
)

var pastTense = map[string]string{
	actionCreate: "created", actionUpdate: "updated", actionDelete: "deleted", actionRestore: "restored", actionPurge: "purged",
}

// Service handles the catalogue.
type Service struct {
	Store *store.Store
	// PurgeDelay is the delay between a soft delete and the purge.
	PurgeDelay time.Duration
	Now        func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// ARN returns the identifier of a catalogue resource (global: site "*").
func ARN(typ, id string) arn.ARN { return arn.New(store.Service, arn.Wildcard, typ, id) }

// Collection returns the pattern covering every resource of a type, on which the global
// catalogue permissions are checked.
func Collection(typ string) arn.ARN { return arn.New(store.Service, arn.Wildcard, typ, arn.Wildcard) }

func unavailable(err error) error { return problem.Unavailable("sales store unavailable").Wrap(err) }

func notFound(typ string) error { return problem.NotFound(typ+"_not_found", typ+" not found") }

// write describes one versioned document write with its event payload.
type write struct {
	coll    *mongo.Collection
	typ     string
	id      string
	version int64
	doc     any
	action  string
	refs    map[string]string
}

// save stores w and enqueues sales.<type>.<past tense> with the audit record sales.<type>.<action>.
func (s *Service) save(ctx context.Context, ws ...write) error {
	err := s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		var eff store.Effects
		for _, w := range ws {
			if err := store.Put(ctx, w.coll, w.id, w.version, w.doc); err != nil {
				return eff, err
			}
			eff.Add(effects(ctx, w))
		}
		return eff, nil
	})
	return writeError(ws[0].typ, err)
}

func effects(ctx context.Context, w write) store.Effects {
	rec := store.Record(ctx, store.Service+"."+w.typ+"."+w.action, ARN(w.typ, w.id).String())
	for k, v := range w.refs {
		rec = rec.WithRef(k, v)
	}
	return store.Effects{
		Events: []store.Event{{Type: store.Service + "." + w.typ + "." + pastTense[w.action], Subject: w.id, Site: arn.Wildcard, Data: w.doc}},
		Audit:  []audit.Record{rec},
	}
}

func writeError(typ string, err error) error {
	var p *problem.Problem
	switch {
	case err == nil:
		return nil
	case errors.Is(err, store.ErrConflict):
		return problem.Conflict("concurrent_modification", typ+" was modified concurrently, retry")
	case errors.Is(err, store.ErrDuplicate):
		return problem.Conflict(typ+"_exists", "a "+typ+" with the same unique key already exists")
	case errors.As(err, &p):
		return p
	}
	return unavailable(err)
}

// load reads a document by ID; deleted documents are only returned with withDeleted.
func load[T any](ctx context.Context, c *mongo.Collection, typ, id string, withDeleted bool) (T, error) {
	var zero T
	if !ids.Valid(id) {
		return zero, notFound(typ)
	}
	f := store.ByID(id)
	if !withDeleted {
		f = append(f, bson.E{Key: "deleted_at", Value: nil})
	}
	v, found, err := store.Get[T](ctx, c, f)
	switch {
	case err != nil:
		return zero, unavailable(err)
	case !found:
		return zero, notFound(typ)
	}
	return v, nil
}

// deletedFilter selects live documents, or only deleted ones.
func deletedFilter(deleted bool) bson.D {
	if deleted {
		return bson.D{{Key: "deleted_at", Value: bson.D{{Key: "$ne", Value: nil}}}}
	}
	return bson.D{{Key: "deleted_at", Value: nil}}
}
