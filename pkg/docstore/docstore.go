// Package docstore is the base of the service stores: MongoDB transactions committing the domain
// events and audit records of a write together with its data.
package docstore

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

// Store is embedded by the service stores next to their collections.
type Store struct {
	Client  *mongo.Client
	DB      *mongo.Database
	service string
	outbox  *outbox.Outbox
}

// New returns the store of a service, whose name is used in events and audit records.
func New(client *mongo.Client, db *mongo.Database, service string) *Store {
	return &Store{Client: client, DB: db, service: service, outbox: outbox.New(db)}
}

// Event is a domain event to publish; Type is "<service>.<aggregate>.<event>".
type Event struct {
	Type    string
	Subject string
	Site    string
	Data    any
}

// Effects are the events and audit records committed with a transaction.
type Effects struct {
	Events []Event
	Audit  []audit.Record
}

// Add appends the effects of o.
func (e *Effects) Add(o Effects) {
	e.Events = append(e.Events, o.Events...)
	e.Audit = append(e.Audit, o.Audit...)
}

// Record returns the audit record of a successful action by the principal in ctx.
func (s *Store) Record(ctx context.Context, action, resource string) audit.Record {
	return audit.New(ctx, s.service, action, resource, audit.Success)
}

// Tx runs fn in a transaction (retried on transient errors) that also enqueues recs.
func (s *Store) Tx(ctx context.Context, recs []audit.Record, fn func(ctx context.Context) error) error {
	return s.TxEffects(ctx, func(ctx context.Context) (Effects, error) { return Effects{Audit: recs}, fn(ctx) })
}

// TxEffects is Tx for writes computing their effects within the transaction.
func (s *Store) TxEffects(ctx context.Context, fn func(ctx context.Context) (Effects, error)) error {
	return mongox.WithTransaction(ctx, s.Client, func(ctx context.Context) error {
		eff, err := fn(ctx)
		if err != nil {
			return err
		}
		return s.Enqueue(ctx, eff)
	})
}

// Enqueue writes effects to the outbox; call it within a transaction.
func (s *Store) Enqueue(ctx context.Context, eff Effects) error {
	msgs := make([]outbox.Message, 0, len(eff.Events)+len(eff.Audit))
	for _, e := range eff.Events {
		ev, err := cloudevent.New(ctx, s.service, e.Type, e.Subject, e.Data)
		if err != nil {
			return err
		}
		ev.Site = e.Site
		m, err := outbox.FromEvent(ev)
		if err != nil {
			return err
		}
		msgs = append(msgs, m)
	}
	for _, r := range eff.Audit {
		m, err := outbox.FromAudit(r)
		if err != nil {
			return err
		}
		msgs = append(msgs, m)
	}
	return s.outbox.Add(ctx, msgs...)
}
