package tuples_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/authz/internal/tuples"
)

type failingWriter struct{ applied, reconciled atomic.Int64 }

func (f *failingWriter) Apply(context.Context, []schema.Tuple, []schema.Tuple) error {
	f.applied.Add(1)
	return errors.New("down")
}

func (f *failingWriter) Reconcile(context.Context, []schema.Tuple) (int, int, error) {
	f.reconciled.Add(1)
	return 0, 0, nil
}

type emptySource struct{ err error }

func (e emptySource) AllRoles(context.Context) ([]model.Role, error) { return nil, e.err }
func (emptySource) FindAssignments(context.Context, store.AssignmentFilter) ([]model.Assignment, error) {
	return nil, nil
}
func (emptySource) FindKeys(context.Context, store.KeyFilter) ([]model.APIKey, error) {
	return nil, nil
}

func TestApplyFailureSchedulesReconcile(t *testing.T) {
	w := &failingWriter{}
	s := tuples.New(w, emptySource{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.Apply(context.Background(), nil, nil)
	s.Apply(context.Background(), []schema.Tuple{{}}, nil)
	if w.applied.Load() != 1 {
		t.Fatalf("applied: %d", w.applied.Load())
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- s.Run(ctx, time.Hour) }()
	deadline := time.Now().Add(5 * time.Second)
	for w.reconciled.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil || w.reconciled.Load() == 0 {
		t.Fatalf("kick did not reconcile: %v %d", err, w.reconciled.Load())
	}
	if err := tuples.New(w, emptySource{err: errors.New("x")}, slog.Default()).Reconcile(context.Background()); err == nil {
		t.Fatal("source error must surface")
	}
}

func TestReconcile(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	r, _ := e.Roles.Create(ctx, roles.Input{Name: "R", Grants: []model.Grant{{Permission: "inventory.item.read", Resource: "atl:inventory:*:item/*"}}}, false)
	_, _ = e.Roles.Assign(ctx, r.ID, []roles.Subject{{Kind: model.SubjectUser, ID: "u1"}}, model.SourceManual)
	_, _, _ = e.Keys.Create(ctx, principal.OwnerUser, "u1", apikeys.Input{Name: "k",
		Grants: []model.Grant{{Permission: "inventory.item.read", Resource: "atl:inventory:paris:item/*"}}})
	want, err := e.Sync.Desired(ctx)
	if err != nil || len(want) != 3 {
		t.Fatalf("desired: %d %v", len(want), err)
	}
	// Drift: an unknown tuple appears and a desired one disappears.
	stray := schema.MembershipTuple(r, model.SubjectUser, "intruder")
	if err := e.Permify.Apply(ctx, []schema.Tuple{stray}, want[:1]); err != nil {
		t.Fatal(err)
	}
	if err := e.Sync.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if add, del, err := e.Permify.Reconcile(ctx, want); err != nil || add != 0 || del != 0 {
		t.Fatalf("not reconciled: %d %d %v", add, del, err)
	}
}
