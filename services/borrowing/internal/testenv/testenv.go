// Package testenv builds a borrowing environment on a test MongoDB with fake upstream
// services (inventory, files, vision, signatures), an in-memory identity bucket and a fake authz.
package testenv

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/blob"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/search"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// Retention delays used by the environment.
const (
	PhotoRetention   = 24 * time.Hour
	ArchiveRetention = 5 * 365 * 24 * time.Hour
	MaxPhotoBytes    = 1 << 20
)

// Env groups the services wired on a fresh database.
type Env struct {
	Store    *store.Store
	Keys     *cryptox.Keyring
	Blobs    *blob.Memory
	Persons  *person.Service
	Sheets   *sheet.Service
	Vision   *clients.Vision
	Upstream *Upstream
	Clock    *Clock
}

// Clock is a settable time source.
type Clock struct {
	mu sync.Mutex
	T  time.Time
}

// Now returns the clock time.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.T
}

// Advance moves the clock forward.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.T = c.T.Add(d)
}

// Logger discards logs.
func Logger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// Signer returns a principal signer with a fixed test key.
func Signer(t testing.TB) *principal.Signer {
	s, err := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	kek, err := cryptox.NewAESKEK(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	up := NewUpstream(t)
	clock := &Clock{T: time.Date(2026, 10, 6, 10, 0, 0, 0, time.UTC)}
	keys := cryptox.NewKeyring(db, kek)
	index := search.New(make([]byte, 32))
	blobs := blob.NewMemory()
	hc := &http.Client{Timeout: 5 * time.Second}
	vision := &clients.Vision{BaseURL: up.Server.URL, HTTP: hc, Signer: Signer(t)}
	persons := &person.Service{
		Store: st, Keys: keys, Blobs: blobs, Index: index, MaxPhotoBytes: MaxPhotoBytes, Log: Logger(),
		PhotoRetention: PhotoRetention, ArchiveRetention: ArchiveRetention, Now: clock.Now,
	}
	sheets := &sheet.Service{
		Store: st, Keys: keys, Persons: persons, Index: index, MaxPhotoBytes: MaxPhotoBytes, Log: Logger(), Now: clock.Now,
		Inventory: &clients.Inventory{BaseURL: up.Server.URL, HTTP: hc},
		Files:     &clients.Files{BaseURL: up.Server.URL, HTTP: hc}, Vision: vision,
		Signatures:     &clients.Signatures{BaseURL: up.Server.URL, HTTP: hc, Signer: Signer(t)},
		SignedRedirect: "https://intranet.example.org/signed?sheet={id}",
	}
	return &Env{Store: st, Keys: keys, Blobs: blobs, Persons: persons, Sheets: sheets, Vision: vision, Upstream: up, Clock: clock}
}

// As returns ctx carrying a user principal and a forwarded token.
func As(userID string) context.Context {
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser, RequestID: "req-1"})
	return principal.WithToken(ctx, "token-"+userID)
}
