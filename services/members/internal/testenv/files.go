package testenv

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/go-pdf/fpdf"
)

// Files fakes the files service.
type Files struct {
	URL    string
	mu     sync.Mutex
	owners map[string]string
	data   map[string][]byte
	down   bool
}

// NewFiles starts a fake closed at the end of the test.
func NewFiles(t testing.TB) *Files {
	t.Helper()
	f := &Files{owners: map[string]string{}, data: map[string][]byte{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	f.URL = srv.URL
	return f
}

// Put stores a file.
func (f *Files) Put(id, owner string, data []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.owners[id], f.data[id] = owner, data
}

// SetDown makes every call fail with a 503.
func (f *Files) SetDown(down bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.down = down
}

// ServeHTTP implements http.Handler.
func (f *Files) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	id, sub, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/internal"), "/v1/files/"), "/")
	owner, ok := f.owners[id]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if sub == "content" {
		_, _ = w.Write(f.data[id])
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"id": id, "owner": owner})
}

// PDF returns a document of n pages.
func PDF(t testing.TB, n int) []byte {
	t.Helper()
	p := fpdf.New("P", "mm", "A5", "")
	p.SetFont("Helvetica", "", 12)
	for range n {
		p.AddPage()
		p.Cell(40, 10, "Charte")
	}
	var b bytes.Buffer
	if err := p.Output(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
