package testenv

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/Atelier-Epita/intranet/services/devices/internal/moonraker"
)

// Moonraker is a fake Moonraker server.
type Moonraker struct {
	mu  sync.Mutex
	URL string
	// Key is the expected X-Api-Key ("" accepts any).
	Key string
	// State is the print_stats state; Jobs the history (newest first, all listed unless Listed).
	State  string
	Jobs   []moonraker.Job
	Listed int
	// Fail answers every request with this status when not zero.
	Fail int
	// Calls counts the requests per path.
	Calls map[string]int
}

// NewMoonraker starts a fake server closed with the test.
func NewMoonraker(t testing.TB) *Moonraker {
	m := &Moonraker{State: "standby", Listed: -1, Calls: map[string]int{}}
	srv := httptest.NewServer(http.HandlerFunc(m.serve))
	t.Cleanup(srv.Close)
	m.URL = srv.URL
	return m
}

// Set replaces the history.
func (m *Moonraker) Set(state string, jobs ...moonraker.Job) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.State, m.Jobs = state, jobs
}

// Count returns the requests made on path.
func (m *Moonraker) Count(path string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Calls[path]
}

func (m *Moonraker) serve(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Calls[r.URL.Path]++
	if m.Fail != 0 {
		w.WriteHeader(m.Fail)
		return
	}
	if m.Key != "" && r.Header.Get("X-Api-Key") != m.Key {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var result any
	switch r.URL.Path {
	case "/printer/objects/query":
		result = map[string]any{"eventtime": 1.5, "status": map[string]any{
			"print_stats":    map[string]any{"state": m.State, "filename": "benchy.gcode"},
			"display_status": map[string]any{"progress": 0.5},
			"extruder":       map[string]any{"temperature": 210.2, "target": 210},
			"heater_bed":     map[string]any{"temperature": 60.1, "target": 60},
		}}
	case "/server/history/list":
		jobs := m.Jobs
		if m.Listed >= 0 && m.Listed < len(jobs) {
			jobs = jobs[:m.Listed]
		}
		result = map[string]any{"count": len(jobs), "jobs": jobs}
	case "/server/history/job":
		for _, j := range m.Jobs {
			if j.JobID == r.URL.Query().Get("uid") {
				result = map[string]any{"job": j}
			}
		}
		if result == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
	default:
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"result": result})
}
