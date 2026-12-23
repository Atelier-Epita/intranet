// Package catalog implements the sales catalogue: the tree of categories with their attribute schemas,
// personalisation fields and option groups, products (variants, bundles, task templates) and the assets attached to them. Catalogue
// documents are global (site "*"), versioned and soft deleted.
package catalog

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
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
	actionArrange = "arrange"
)

var pastTense = map[string]string{
	actionCreate: "created", actionUpdate: "updated", actionDelete: "deleted", actionRestore: "restored", actionPurge: "purged",
	actionArrange: "updated",
}

// Service handles the catalogue.
type Service struct {
	Store *store.Store
	// PurgeDelay is the delay between a soft delete and the purge.
	PurgeDelay time.Duration
	Clock      clock.Func
}

// ARN returns the identifier of a catalogue resource (global: site "*").
func ARN(typ, id string) arn.ARN { return arn.New(store.Service, arn.Wildcard, typ, id) }

// Collection returns the pattern covering every resource of a type, on which the global
// catalogue permissions are checked.
func Collection(typ string) arn.ARN { return arn.New(store.Service, arn.Wildcard, typ, arn.Wildcard) }

func notFound(typ string) error { return problem.NotFound(typ+"_not_found", typ+" not found") }

// write describes one versioned document write; its event holds the document.
type write struct {
	coll    *mongo.Collection
	typ     string
	id      string
	version int64
	doc     any
	action  string
	// product is the product of an asset, referenced by the audit record.
	product string
}

// save stores w with the event sales.<type>.<past tense> and the audit record sales.<type>.<action>.
func (s *Service) save(ctx context.Context, w write) error {
	return s.Store.Write(ctx, w.typ, func(ctx context.Context) (docstore.Effects, error) {
		eff := s.effects(ctx, w.typ, w.id, w.action, w.doc)
		if w.product != "" {
			eff.Audit[0] = eff.Audit[0].WithRef(TypeProduct, ARN(TypeProduct, w.product).String())
		}
		return eff, store.Put(ctx, w.coll, w.id, w.version, w.doc)
	})
}

func (s *Service) effects(ctx context.Context, typ, id, action string, data any) docstore.Effects {
	return s.Store.Effect(ctx, docstore.Event{Type: store.Service + "." + typ + "." + pastTense[action], Subject: id, Site: arn.Wildcard, Data: data},
		store.Service+"."+typ+"."+action, ARN(typ, id).String())
}

// load reads a live document by ID.
func load[T any](ctx context.Context, c *mongo.Collection, typ, id string) (T, error) {
	return find[T](ctx, c, typ, id, mongox.NotDeleted(mongox.ByID(id)))
}

// loadDeleted reads a soft-deleted document by ID.
func loadDeleted[T any](ctx context.Context, c *mongo.Collection, typ, id string) (T, error) {
	return find[T](ctx, c, typ, id, append(mongox.ByID(id), store.Deleted(true)...))
}

func find[T any](ctx context.Context, c *mongo.Collection, typ, id string, filter bson.D) (T, error) {
	if !ids.Valid(id) {
		var zero T
		return zero, notFound(typ)
	}
	return store.Load[T](ctx, c, filter, notFound(typ))
}
