package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
)

type memWriter struct {
	recs []audit.Record
	err  error
}

func (m *memWriter) Insert(_ context.Context, r audit.Record) error {
	m.recs = append(m.recs, r)
	return m.err
}

func TestHandler(t *testing.T) {
	w := &memWriter{}
	h := Handler(w, testkit.Logger())
	b, _ := json.Marshal(audit.Record{ID: "1", Action: "a"})
	if err := h(context.Background(), &kgo.Record{Value: b}); err != nil || len(w.recs) != 1 {
		t.Fatalf("valid: %v", err)
	}
	if err := h(context.Background(), &kgo.Record{Value: []byte("{")}); err != nil || len(w.recs) != 1 {
		t.Fatal("malformed must be skipped")
	}
	if err := h(context.Background(), &kgo.Record{Value: []byte(`{}`)}); err != nil || len(w.recs) != 1 {
		t.Fatal("record without id must be skipped")
	}
	w.err = errors.New("down")
	if err := h(context.Background(), &kgo.Record{Value: b}); err == nil {
		t.Fatal("store error must be returned for retry")
	}
}
