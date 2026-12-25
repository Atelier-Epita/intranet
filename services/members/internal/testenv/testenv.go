// Package testenv builds a members environment on a test MongoDB with recording fakes.
package testenv

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/signing/signingtest"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/members/internal/agreement"
	"github.com/Atelier-Epita/intranet/services/members/internal/history"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

// Domain is the Workspace domain used in tests.
const Domain = "test.example"

// Env groups the services wired on a fresh database.
type Env struct {
	testkit.Outbox
	Store      *store.Store
	Keys       *cryptox.Keyring
	Members    *member.Service
	Membership *membership.Service
	Trainings  *training.Service
	Documents  *agreement.Service
	Files      *Files
	Signatures *signingtest.Server
	History    *history.Service
	Workspace  *Workspace
	Directory  *Directory
	Clock      *testkit.Clock
}

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	ctx := context.Background()
	st := store.New(client, db)
	if err := st.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	kek, err := cryptox.NewAESKEK(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(time.Date(2026, 10, 6, 12, 0, 0, 0, time.UTC))
	e := &Env{
		Outbox: testkit.Outbox{DB: db}, Store: st, Keys: cryptox.NewKeyring(db, kek), Workspace: NewWorkspace(), Directory: NewDirectory(), Clock: clock,
	}
	e.Membership = &membership.Service{Store: st, StartMonth: time.September, Log: testkit.Logger(), Now: clock.Now}
	if err := e.Membership.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	e.Members = &member.Service{
		Store: st, Keys: e.Keys, Workspace: e.Workspace, Directory: e.Directory, Membership: e.Membership,
		Domain: Domain, PurgeDelay: 15 * 24 * time.Hour, ProvisioningTTL: 30 * 24 * time.Hour,
		DefaultStatus: "active", Log: testkit.Logger(), Now: clock.Now,
	}
	e.Trainings = &training.Service{Store: st, Now: clock.Now}
	e.Files, e.Signatures = NewFiles(t), signingtest.New(t)
	e.Documents = &agreement.Service{Store: st, Members: e.Members, Files: svcclient.NewFiles(e.Files.URL, agreement.MaxPDFBytes),
		Signing: signing.New(e.Signatures.URL, store.Service, signingtest.Signer(t)), Redirect: "https://intranet.example/signed", Log: testkit.Logger(), Now: clock.Now}
	e.History = &history.Service{Sources: history.Sources(st)}
	return e
}

// As returns ctx carrying a user principal.
func As(userID string) context.Context { return testkit.As(userID) }
