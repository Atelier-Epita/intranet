// Package testenv builds a borrowing environment on a test MongoDB with fake upstream services
// (inventory, files, vision, signatures, S3).
package testenv

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/blindindex"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/blob"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// Settings of the environment.
const (
	PhotoRetention   = 24 * time.Hour
	ArchiveRetention = 5 * 365 * 24 * time.Hour
	SignedYears      = 5
	MaxPhotoBytes    = 1 << 20
	Bucket           = "atelier-identity"
)

// Env groups the services wired on a fresh database.
type Env struct {
	testkit.Outbox
	Store    *store.Store
	Persons  *person.Service
	Sheets   *sheet.Service
	Upstream *Upstream
	Clock    *testkit.Clock
}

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
	clock := testkit.NewClock(time.Date(2026, 10, 6, 10, 0, 0, 0, time.UTC))
	keys, index, blobs := cryptox.NewKeyring(db, kek), blindindex.New(make([]byte, 32)), &blob.S3{Client: up.S3(), Bucket: Bucket, MaxBytes: 3 * MaxPhotoBytes}
	persons := &person.Service{
		Store: st, Keys: keys, Blobs: blobs, Index: index, MaxPhotoBytes: MaxPhotoBytes, Log: testkit.Logger(),
		PhotoRetention: PhotoRetention, ArchiveRetention: ArchiveRetention, Now: clock.Now,
	}
	sheets := &sheet.Service{
		Store: st, Keys: keys, Persons: persons, Index: index, Log: testkit.Logger(), Now: clock.Now,
		Inventory: clients.NewInventory(up.URL), Files: svcclient.NewFiles(up.URL, MaxPhotoBytes),
		Members: clients.NewMembers(up.URL), Signed: clients.NewSignedFiles(up.URL, Signer(t)), SignedYears: SignedYears,
		Vision: clients.NewVision(up.URL, Signer(t)), Signatures: signing.New(up.URL, "borrowing", Signer(t)),
		SignedRedirect: "https://intranet.example.org/signed?sheet={id}",
	}
	return &Env{Outbox: testkit.Outbox{DB: db}, Store: st, Persons: persons, Sheets: sheets, Upstream: up, Clock: clock}
}

// Service returns a context carrying the borrowing service principal.
func Service() context.Context {
	return principal.ServiceContext(context.Background(), store.Service)
}
