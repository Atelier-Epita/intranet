// Package outbox implements the transactional outbox pattern on MongoDB.
//
// Messages are written in the same transaction as the business data, then a
// single leader Relay per service publishes them to Kafka in insertion order.
package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
)

// Collection is the outbox collection name.
const Collection = "outbox"

// Message is a record waiting to be published.
type Message struct {
	ID        string    `bson:"_id"`
	Topic     string    `bson:"topic"`
	Key       string    `bson:"key"`
	Value     []byte    `bson:"value"`
	CreatedAt time.Time `bson:"created_at"`
}

// Outbox writes messages.
type Outbox struct {
	coll *mongo.Collection
}

// New returns the outbox of db.
func New(db *mongo.Database) *Outbox {
	return &Outbox{coll: db.Collection(Collection)}
}

// Add inserts messages; call it with a transaction context.
func (o *Outbox) Add(ctx context.Context, msgs ...Message) error {
	if len(msgs) == 0 {
		return nil
	}
	if _, err := o.coll.InsertMany(ctx, msgs); err != nil {
		return fmt.Errorf("outbox: add: %w", err)
	}
	return nil
}

// TopicOf returns the topic of an event type "<service>.<aggregate>.<event>".
func TopicOf(eventType string) string {
	parts := strings.SplitN(eventType, ".", 3)
	if len(parts) < 2 {
		return eventType + ".v1"
	}
	return parts[0] + "." + parts[1] + ".v1"
}

// FromEvent wraps a CloudEvent keyed by its subject.
func FromEvent(e cloudevent.Event) (Message, error) {
	b, err := json.Marshal(e)
	if err != nil {
		return Message{}, fmt.Errorf("outbox: marshal event: %w", err)
	}
	return Message{ID: ids.New(), Topic: TopicOf(e.Type), Key: e.Subject, Value: b, CreatedAt: e.Time}, nil
}

// FromAudit wraps an audit record keyed by its actor.
func FromAudit(r audit.Record) (Message, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return Message{}, fmt.Errorf("outbox: marshal audit: %w", err)
	}
	return Message{ID: ids.New(), Topic: audit.Topic, Key: r.ActorID, Value: b, CreatedAt: r.Time}, nil
}
