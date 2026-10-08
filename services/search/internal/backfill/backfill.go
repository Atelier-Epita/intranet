// Package backfill rebuilds the index from the list endpoints of the owning services (initial
// load and admin-triggered reindex), under a lease so that one replica runs it.
package backfill

import (
	"context"
	"log/slog"
	"time"

	"github.com/Atelier-Epita/intranet/services/search/internal/model"
	"github.com/Atelier-Epita/intranet/services/search/internal/sources"
)

// Lister pages through the resources of a type.
type Lister interface {
	List(ctx context.Context, typ, cursor string) ([]model.Document, string, error)
}

// Writer writes the index.
type Writer interface {
	Upsert(ctx context.Context, d model.Document, version int64) error
	PurgeStale(ctx context.Context, typ string, before time.Time) error
	Refresh(ctx context.Context) error
}

// Jobs holds the reindex job state.
type Jobs interface {
	Start(ctx context.Context) (bool, error)
	Finish(ctx context.Context, indexed int, failed []string) error
}

// Backfill runs pending reindex jobs.
type Backfill struct {
	Lister Lister
	Writer Writer
	Jobs   Jobs
	Types  []string
	Log    *slog.Logger
	Now    func() time.Time
}

// Run runs the pending job, if any, and returns the number of indexed documents.
func (b *Backfill) Run(ctx context.Context) (int, error) {
	ok, err := b.Jobs.Start(ctx)
	if err != nil || !ok {
		return 0, err
	}
	total := 0
	var failed []string
	for _, t := range b.Types {
		n, err := b.Type(ctx, t)
		total += n
		if err != nil {
			if ctx.Err() != nil {
				return total, ctx.Err()
			}
			b.Log.WarnContext(ctx, "backfill failed", "type", t, "err", err)
			failed = append(failed, t)
		}
	}
	if err := b.Writer.Refresh(ctx); err != nil {
		b.Log.WarnContext(ctx, "index refresh failed", "err", err)
	}
	return total, b.Jobs.Finish(context.WithoutCancel(ctx), total, failed)
}

// Type reindexes every resource of typ, then deletes the documents the run did not write
// (resources deleted while the indexer was behind). Documents written meanwhile by the indexer
// carry a newer indexed_at and are kept.
func (b *Backfill) Type(ctx context.Context, typ string) (int, error) {
	start := b.Now()
	version := start.UnixMilli()
	n, cursor := 0, ""
	for {
		docs, next, err := b.Lister.List(ctx, typ, cursor)
		if err != nil {
			return n, err
		}
		for _, d := range docs {
			if err := b.Writer.Upsert(ctx, d, version); err != nil {
				return n, err
			}
			n++
		}
		if next == "" || next == cursor {
			break
		}
		cursor = next
	}
	return n, b.Writer.PurgeStale(ctx, typ, start)
}

// SourceLister adapts the sources client and registry.
type SourceLister struct {
	Client  *sources.Client
	Sources map[string]sources.Source
}

// List implements Lister.
func (l SourceLister) List(ctx context.Context, typ, cursor string) ([]model.Document, string, error) {
	s, ok := l.Sources[typ]
	if !ok {
		return nil, "", nil
	}
	return l.Client.List(ctx, s, cursor)
}
