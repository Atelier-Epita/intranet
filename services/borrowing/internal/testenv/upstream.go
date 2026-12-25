package testenv

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/s3x"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
)

// File is a fake files service entry.
type File struct {
	Owner string
	Data  []byte
}

// Upstream fakes inventory, files, the object storage, vision and signatures on one HTTP server.
type Upstream struct {
	URL   string
	mu    sync.Mutex
	Items map[string]clients.Item
	Files map[string]File
	// Members are the names of the members in the directory, by ID.
	Members  map[string]string
	Codes    []clients.Code
	Identity clients.Identity
	// OnItem is called for every item read, if set.
	OnItem func()

	// status forces an answer status for the paths starting with the key.
	status map[string]int
	// tokens records the principal header last received per service.
	tokens    map[string]string
	envelopes map[string]*signing.Envelope
	requests  map[string]signing.NewEnvelope
	// photos are the objects of the identity bucket, by path.
	photos map[string][]byte
}

// NewUpstream starts the fake server (closed with the test).
func NewUpstream(t testing.TB) *Upstream {
	u := &Upstream{Items: map[string]clients.Item{}, Files: map[string]File{}, status: map[string]int{}, tokens: map[string]string{},
		envelopes: map[string]*signing.Envelope{}, requests: map[string]signing.NewEnvelope{},
		photos: map[string][]byte{}}
	u.Members = map[string]string{Admin: "Grace Hopper", Member: "Ada Lovelace", Other: "Alan Turing"}
	srv := httptest.NewServer(http.HandlerFunc(u.serve))
	t.Cleanup(srv.Close)
	u.URL = srv.URL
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
	u.status[prefix] = status
}

// Token returns the principal token last received by a service, and whether it was called.
func (u *Upstream) Token(service string) (token string, called bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	token, called = u.tokens[service]
	return token, called
}

func (u *Upstream) serve(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if u.OnItem != nil && strings.HasPrefix(p, "/v1/inventory/items/") {
		u.OnItem()
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	for prefix, st := range u.status {
		if st != 0 && strings.HasPrefix(p, prefix) {
			w.WriteHeader(st)
			return
		}
	}
	service := ""
	switch {
	case strings.HasPrefix(p, "/v1/inventory/"):
		service = "inventory"
		u.inventory(w, p)
	case strings.HasPrefix(p, "/v1/files/"), strings.HasPrefix(p, "/internal/v1/files/"):
		service = "files"
		u.files(w, r)
	case p == "/v1/members/directory":
		service = "members"
		u.directory(w, r.URL.Query().Get("ids"))
	case strings.HasPrefix(p, "/"+Bucket+"/"):
		u.bucket(w, r)
	case strings.HasPrefix(p, "/internal/v1/envelopes"):
		service = "signatures"
		u.signatures(w, r)
	default:
		service = "vision"
		u.vision(w, r)
	}
	u.tokens[service] = r.Header.Get(principal.Header)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (u *Upstream) inventory(w http.ResponseWriter, p string) {
	for _, it := range u.Items {
		if p == "/v1/inventory/items/"+it.ID || p == "/v1/inventory/resolve/"+it.ShortCode {
			writeJSON(w, it)
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
}

func (u *Upstream) directory(w http.ResponseWriter, id string) {
	items := []map[string]string{}
	if name, ok := u.Members[id]; ok {
		items = append(items, map[string]string{"id": id, "display_name": name})
	}
	writeJSON(w, map[string]any{"items": items})
}

func (u *Upstream) files(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/internal"), "/v1/files/")
	id, sub, _ := strings.Cut(rest, "/")
	f, ok := u.Files[id]
	switch {
	case !ok:
		w.WriteHeader(http.StatusNotFound)
	case r.Method == http.MethodDelete:
		delete(u.Files, id)
		w.WriteHeader(http.StatusNoContent)
	case sub == "content":
		_, _ = w.Write(f.Data)
	default:
		writeJSON(w, map[string]any{"id": id, "owner": f.Owner})
	}
}

func (u *Upstream) vision(w http.ResponseWriter, r *http.Request) {
	field := ""
	if mr, err := r.MultipartReader(); err == nil {
		if form, err := mr.ReadForm(1 << 20); err == nil {
			field = strings.Join(slices.Collect(maps.Keys(form.File)), ",")
		}
	}
	switch r.URL.Path + " " + field {
	case "/v1/extract/identity image":
		writeJSON(w, u.Identity)
	case "/v1/detect/qr images":
		writeJSON(w, map[string]any{"codes": u.Codes})
	default:
		w.WriteHeader(http.StatusUnprocessableEntity)
	}
}

// S3 returns a client of the fake object storage.
func (u *Upstream) S3() *s3x.Client {
	return s3x.New(s3x.Config{Endpoint: u.URL, Region: "garage", AccessKey: "k", SecretKey: "s"})
}

// Photos returns the sealed identity photos stored.
func (u *Upstream) Photos() [][]byte {
	u.mu.Lock()
	defer u.mu.Unlock()
	return slices.Collect(maps.Values(u.photos))
}

func (u *Upstream) bucket(w http.ResponseWriter, r *http.Request) {
	data, found := u.photos[r.URL.Path]
	switch {
	case r.Method == http.MethodPut:
		u.photos[r.URL.Path], _ = io.ReadAll(r.Body)
	case r.Method == http.MethodDelete:
		delete(u.photos, r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	case !found:
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><Error><Code>NoSuchKey</Code></Error>`)
	default:
		_, _ = w.Write(data)
	}
}
