package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type server struct {
	mu    sync.Mutex
	calls []string
	jobs  []Job
	key   string
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	s.calls = append(s.calls, r.Method+" "+r.URL.Path+" "+string(body))
	if r.Header.Get("Authorization") != "Bearer "+s.key {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	switch {
	case r.URL.Path == "/v1/devices/agent/jobs":
		_ = json.NewEncoder(w).Encode(map[string]any{"items": s.jobs})
		s.jobs = nil
	case strings.HasSuffix(r.URL.Path, "/label.svg"):
		_, _ = w.Write([]byte("<svg/>"))
	case strings.HasSuffix(r.URL.Path, "/missing.svg"):
		w.WriteHeader(http.StatusNotFound)
	default:
		_, _ = w.Write([]byte(`{}`))
	}
}

func (s *server) log() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Join(s.calls, "\n")
}

type failing struct{ Mock }

func (f *failing) Run(context.Context, Job) (map[string]any, error) { return nil, errors.New("boom") }

func TestAgent(t *testing.T) {
	s := &server{key: "k", jobs: []Job{
		{ID: "j1", Type: "label", Payload: map[string]any{"label_url": "/v1/devices/agent/jobs/j1/label.svg", "short_code": "A-1", "copies": 2}},
		{ID: "j2", Type: "generic", Payload: map[string]any{"cmd": "x"}},
		{ID: "j3", Type: "label", Payload: map[string]any{}},
		{ID: "j4", Type: "label", Payload: map[string]any{"label_url": "/v1/devices/agent/jobs/j4/missing.svg"}},
	}}
	srv := httptest.NewServer(s)
	defer srv.Close()
	var out bytes.Buffer
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	a := &Agent{Client: NewClient(srv.URL+"/", "k"), Driver: &Mock{Out: &out}, Wait: time.Second, Heartbeat: time.Hour,
		Retry: time.Millisecond, Version: "test", Log: log}
	if err := a.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	calls := s.log()
	for _, want := range []string{"POST /v1/devices/agent/jobs/j1/done", "POST /v1/devices/agent/jobs/j2/done", "POST /v1/devices/agent/jobs/j3/fail",
		"POST /v1/devices/agent/jobs/j4/fail", "POST /v1/devices/agent/jobs/j1/ack"} {
		if !strings.Contains(calls, want) {
			t.Errorf("missing %q in\n%s", want, calls)
		}
	}
	if !strings.Contains(out.String(), `"short_code":"A-1"`) || !strings.Contains(out.String(), `"cmd":"x"`) {
		t.Fatalf("mock output %s", out.String())
	}

	s.jobs = []Job{{ID: "j5", Type: "generic"}}
	a.Driver = &failing{}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	a.Run(ctx)
	if calls := s.log(); !strings.Contains(calls, "POST /v1/devices/agent/heartbeat") || !strings.Contains(calls, "j5/fail") {
		t.Fatalf("run calls %s", calls)
	}
	a.Client.Key = "bad"
	var se *StatusError
	if err := a.Poll(context.Background()); !errors.As(err, &se) || se.Status != 401 || se.Error() == "" {
		t.Fatalf("unauthorized: %v", err)
	}
	if err := a.Client.Ack(context.Background(), "x"); err == nil {
		t.Fatal("ack with a bad key")
	}
	a.Client.BaseURL = "http://127.0.0.1:1"
	ctx2, cancel2 := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel2()
	a.Run(ctx2)
}
