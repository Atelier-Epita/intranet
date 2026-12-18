package testenv

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
)

// File is a fake files service entry.
type File struct {
	Owner string
	Data  []byte
}

// Upstream fakes inventory, files and vision on one HTTP server.
type Upstream struct {
	mu       sync.Mutex
	Server   *httptest.Server
	Items    map[string]clients.Item
	Files    map[string]File
	Codes    []clients.Code
	Identity clients.Identity
	// Status forces an answer status for the paths starting with the key.
	Status map[string]int
	// Tokens records the principal header received per path prefix ("inventory", "files",
	// "vision", "signatures").
	Tokens map[string]string
	// Envelopes and Requests fake the signatures service.
	Envelopes map[string]*clients.Envelope
	Requests  map[string]clients.NewEnvelope
}

// NewUpstream starts the fake server (closed with the test).
func NewUpstream(t testing.TB) *Upstream {
	u := &Upstream{Items: map[string]clients.Item{}, Files: map[string]File{}, Status: map[string]int{}, Tokens: map[string]string{},
		Envelopes: map[string]*clients.Envelope{}, Requests: map[string]clients.NewEnvelope{}}
	u.Server = httptest.NewServer(http.HandlerFunc(u.serve))
	t.Cleanup(u.Server.Close)
	return u
}

// AddItem registers an inventory item.
func (u *Upstream) AddItem(it clients.Item) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.Items[it.ID] = it
}

// AddFile registers a file owned by owner.
func (u *Upstream) AddFile(id, owner string, data []byte) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.Files[id] = File{Owner: owner, Data: data}
}

// Force makes the paths starting with prefix answer status (0 to clear).
func (u *Upstream) Force(prefix string, status int) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if status == 0 {
		delete(u.Status, prefix)
		return
	}
	u.Status[prefix] = status
}

// Token returns the principal token last received by an upstream.
func (u *Upstream) Token(name string) string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.Tokens[name]
}

func (u *Upstream) serve(w http.ResponseWriter, r *http.Request) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for prefix, st := range u.Status {
		if strings.HasPrefix(r.URL.Path, prefix) {
			w.WriteHeader(st)
			return
		}
	}
	p := r.URL.Path
	switch {
	case strings.HasPrefix(p, "/v1/inventory/"):
		u.Tokens["inventory"] = r.Header.Get(principal.Header)
		u.inventory(w, p)
	case strings.HasPrefix(p, "/v1/files/"):
		u.Tokens["files"] = r.Header.Get(principal.Header)
		u.files(w, p)
	case strings.HasPrefix(p, "/blob/"):
		f, ok := u.Files[strings.TrimPrefix(p, "/blob/")]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(f.Data)
	case strings.HasPrefix(p, "/v1/extract/identity"), strings.HasPrefix(p, "/v1/detect/qr"):
		u.Tokens["vision"] = r.Header.Get(principal.Header)
		u.vision(w, r)
	case strings.HasPrefix(p, "/internal/v1/envelopes"):
		u.Tokens["signatures"] = r.Header.Get(principal.Header)
		u.signatures(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (u *Upstream) inventory(w http.ResponseWriter, p string) {
	if id, ok := strings.CutPrefix(p, "/v1/inventory/items/"); ok {
		if it, found := u.Items[id]; found {
			writeJSON(w, it)
			return
		}
	}
	if code, ok := strings.CutPrefix(p, "/v1/inventory/resolve/"); ok {
		for _, it := range u.Items {
			if it.ShortCode == code {
				writeJSON(w, it)
				return
			}
		}
	}
	w.WriteHeader(http.StatusNotFound)
}

func (u *Upstream) files(w http.ResponseWriter, p string) {
	rest := strings.TrimPrefix(p, "/v1/files/")
	id, sub, _ := strings.Cut(rest, "/")
	f, ok := u.Files[id]
	switch {
	case !ok:
		w.WriteHeader(http.StatusNotFound)
	case sub == "url":
		writeJSON(w, map[string]string{"url": u.Server.URL + "/blob/" + id})
	default:
		writeJSON(w, clients.File{ID: id, Owner: f.Owner, ContentType: "image/webp", Size: int64(len(f.Data))})
	}
}

func (u *Upstream) vision(w http.ResponseWriter, r *http.Request) {
	mr, err := r.MultipartReader()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	for {
		part, err := mr.NextPart()
		if err != nil {
			break
		}
		_ = part.Close()
	}
	if strings.HasSuffix(r.URL.Path, "/identity") {
		writeJSON(w, u.Identity)
		return
	}
	writeJSON(w, map[string]any{"codes": u.Codes})
}
