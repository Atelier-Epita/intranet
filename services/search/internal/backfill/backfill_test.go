package backfill

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/search/internal/config"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
	"github.com/Atelier-Epita/intranet/services/search/internal/sources"
)

type lister struct{ fail string }

func (l lister) List(_ context.Context, typ, cursor string) ([]model.Document, string, error) {
	if typ == l.fail {
		return nil, "", errors.New("down")
	}
	if cursor == "" {
		return []model.Document{{Type: typ, ID: "1"}}, "c2", nil
	}
	return []model.Document{{Type: typ, ID: "2"}}, "", nil
}

type writer struct {
	upserts int
	purged  []string
	fail    bool
}

func (w *writer) Upsert(context.Context, model.Document, int64) error {
	if w.fail {
		return errors.New("index down")
	}
	w.upserts++
	return nil
}

func (w *writer) PurgeStale(_ context.Context, typ string, _ time.Time) error {
	w.purged = append(w.purged, typ)
	return nil
}

func (w *writer) Refresh(context.Context) error { return errors.New("ignored") }

type jobs struct {
	pending  bool
	indexed  int
	failed   []string
	finished bool
}

func (j *jobs) Start(context.Context) (bool, error) { return j.pending, nil }

func (j *jobs) Finish(_ context.Context, n int, failed []string) error {
	j.indexed, j.failed, j.finished = n, failed, true
	return nil
}

func TestRun(t *testing.T) {
	w, j := &writer{}, &jobs{}
	b := &Backfill{Lister: lister{fail: model.TypeQuote}, Writer: w, Jobs: j, Types: []string{model.TypeItem, model.TypeQuote, model.TypeEvent},
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Now: time.Now}
	ctx := context.Background()
	if n, err := b.Run(ctx); n != 0 || err != nil || j.finished {
		t.Fatal("nothing pending")
	}
	j.pending = true
	n, err := b.Run(ctx)
	if err != nil || n != 4 || j.indexed != 4 || len(j.failed) != 1 || j.failed[0] != model.TypeQuote || len(w.purged) != 2 {
		t.Fatalf("run: %d %v %+v %+v", n, err, j, w)
	}
	w.fail = true
	if _, err := b.Type(ctx, model.TypeItem); err == nil {
		t.Fatal("write errors stop the type")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	b.Lister = lister{fail: model.TypeItem}
	if _, err := b.Run(cancelled); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled: %v", err)
	}
}

type signer struct{}

func (signer) Sign(principal.Principal) (string, error) { return "tok", nil }

func TestSourceLister(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"items":[{"id":"S1","kind":"company","name":"ACME"}]}`))
	}))
	defer srv.Close()
	l := SourceLister{Client: &sources.Client{HTTP: http.DefaultClient, Signer: signer{}}, Sources: sources.Registry(config.Upstreams{Finance: srv.URL})}
	docs, next, err := l.List(context.Background(), model.TypeSupplier, "")
	if err != nil || len(docs) != 1 || next != "" {
		t.Fatalf("list: %+v %v", docs, err)
	}
	if docs, _, _ := l.List(context.Background(), "unknown", ""); docs != nil {
		t.Fatal("unknown type")
	}
}
