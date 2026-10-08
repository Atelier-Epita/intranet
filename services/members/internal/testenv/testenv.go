// Package testenv builds a members environment on a test MongoDB with recording fakes.
package testenv

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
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
	Store      *store.Store
	Keys       *cryptox.Keyring
	Members    *member.Service
	Membership *membership.Service
	Trainings  *training.Service
	History    *history.Service
	Workspace  *Workspace
	Directory  *Directory
	Clock      *Clock
}

// Clock is a settable time source.
type Clock struct{ T time.Time }

// Now returns the clock time.
func (c *Clock) Now() time.Time { return c.T }

// Logger discards logs.
func Logger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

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
	clock := &Clock{T: time.Date(2026, 10, 6, 12, 0, 0, 0, time.UTC)}
	e := &Env{
		Store: st, Keys: cryptox.NewKeyring(db, kek), Workspace: NewWorkspace(), Directory: NewDirectory(), Clock: clock,
	}
	e.Membership = &membership.Service{Store: st, StartMonth: time.September, Log: Logger(), Now: clock.Now}
	if err := e.Membership.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	e.Members = &member.Service{
		Store: st, Keys: e.Keys, Workspace: e.Workspace, Directory: e.Directory, Membership: e.Membership,
		Domain: Domain, PurgeDelay: 15 * 24 * time.Hour, DefaultStatus: "active", Log: Logger(), Now: clock.Now,
	}
	e.Trainings = &training.Service{Store: st, Now: clock.Now}
	e.History = &history.Service{Sources: history.Sources(st)}
	return e
}

// As returns ctx carrying a user principal.
func As(userID string) context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser})
}
