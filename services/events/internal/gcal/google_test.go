package gcal

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	calendar "google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

// fakeAPI is a minimal Google Calendar API v3 (events of one calendar).
type fakeAPI struct {
	mu     sync.Mutex
	events map[string]*calendar.Event
	calls  []string
	// status, when set, is returned for every call.
	status int
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, r.Method)
	fail := func(code int) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = w.Write([]byte(`{"error":{"code":` + strconv.Itoa(code) + `,"message":"err"}}`))
	}
	if f.status != 0 {
		fail(f.status)
		return
	}
	const prefix = "/calendars/cal@test/events"
	rest, ok := strings.CutPrefix(r.URL.Path, prefix)
	if !ok {
		fail(http.StatusBadRequest)
		return
	}
	id := strings.TrimPrefix(rest, "/")
	var body calendar.Event
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	switch {
	case r.Method == http.MethodPost && id == "":
		f.events[body.Id] = &body
	case r.Method == http.MethodPut && f.events[id] != nil:
		f.events[id] = &body
	case r.Method == http.MethodDelete && f.events[id] != nil:
		delete(f.events, id)
		w.WriteHeader(http.StatusNoContent)
		return
	default:
		fail(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func newGoogle(t *testing.T) (*Google, *fakeAPI) {
	t.Helper()
	api := &fakeAPI{events: map[string]*calendar.Event{}}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	g, err := NewGoogleWithOptions(context.Background(), "cal@test",
		option.WithEndpoint(srv.URL+"/"), option.WithoutAuthentication())
	if err != nil {
		t.Fatal(err)
	}
	return g, api
}

func TestGooglePutDelete(t *testing.T) {
	g, api := newGoogle(t)
	ctx := context.Background()
	start := time.Date(2026, 10, 6, 18, 0, 0, 0, paris)
	e := Event{SourceID: "E1", Summary: "Soirée", Start: start, End: start.Add(time.Hour), TimeZone: "Europe/Paris",
		Recurrence: []string{"RRULE:FREQ=WEEKLY"}}
	if err := g.Put(ctx, "abc12", e); err != nil {
		t.Fatal(err)
	}
	got := api.events["abc12"]
	if got == nil || got.Summary != "Soirée" || got.Start.DateTime != "2026-10-06T18:00:00+02:00" ||
		got.Start.TimeZone != "Europe/Paris" || got.ExtendedProperties.Private["atl_event_id"] != "E1" {
		t.Fatalf("inserted %+v", got)
	}
	e.Summary, e.AllDay = "Journée", true
	if err := g.Put(ctx, "abc12", e); err != nil {
		t.Fatal(err)
	}
	if got := api.events["abc12"]; got.Summary != "Journée" || got.Start.Date != "2026-10-06" || got.Start.DateTime != "" {
		t.Fatalf("updated %+v", got.Start)
	}
	if strings.Join(api.calls, ",") != "PUT,POST,PUT" {
		t.Fatalf("calls %v", api.calls)
	}
	if err := g.Delete(ctx, "abc12"); err != nil || len(api.events) != 0 {
		t.Fatal("delete", err)
	}
	if err := g.Delete(ctx, "abc12"); err != nil {
		t.Fatal("missing delete must succeed:", err)
	}
	api.status = http.StatusInternalServerError
	if err := g.Put(ctx, "abc12", e); err == nil || status(err) != 500 {
		t.Fatalf("put failure %v", err)
	}
	if err := g.Delete(ctx, "abc12"); err == nil {
		t.Fatal("delete failure")
	}
	api.status = http.StatusGone
	if err := g.Delete(ctx, "abc12"); err != nil {
		t.Fatal("gone delete must succeed")
	}
}

func TestNewGoogle(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	if _, err := NewGoogle(ctx, filepath.Join(dir, "missing.json"), "cal"); err == nil {
		t.Fatal("missing key file")
	}
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte("{"), 0o600)
	if _, err := NewGoogle(ctx, bad, "cal"); err == nil {
		t.Fatal("invalid key file")
	}
	good := filepath.Join(dir, "sa.json")
	sa := `{"type":"service_account","client_email":"sa@test.iam.gserviceaccount.com",` +
		`"private_key":"-----BEGIN PRIVATE KEY-----\nAA==\n-----END PRIVATE KEY-----\n","token_uri":"http://127.0.0.1:1/token"}`
	_ = os.WriteFile(good, []byte(sa), 0o600)
	if g, err := NewGoogle(ctx, good, "cal"); err != nil || g.calendarID != "cal" {
		t.Fatalf("service account: %v", err)
	}
	if _, err := NewGoogleWithOptions(ctx, "cal", option.WithEndpoint("::bad"), option.WithAPIKey("k"),
		option.WithAuthCredentialsJSON(option.ServiceAccount, []byte("{"))); err == nil {
		t.Fatal("conflicting options")
	}
}
