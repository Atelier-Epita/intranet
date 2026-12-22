package backfill

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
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
		Log: testkit.Logger()}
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
	if _, err := b.reindex(ctx, model.TypeItem); err == nil {
		t.Fatal("write errors stop the type")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	b.Lister = lister{fail: model.TypeItem}
	if _, err := b.Run(cancelled); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled: %v", err)
	}
}
