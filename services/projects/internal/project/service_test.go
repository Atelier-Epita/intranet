package project_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	pkgids "github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

func status(err error) int { return problem.From(err).Status }

func TestCreateProvisionsRoles(t *testing.T) {
	e := testenv.New(t)
	p := e.Create(t, testenv.Owner, "Costume de scène", "Couture")
	if p.Status != project.StatusDraft || p.Roles.State != project.RolesReady || p.Version != 2 ||
		!slices.Equal(p.MemberIDs, []string{testenv.Owner}) {
		t.Fatalf("created %+v", p)
	}
	mgr, ok := e.Roles.Named(p.ID, project.RoleManager)
	part, ok2 := e.Roles.Named(p.ID, project.RoleParticipant)
	if !ok || !ok2 || p.Roles.ManagerID != mgr.ID || p.Roles.ParticipantID != part.ID {
		t.Fatalf("roles %+v", p.Roles)
	}
	if !slices.Equal(e.Roles.Assigned[mgr.ID], []string{testenv.Owner}) || mgr.Grants[0].Resource != p.GrantPattern() ||
		len(part.Grants) != len(project.ParticipantPermissions) {
		t.Fatalf("assignments %v grants %v", e.Roles.Assigned, mgr.Grants)
	}
	if n := len(e.Published(t, project.Topic, project.EventCreated)); n != 1 {
		t.Fatalf("created events %d", n)
	}
	if n := len(e.Audits(t, "projects.project.provision")); n != 1 {
		t.Fatalf("provision audits %d", n)
	}
	// Provisioning again is a no-op.
	calls := e.Roles.Calls
	if _, err := e.Projects.Provision(testenv.Service(), p.ID); err != nil || e.Roles.Calls != calls {
		t.Fatalf("re-provision: %v %d", err, e.Roles.Calls)
	}
}

func TestProvisioningRetries(t *testing.T) {
	e := testenv.New(t)
	e.Roles.Fail = true
	p := e.Create(t, testenv.Owner, "Atelier bois")
	if p.Roles.State != project.RolesPending || p.Roles.Attempts != 1 || p.Roles.LastError != "unavailable" ||
		p.Roles.NextAttemptAt == nil || !p.Roles.NextAttemptAt.Equal(e.Clock.Now().Add(30*time.Second)) {
		t.Fatalf("pending %+v", p.Roles)
	}
	if recs := e.Audits(t, "projects.project.provision"); len(recs) != 1 || recs[0].Outcome != audit.Failure {
		t.Fatalf("failure audit %+v", recs)
	}
	ctx := testenv.Service()
	if n, err := e.Projects.ProvisionDue(ctx); err != nil || n != 0 {
		t.Fatalf("not due yet: %d %v", n, err)
	}
	e.Clock.Advance(time.Minute)
	if n, _ := e.Projects.ProvisionDue(ctx); n != 0 || e.Reload(t, p.ID).Roles.Attempts != 2 {
		t.Fatal("second failure not recorded")
	}
	// A role created by a previous partial attempt is reused.
	e.Roles.Fail = false
	pre, _ := e.Roles.CreateProjectRole(ctx, "paris", p.ID, clientsInput(project.RoleManager))
	e.Clock.Advance(2 * time.Hour)
	if n, err := e.Projects.ProvisionDue(ctx); err != nil || n != 1 {
		t.Fatalf("due: %d %v", n, err)
	}
	got := e.Reload(t, p.ID)
	if got.Roles.State != project.RolesReady || got.Roles.ManagerID != pre.ID || got.Roles.Attempts != 3 {
		t.Fatalf("ready %+v", got.Roles)
	}
	if _, err := e.Projects.Provision(ctx, "nope"); status(err) != http.StatusNotFound {
		t.Fatalf("unknown project: %v", err)
	}
}

func TestUpdateStatusDelete(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Owner)
	p := e.Create(t, testenv.Owner, "Robe")
	name, tags := "Robe longue", []string{"mode"}
	p, err := e.Projects.Update(ctx, p, project.Patch{Name: &name, Tags: &tags})
	if err != nil || p.Name != name || !slices.Contains(p.SearchTerms, "longue") {
		t.Fatalf("update %+v %v", p, err)
	}
	description, customer := "En lin", "01JCQSTM0R0000000000000002"
	p, err = e.Projects.Update(ctx, p, project.Patch{Description: &description, CustomerID: &customer})
	if got := e.Reload(t, p.ID); err != nil || got.Description != description || got.CustomerID != customer || got.Name != name {
		t.Fatalf("update of the other fields %+v %v", got, err)
	}
	same, err := e.Projects.Update(ctx, p, project.Patch{Name: &name})
	if err != nil || same.Version != p.Version {
		t.Fatal("no-op update saved")
	}
	empty := ""
	if _, err := e.Projects.Update(ctx, p, project.Patch{Name: &empty}); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("invalid update %v", err)
	}
	if _, err := e.Projects.Update(ctx, project.Project{ID: p.ID, SiteID: "paris", Name: "x", Version: 1}, project.Patch{Name: &name}); status(err) != http.StatusConflict {
		t.Fatalf("stale update %v", err)
	}
	if _, err := e.Projects.ChangeStatus(ctx, p, project.StatusClosed); status(err) != http.StatusConflict {
		t.Fatalf("invalid transition %v", err)
	}
	if _, err := e.Projects.ChangeStatus(ctx, p, "nope"); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("unknown status %v", err)
	}
	if p, err = e.Projects.ChangeStatus(ctx, p, project.StatusOngoing); err != nil || p.StatusChangedAt == nil {
		t.Fatalf("status %v", err)
	}
	if evs := e.Published(t, project.Topic, project.EventStatusChanged); len(evs) != 1 {
		t.Fatalf("status events %d", len(evs))
	}
	if err := e.Projects.Delete(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Projects.Load(ctx, p.ID); status(err) != http.StatusNotFound {
		t.Fatal("deleted project loaded")
	}
	if _, err := e.Projects.Load(ctx, "bad id"); status(err) != http.StatusNotFound {
		t.Fatal("bad id")
	}
}

