package testenv

import (
	"context"
	"encoding/json"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

func (e *Env) messages(t testing.TB, topic string) [][]byte {
	t.Helper()
	cur, err := e.Store.DB.Collection(outbox.Collection).Find(context.Background(), bson.D{{Key: "topic", Value: topic}})
	if err != nil {
		t.Fatal(err)
	}
	var msgs []outbox.Message
	if err := cur.All(context.Background(), &msgs); err != nil {
		t.Fatal(err)
	}
	out := make([][]byte, len(msgs))
	for i, m := range msgs {
		out[i] = m.Value
	}
	return out
}

// Audits returns the audit records enqueued with the given action.
func (e *Env) Audits(t testing.TB, action string) []audit.Record {
	t.Helper()
	var out []audit.Record
	for _, v := range e.messages(t, audit.Topic) {
		var r audit.Record
		if err := json.Unmarshal(v, &r); err != nil {
			t.Fatal(err)
		}
		if r.Action == action {
			out = append(out, r)
		}
	}
	return out
}

// Published returns the CloudEvents enqueued on topic with the given type.
func (e *Env) Published(t testing.TB, topic, typ string) []cloudevent.Event {
	t.Helper()
	var out []cloudevent.Event
	for _, v := range e.messages(t, topic) {
		var ev cloudevent.Event
		if err := json.Unmarshal(v, &ev); err != nil {
			t.Fatal(err)
		}
		if ev.Type == typ {
			out = append(out, ev)
		}
	}
	return out
}

// RawOutbox returns every outbox payload (to check that no PII leaks in clear).
func (e *Env) RawOutbox(t testing.TB) [][]byte {
	t.Helper()
	cur, err := e.Store.DB.Collection(outbox.Collection).Find(context.Background(), bson.D{})
	if err != nil {
		t.Fatal(err)
	}
	var msgs []outbox.Message
	if err := cur.All(context.Background(), &msgs); err != nil {
		t.Fatal(err)
	}
	out := make([][]byte, len(msgs))
	for i, m := range msgs {
		out[i] = m.Value
	}
	return out
}
