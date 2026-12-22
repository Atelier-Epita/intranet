package store_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

func TestProjectSite(t *testing.T) {
	e := testenv.New(t, "")
	var logs bytes.Buffer
	e.Store.Log = slog.New(slog.NewTextHandler(&logs, nil))
	create := func(ctx context.Context, name, site string) model.Role {
		t.Helper()
		r, err := e.Roles.Create(ctx, roles.Input{Name: name, Scope: model.ScopeProject, ProjectID: "p1", Grants: []model.Grant{
			{Permission: "projects.file.read", Resource: "atl:projects:" + site + ":project/p1/*"}}}, false)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	want := func(st *store.Store, site string) {
		t.Helper()
		if got, err := st.ProjectSite(t.Context(), "p1"); err != nil || got != site {
			t.Fatalf("site %q %v, want %q", got, err, site)
		}
	}
	want(e.Store, "")
	if logs.Len() > 0 {
		t.Fatalf("unknown project reported: %s", &logs)
	}

	// Roles written by managers and other services are not trusted; the operator is told once.
	create(testenv.Admin(), "Gestion", "paris")
	create(testenv.As("projects", principal.KindUser), "User", "paris")
	create(testenv.As("inventory", principal.KindService), "Service", "paris")
	want(e.Store, "")
	want(e.Store, "")
	if n := strings.Count(logs.String(), "project=p1"); n != 1 {
		t.Fatalf("%d warnings: %s", n, &logs)
	}

	// Creating a default role again repairs the project without a restart.
	r := create(testenv.As(store.ProjectIssuer, principal.KindService), "Participant", "strasbourg")
	want(e.Store, "strasbourg")

	// Neither edited grants nor deleted roles (a purged project) change the answer, cached or not.
	if _, err := e.Roles.ReplaceGrants(testenv.Admin(), r.ID, []model.Grant{
		{Permission: "projects.file.read", Resource: "atl:projects:paris:project/p1/*"}}); err != nil {
		t.Fatal(err)
	}
	fresh := func() *store.Store { return store.New(e.Mongo, e.Store.DB) }
	want(fresh(), "strasbourg")
	if err := e.Roles.Delete(testenv.Admin(), r.ID); err != nil {
		t.Fatal(err)
	}
	want(fresh(), "strasbourg")

	_ = e.Mongo.Disconnect(context.Background())
	want(e.Store, "strasbourg") // cached
	if _, err := fresh().ProjectSite(context.Background(), "p1"); err == nil {
		t.Fatal("outage read as an unknown project")
	}
}