func TestPrepareRequiresUser(t *testing.T) {
	e := testenv.New(t)
	key := principal.WithContext(context.Background(), principal.Principal{ID: "k", Kind: principal.KindAPIKey, OwnerKind: principal.OwnerProject})
	if _, err := e.Projects.Prepare(key, project.Input{Name: "x", SiteID: "paris"}); status(err) != http.StatusForbidden {
		t.Fatalf("project key creation: %v", err)
	}
	if _, err := e.Projects.Prepare(testkit.As(testenv.Owner), project.Input{Name: "x", SiteID: "Bad"}); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("bad site: %v", err)
	}
}

func TestList(t *testing.T) {
	e := testenv.New(t)
	a := e.Create(t, testenv.Owner, "Perceuse murale", "bois")
	b := e.Create(t, testenv.Member, "Robe", "couture")
	ctx := context.Background()
	ids := func(f project.Filter) []string {
		t.Helper()
		ps, err := e.Projects.List(ctx, f, "", 10)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range ps {
			out = append(out, p.ID)
		}
		return out
	}
	if got := ids(project.Filter{UserID: testenv.Owner}); !slices.Equal(got, []string{a.ID}) {
		t.Fatalf("own %v", got)
	}
	if got := ids(project.Filter{UserID: testenv.Stranger}); len(got) != 0 {
		t.Fatalf("stranger %v", got)
	}
	if got := ids(project.Filter{Scope: authzclient.Scope{Sites: []string{"paris"}}}); len(got) != 2 {
		t.Fatalf("site scope %v", got)
	}
	if got := ids(project.Filter{Scope: authzclient.Scope{Projects: []string{b.ID}}}); !slices.Equal(got, []string{b.ID}) {
		t.Fatalf("project scope %v", got)
	}
	if got := ids(project.Filter{Scope: authzclient.Scope{All: true}, Query: "perc mur"}); !slices.Equal(got, []string{a.ID}) {
		t.Fatalf("search %v", got)
	}
	if got := ids(project.Filter{Scope: authzclient.Scope{All: true}, Tag: "couture", Status: project.StatusDraft, Site: "paris"}); !slices.Equal(got, []string{b.ID}) {
		t.Fatalf("tag %v", got)
	}
	if got := ids(project.Filter{Mine: true, UserID: testenv.Member}); !slices.Equal(got, []string{b.ID}) {
		t.Fatalf("mine %v", got)
	}
}

func TestPurge(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Owner)
	p := e.Create(t, testenv.Owner, "Ancien")
	if _, err := e.Work.CreateProduct(ctx, p, productInput("Chaise")); err != nil {
		t.Fatal(err)
	}
	if err := e.Projects.Delete(ctx, e.Reload(t, p.ID)); err != nil {
		t.Fatal(err)
	}
	svc := testenv.Service()
	if n, err := e.Projects.PurgeDue(svc); err != nil || n != 0 {
		t.Fatalf("early purge %d %v", n, err)
	}
	e.Clock.Advance(testenv.PurgeDelay + time.Minute)
	e.Roles.Fail = true
	if n, err := e.Projects.PurgeDue(svc); err != nil || n != 0 {
		t.Fatalf("purge without authz %d %v", n, err)
	}
	e.Roles.Fail = false
	if n, err := e.Projects.PurgeDue(svc); err != nil || n != 1 || len(e.Roles.Deleted) != 2 {
		t.Fatalf("purge %d %v %v", n, err, e.Roles.Deleted)
	}
	if n, _ := e.Store.Products.CountDocuments(ctx, map[string]any{}); n != 0 {
		t.Fatal("products kept")
	}
}

