package gcal

import (
	"context"
	"log/slog"
	"sync"
)

// Fake is an in-memory Calendar used when Google is not configured, and in tests.
type Fake struct {
	// Events holds the events by Google ID.
	Events map[string]Event
	// FailPut and FailDelete are returned by the calls when set; Puts counts the Put calls.
	FailPut, FailDelete error
	Puts                int

	mu  sync.Mutex
	log *slog.Logger
}

// NewFake returns an empty fake calendar.
func NewFake(log *slog.Logger) *Fake { return &Fake{Events: map[string]Event{}, log: log} }

// Put implements Calendar.
func (f *Fake) Put(ctx context.Context, googleID string, e Event) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Puts++
	if f.FailPut != nil {
		return f.FailPut
	}
	f.Events[googleID] = e
	f.log.InfoContext(ctx, "fake google calendar: put", "google_id", googleID, "event", e.SourceID)
	return nil
}

// Delete implements Calendar.
func (f *Fake) Delete(ctx context.Context, googleID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.FailDelete != nil {
		return f.FailDelete
	}
	delete(f.Events, googleID)
	f.log.InfoContext(ctx, "fake google calendar: delete", "google_id", googleID)
	return nil
}
