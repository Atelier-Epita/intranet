// Package eventstore implements lightweight event sourcing on MongoDB.
//
// A commit atomically appends events, updates the aggregate current-state
// document (the snapshot used by queries) and enqueues events and audit
// records in the outbox.
package eventstore

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// Collection stores every event of the service.
const Collection = "events"

// ErrConcurrency is returned when the aggregate changed since it was loaded.
var ErrConcurrency = errors.New("eventstore: concurrent modification")

// Meta describes who produced an event.
type Meta struct {
	ActorKind string `bson:"actor_kind,omitempty"`
	ActorID   string `bson:"actor_id,omitempty"`
	RequestID string `bson:"request_id,omitempty"`
	Site      string `bson:"site,omitempty"`
}

// Event is a stored domain event.
type Event struct {
	ID            string    `bson:"_id"`
	AggregateType string    `bson:"aggregate_type"`
	AggregateID   string    `bson:"aggregate_id"`
	Version       int64     `bson:"version"`
	Type          string    `bson:"type"`
	Data          bson.Raw  `bson:"data"`
	Meta          Meta      `bson:"meta"`
	OccurredAt    time.Time `bson:"occurred_at"`
}

// Decode unmarshals the event data into dst.
func (e Event) Decode(dst any) error { return bson.Unmarshal(e.Data, dst) }

// Change is a new event to append. Type is "<service>.<aggregate>.<event>".
type Change struct {
	Type string
	Data any
}

// Commit is an atomic write on one aggregate.
type Commit struct {
	AggregateType   string
	AggregateID     string
	Site            string
	ExpectedVersion int64
	Changes         []Change
	// State is the new current-state document (must not contain "version"); nil to skip.
	State      any
	StateColl  *mongo.Collection
	Audit      []audit.Record
	Additional []outbox.Message
}

// Store appends events.
type Store struct {
	client  *mongo.Client
	events  *mongo.Collection
	outbox  *outbox.Outbox
	service string
}

// New returns a store for db.
func New(client *mongo.Client, db *mongo.Database, service string) *Store {
	return &Store{client: client, events: db.Collection(Collection), outbox: outbox.New(db), service: service}
}

// EnsureIndexes creates the store indexes.
func (s *Store) EnsureIndexes(ctx context.Context) error {
	return mongox.EnsureIndexes(ctx, s.events, mongo.IndexModel{
		Keys:    bson.D{{Key: "aggregate_id", Value: 1}, {Key: "version", Value: 1}},
		Options: options.Index().SetUnique(true),
	}, mongo.IndexModel{Keys: bson.D{{Key: "type", Value: 1}, {Key: "_id", Value: 1}}})
}

// Save commits c and returns the new aggregate version.
func (s *Store) Save(ctx context.Context, c Commit) (int64, error) {
	p := principal.FromContext(ctx)
	meta := Meta{ActorKind: string(p.Kind), ActorID: p.ID, RequestID: p.RequestID, Site: c.Site}
	version := c.ExpectedVersion
	var docs []any
	msgs := append([]outbox.Message(nil), c.Additional...)
	for _, ch := range c.Changes {
		version++
		data, err := bson.Marshal(ch.Data)
		if err != nil {
			return 0, fmt.Errorf("eventstore: marshal %s: %w", ch.Type, err)
		}
		ev, err := cloudevent.New(ctx, s.service, ch.Type, c.AggregateID, ch.Data)
		if err != nil {
			return 0, err
		}
		ev.Site, ev.Version = c.Site, version
		docs = append(docs, Event{
			ID: ev.ID, AggregateType: c.AggregateType, AggregateID: c.AggregateID, Version: version,
			Type: ch.Type, Data: data, Meta: meta, OccurredAt: ev.Time,
		})
		m, err := outbox.FromEvent(ev)
		if err != nil {
			return 0, err
		}
		msgs = append(msgs, m)
	}
	for _, r := range c.Audit {
		m, err := outbox.FromAudit(r)
		if err != nil {
			return 0, err
		}
		msgs = append(msgs, m)
	}
	err := mongox.WithTransaction(ctx, s.client, func(ctx context.Context) error {
		if len(docs) > 0 {
			if _, err := s.events.InsertMany(ctx, docs); err != nil {
				if mongox.IsDuplicate(err) {
					return ErrConcurrency
				}
				return fmt.Errorf("eventstore: append: %w", err)
			}
		}
		if c.State != nil {
			if err := writeState(ctx, c.StateColl, c.AggregateID, c.ExpectedVersion, version, c.State); err != nil {
				return err
			}
		}
		return s.outbox.Add(ctx, msgs...)
	})
	if err != nil {
		return 0, err
	}
	return version, nil
}

func writeState(ctx context.Context, coll *mongo.Collection, id string, expected, version int64, state any) error {
	raw, err := bson.Marshal(state)
	if err != nil {
		return fmt.Errorf("eventstore: marshal state: %w", err)
	}
	var doc bson.D
	if err := bson.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("eventstore: state: %w", err)
	}
	doc = append(withoutKeys(doc, "_id", "version"), bson.E{Key: "_id", Value: id}, bson.E{Key: "version", Value: version})
	if expected == 0 {
		if _, err := coll.InsertOne(ctx, doc); err != nil {
			if mongox.IsDuplicate(err) {
				return ErrConcurrency
			}
			return fmt.Errorf("eventstore: insert state: %w", err)
		}
		return nil
	}
	res, err := coll.ReplaceOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "version", Value: expected}}, doc)
	if err != nil {
		return fmt.Errorf("eventstore: replace state: %w", err)
	}
	if res.MatchedCount == 0 {
		return ErrConcurrency
	}
	return nil
}

func withoutKeys(doc bson.D, keys ...string) bson.D {
	out := doc[:0]
	for _, e := range doc {
		skip := false
		for _, k := range keys {
			skip = skip || e.Key == k
		}
		if !skip {
			out = append(out, e)
		}
	}
	return out
}

// Load returns the events of an aggregate with a version greater than after.
func (s *Store) Load(ctx context.Context, aggregateID string, after int64) ([]Event, error) {
	cur, err := mongox.Primary(s.events).Find(ctx,
		bson.D{{Key: "aggregate_id", Value: aggregateID}, {Key: "version", Value: bson.D{{Key: "$gt", Value: after}}}},
		options.Find().SetSort(bson.D{{Key: "version", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("eventstore: load: %w", err)
	}
	var out []Event
	if err := cur.All(ctx, &out); err != nil {
		return nil, fmt.Errorf("eventstore: decode: %w", err)
	}
	return out, nil
}

// NewID returns a new aggregate identifier.
func NewID() string { return ids.New() }