// TestDeletedProjectLosesItsKeys: at the deletion, or as soon as authz answers, and once more at the purge.
func TestDeletedProjectLosesItsKeys(t *testing.T) {
	e := testenv.New(t)
	ctx, svc := testkit.As(testenv.Owner), testenv.Service()
	a, b, live := e.Create(t, testenv.Owner, "A"), e.Create(t, testenv.Owner, "B"), e.Create(t, testenv.Owner, "C")
	if err := e.Projects.Delete(ctx, e.Reload(t, a.ID)); err != nil || !slices.Equal(e.Roles.Revoked, []string{a.ID}) {
		t.Fatalf("deletion %v %v", err, e.Roles.Revoked)
	}
	e.Roles.Fail = true
	if err := e.Projects.Delete(ctx, e.Reload(t, b.ID)); err != nil {
		t.Fatal(err)
	}
	if n, err := e.Projects.RevokeKeysDue(svc); err != nil || n != 0 {
		t.Fatalf("without authz %d %v", n, err)
	}
	e.Roles.Fail = false
	if n, err := e.Projects.RevokeKeysDue(svc); err != nil || n != 1 || !slices.Equal(e.Roles.Revoked, []string{a.ID, b.ID}) {
		t.Fatalf("retry %d %v %v", n, err, e.Roles.Revoked)
	}
	if n, err := e.Projects.RevokeKeysDue(svc); err != nil || n != 0 {
		t.Fatalf("done twice %d %v", n, err)
	}
	e.Clock.Advance(testenv.PurgeDelay + time.Minute)
	if n, err := e.Projects.PurgeDue(svc); err != nil || n != 2 || len(e.Roles.Revoked) != 4 || slices.Contains(e.Roles.Revoked, live.ID) {
		t.Fatalf("purge %d %v %v", n, err, e.Roles.Revoked)
	}
}

func TestProjectCreatedFromAnOrder(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Owner)
	const order = "01JCQSTM0R0000000000000001"
	p, err := e.Projects.Prepare(ctx, project.Input{Name: "Commande C-PARIS-2026-0001", SiteID: "paris", OrderID: order})
	if err == nil {
		p, err = e.Projects.Create(ctx, p)
	}
	if err != nil || p.OrderID != order {
		t.Fatalf("created %+v %v", p, err)
	}
	got, err := e.Projects.Load(ctx, p.ID)
	if err != nil || got.OrderID != order {
		t.Fatalf("stored %+v %v", got, err)
	}
	evs := e.Published(t, project.Topic, project.EventCreated)
	var data project.CreatedData
	if len(evs) != 1 || evs[0].Decode(&data) != nil || data.OrderID != order {
		t.Fatalf("created event %+v", evs)
	}
	_, err = e.Projects.Prepare(ctx, project.Input{Name: "x", SiteID: "paris", OrderID: "nope"})
	if problem.From(err).Fields["order_id"] != "invalid" {
		t.Fatalf("invalid order accepted: %v", err)
	}
}

// TestStoreOutage: a store failure is reported as such, so that events are retried and projects are
// not taken for missing.
func TestStoreOutage(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Owner)
	p := e.Create(t, testenv.Owner, "Robe")
	if err := e.Store.Client.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}
	s := e.Projects
	for name, call := range map[string]func() error{
		"load":          func() error { _, err := s.Load(ctx, p.ID); return err },
		"list":          func() error { _, err := s.List(ctx, project.Filter{Mine: true, UserID: p.OwnerID}, "", 10); return err },
		"create":        func() error { _, err := s.Create(ctx, p); return err },
		"delete":        func() error { return s.Delete(ctx, p) },
		"provision job": func() error { _, err := s.ProvisionDue(ctx); return err },
		"keys job":      func() error { _, err := s.RevokeKeysDue(ctx); return err },
		"purge job":     func() error { _, err := s.PurgeDue(ctx); return err },
		"erasure":       func() error { return s.EraseMember(ctx, testenv.Member) },
		"role":          func() error { return s.RoleChanged(ctx, project.RoleEvent{ID: "R", Scope: "project", ProjectID: p.ID}) },
		"global role":   func() error { return s.RoleChanged(ctx, project.RoleEvent{ID: "R", Scope: "global"}) },
		"assignment": func() error {
			return s.AssignmentChanged(ctx, project.Assignment{ID: "A", RoleID: "R", SubjectKind: "user", SubjectID: testenv.Member})
		},
		"members": func() error { return s.SyncMembers(ctx, p.ID) },
	} {
		if err := call(); status(err) != http.StatusServiceUnavailable {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSoldProjectStartsInProgress(t *testing.T) {
	env, ctx := testenv.New(t), testkit.As(testenv.Owner)
	p, err := env.Projects.Prepare(ctx, project.Input{Name: "Vente", SiteID: "paris", OrderID: pkgids.New()})
	if err == nil {
		p, err = env.Projects.Create(ctx, p)
	}
	if err != nil || p.Status != project.StatusOngoing {
		t.Fatalf("%+v %v", p, err)
	}
	evs := env.Published(t, project.Topic, project.EventCreated)
	var d project.CreatedData
	if len(evs) != 1 || evs[0].Decode(&d) != nil || d.Status != project.StatusOngoing || len(env.Audits(t, "projects.project.create")) != 1 {
		t.Fatalf("events %+v, data %+v", evs, d)
	}
	if p, err = env.Projects.ChangeStatus(ctx, p, project.StatusDelivered); err != nil || p.Status != project.StatusDelivered {
		t.Fatalf("%+v %v", p, err)
	}
}
