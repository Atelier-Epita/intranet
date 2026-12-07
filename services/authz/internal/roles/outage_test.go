package roles_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

// TestStoreOutage checks that every operation reports a database outage instead of succeeding.
func TestStoreOutage(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	r, err := e.Roles.Create(ctx, roles.Input{Name: "Lab"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Mongo.Disconnect(context.Background()); err != nil {
		t.Fatal(err)
	}
	sub := []roles.Subject{{Kind: model.SubjectUser, ID: "u1"}}
	desc := "x"
	for name, call := range map[string]func() error{
		"get":    func() error { _, err := e.Roles.Get(ctx, r.ID); return err },
		"create": func() error { _, err := e.Roles.Create(ctx, roles.Input{Name: "Other"}, false); return err },
		"update": func() error { _, err := e.Roles.Update(ctx, r.ID, roles.Patch{Description: &desc}); return err },
		"grants": func() error { _, err := e.Roles.ReplaceGrants(ctx, r.ID, nil); return err },
		"delete": func() error { return e.Roles.Delete(ctx, r.ID) },
		"list":   func() error { _, err := e.Roles.List(ctx, store.RoleFilter{}, "", 10); return err },
		"assign": func() error { _, err := e.Roles.Assign(ctx, r.ID, sub, model.SourceManual); return err },
		"unassign": func() error {
			_, err := e.Roles.Unassign(ctx, r.ID, sub, "")
			return err
		},
		"remove subject": func() error { return e.Roles.RemoveSubject(ctx, model.SubjectUser, "u1") },
		"assignments": func() error {
			_, err := e.Roles.Assignments(ctx, store.AssignmentFilter{}, "", 10)
			return err
		},
		"holds project role": func() error {
			_, err := e.Roles.HoldsProjectRole(ctx, model.SubjectUser, "u1", "p1")
			return err
		},
	} {
		if err := call(); err == nil {
			t.Errorf("%s: no error during outage", name)
		}
	}
}
