package testenv

import (
	"context"
	"encoding/json"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

func (e *Env) messages(t testing.TB, topic string) []outbox.Message {
	t.Helper()
	cur, err := e.Store.DB.Collection(outbox.Collection).Find(context.Background(),
		bson.D{{Key: "topic", Value: topic}}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		t.Fatal(err)
	}
	var out []outbox.Message
	if err := cur.All(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// Events returns the CloudEvents queued on topic, oldest first.
func (e *Env) Events(t testing.TB, topic string) []cloudevent.Event {
	t.Helper()
	var out []cloudevent.Event
	for _, m := range e.messages(t, topic) {
		var ev cloudevent.Event
		if err := json.Unmarshal(m.Value, &ev); err != nil {
			t.Fatal(err)
		}
		out = append(out, ev)
	}
	return out
}

// EventTypes returns the types of the events queued on topic.
func (e *Env) EventTypes(t testing.TB, topic string) []string {
	t.Helper()
	var out []string
	for _, ev := range e.Events(t, topic) {
		out = append(out, ev.Type)
	}
	return out
}

// Audits returns the queued audit records.
func (e *Env) Audits(t testing.TB) []audit.Record {
	t.Helper()
	var out []audit.Record
	for _, m := range e.messages(t, audit.Topic) {
		var r audit.Record
		if err := json.Unmarshal(m.Value, &r); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

// Actions returns the actions of the queued audit records.
func (e *Env) Actions(t testing.TB) []string {
	t.Helper()
	var out []string
	for _, r := range e.Audits(t) {
		out = append(out, r.Action)
	}
	return out
}
