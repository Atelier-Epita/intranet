package gcal

import (
	"context"
	"log/slog"
	"sync"
)

// Fake is an in-memory Calendar used when Google is not configured, and in tests.
type Fake struct {
	mu       sync.Mutex
	Log      *slog.Logger
	events   map[string]Event
	FailPut  error
	FailDel  error
	PutCalls int
	DelCalls int
}

// NewFake returns an empty fake calendar.
func NewFake(log *slog.Logger) *Fake { return &Fake{Log: log, events: map[string]Event{}} }

// Put implements Calendar.
func (f *Fake) Put(ctx context.Context, googleID string, e Event) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.PutCalls++
	if f.FailPut != nil {
		return f.FailPut
	}
	f.events[googleID] = e
	if f.Log != nil {
		f.Log.InfoContext(ctx, "fake google calendar: put", "google_id", googleID, "event", e.SourceID)
	}
	return nil
}

// Delete implements Calendar.
func (f *Fake) Delete(ctx context.Context, googleID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.DelCalls++
	if f.FailDel != nil {
		return f.FailDel
	}
	delete(f.events, googleID)
	if f.Log != nil {
		f.Log.InfoContext(ctx, "fake google calendar: delete", "google_id", googleID)
	}
	return nil
}

// Get returns a stored event.
func (f *Fake) Get(googleID string) (Event, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	e, ok := f.events[googleID]
	return e, ok
}

// Len returns the number of stored events.
func (f *Fake) Len() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.events)
}

// SetFailures sets the injected errors.
func (f *Fake) SetFailures(put, del error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.FailPut, f.FailDel = put, del
}
