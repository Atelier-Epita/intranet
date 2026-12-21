package member_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/provision"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

const admin = "00000000-0000-4000-8000-000000000001"

func code(err error) string {
	if err == nil {
		return ""
	}
	return problem.From(err).Code
}

func create(t *testing.T, e *testenv.Env, in member.Input) member.View {
	t.Helper()
	res, err := e.Members.Create(testenv.As(admin), in)
	if err != nil || res.Member == nil {
		t.Fatalf("create: %v %+v", err, res.Provisioning)
	}
	return *res.Member
}

func TestCreate(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	v := create(t, e, member.Input{FirstName: "Élodie", LastName: "Dupont-Martin", PersonalEmail: "elo@perso.fr",
		Phone: "+33 6 12 34 56 78", BirthDate: "2001-02-03", Poles: []string{"tech"}, SiteIDs: []string{"paris"}})
	if v.WorkspaceEmail != "elodie.dupont-martin@"+testenv.Domain || v.Status != "active" || v.Locale != "fr" ||
		v.DisplayName != "Élodie Dupont-Martin" || v.Private == nil || v.Private.Phone != "+33 6 12 34 56 78" {
		t.Fatalf("view: %+v %+v", v, v.Private)
	}
	if e.Directory.Links[v.ID] == "" || e.Workspace.Users[v.WorkspaceEmail] == "" {
		t.Fatal("accounts not provisioned/linked")
	}
	// PII is sealed at rest in events and private fields of the state.
	raw, _ := e.Store.DB.Collection("events").Find(ctx, bson.D{{Key: "aggregate_id", Value: v.ID}})
	var evs []bson.M
	_ = raw.All(ctx, &evs)
	if len(evs) != 1 || strings.Contains(bsonString(evs), "elo@perso.fr") || strings.Contains(bsonString(evs), "Dupont") {
		t.Fatalf("event leaks PII: %v", evs)
	}
	var state bson.M
	_ = e.Store.Members.FindOne(ctx, bson.D{{Key: "_id", Value: v.ID}}).Decode(&state)
	if strings.Contains(bsonString(state), "elo@perso.fr") || strings.Contains(bsonString(state), "2001-02-03") {
		t.Fatal("private fields stored in clear")
	}
	terms, _ := e.Membership.ListTerms(ctx, v.ID, "", 10)
	if len(terms) != 1 || terms[0].Year != 2026 || terms[0].Source != "join" {
		t.Fatalf("term: %+v", terms)
	}
	// Homonym gets a numbered address; a taken Workspace address is skipped.
	e.Workspace.Taken["elodie.dupont-martin2@"+testenv.Domain] = true
	v2 := create(t, e, member.Input{FirstName: "Elodie", LastName: "Dupont Martin", Status: "board", Locale: "en"})
	if v2.WorkspaceEmail != "elodie.dupont-martin3@"+testenv.Domain || v2.Status != "board" {
		t.Fatalf("homonym: %s", v2.WorkspaceEmail)
	}
	if _, err := e.Members.Create(ctx, member.Input{FirstName: "", LastName: "x", Poles: []string{"cuisine"}}); code(err) != "validation_failed" {
		t.Fatalf("validation: %v", err)
	}
	if _, err := e.Members.Create(ctx, member.Input{FirstName: "a", LastName: "b", Status: "nope"}); code(err) != "validation_failed" {
		t.Fatalf("status: %v", err)
	}
	e.Workspace.FailExists = errors.New("down")
	if _, err := e.Members.Create(ctx, member.Input{FirstName: "a", LastName: "b"}); code(err) != "unavailable" {
		t.Fatalf("workspace down: %v", err)
	}
}

func bsonString(v any) string {
	b, _ := bson.MarshalExtJSON(bson.M{"v": v}, false, false)
	return string(b)
}

func TestProvisioningRetry(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	for _, step := range []struct {
		code string
		set  func(error)
	}{
		{"workspace_failed", func(err error) { e.Workspace.FailCreate = err }},
		{"keycloak_failed", func(err error) { e.Directory.FailCreate = err }},
		{"keycloak_link_failed", func(err error) { e.Directory.FailLink = err }},
	} {
		step.set(errors.New("down"))
		res, err := e.Members.Create(ctx, member.Input{FirstName: "Paul", LastName: step.code})
		if err != nil || res.Provisioning == nil || res.Provisioning.Error != step.code ||
			res.Provisioning.State != member.StateFailed || res.Provisioning.FirstName != "Paul" {
			t.Fatalf("%s: %v %+v", step.code, err, res)
		}
		ps, _ := e.Members.ListProvisionings(ctx, "", 10)
		if len(ps) != 1 {
			t.Fatalf("list: %d", len(ps))
		}
		again, _ := e.Members.Retry(ctx, res.Provisioning.ID)
		if again.Provisioning == nil || again.Provisioning.Attempts != 2 {
			t.Fatalf("retry still failing: %+v", again)
		}
		step.set(nil)
		done, err := e.Members.Retry(ctx, res.Provisioning.ID)
		if err != nil || done.Member == nil || done.InitialPassword == "" {
			t.Fatalf("retry: %v %+v", err, done)
		}
		if ps, _ := e.Members.ListProvisionings(ctx, "", 10); len(ps) != 0 {
			t.Fatal("provisioning not cleaned up")
		}
	}
	if _, err := e.Members.Retry(ctx, "missing"); code(err) != "provisioning_not_found" {
		t.Fatalf("missing: %v", err)
	}
}

func TestUpdateAndStatus(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	v := create(t, e, member.Input{FirstName: "Ana", LastName: "Lopez", Phone: "0612345678"})
	s := func(x string) *string { return &x }
	poles := []string{"bike", "textile"}
	u, err := e.Members.Update(ctx, v.ID, member.Patch{DisplayName: s("Ana L."), Phone: s("0700000000"),
		Pronouns: s("elle"), Locale: s("en"), AvatarKey: s("avatars/a.webp"), Poles: &poles, FirstName: s("Anna")})
	if err != nil || u.DisplayName != "Ana L." || u.Private.Phone != "0700000000" || u.FirstName != "Anna" || len(u.Poles) != 2 {
		t.Fatalf("update: %v %+v", err, u)
	}
	if same, err := e.Members.Update(ctx, v.ID, member.Patch{DisplayName: s("Ana L.")}); err != nil || same.DisplayName != "Ana L." {
		t.Fatalf("noop: %v", err)
	}
	if _, err := e.Members.Update(ctx, v.ID, member.Patch{PersonalEmail: s("bad")}); code(err) != "validation_failed" {
		t.Fatalf("invalid: %v", err)
	}
	if _, err := e.Members.Update(ctx, "nope", member.Patch{}); code(err) != "member_not_found" {
		t.Fatalf("missing: %v", err)
	}
	st, err := e.Members.ChangeStatus(ctx, v.ID, "alumni")
	if err != nil || st.Status != "alumni" {
		t.Fatalf("status: %v", err)
	}
	if _, err := e.Members.ChangeStatus(ctx, v.ID, "alumni"); err != nil {
		t.Fatalf("same status: %v", err)
	}
	if _, err := e.Members.ChangeStatus(ctx, v.ID, "nope"); code(err) != "validation_failed" {
		t.Fatalf("unknown status: %v", err)
	}
	hist, err := e.History.History(ctx, v.ID, nil, 50)
	kinds := map[string]bool{}
	for _, h := range hist {
		kinds[h.Kind] = true
	}
	if err != nil || !kinds["member_created"] || !kinds["profile_updated"] || !kinds["status_changed"] || !kinds["membership_term"] {
		t.Fatalf("history: %v %v", err, kinds)
	}
}

func TestDepartureAndErasure(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	v := create(t, e, member.Input{FirstName: "Léa", LastName: "Petit", PersonalEmail: "lea@perso.fr"})
	e.Directory.FailEnable = errors.New("down")
	if _, err := e.Members.Delete(ctx, v.ID); code(err) != "unavailable" {
		t.Fatalf("provider down: %v", err)
	}
	e.Directory.FailEnable = nil
	if _, err := e.Members.Restore(ctx, v.ID); code(err) != "member_not_deleted" {
		t.Fatalf("restore active: %v", err)
	}
	d, err := e.Members.Delete(ctx, v.ID)
	if err != nil || d.DeletedAt == nil || !d.PurgeAt.Equal(e.Clock.T.Add(15*24*time.Hour)) ||
		!e.Workspace.IsSuspended(v.WorkspaceEmail) || e.Directory.IsEnabled(v.ID) {
		t.Fatalf("delete: %v %+v", err, d)
	}
	if _, err := e.Members.Delete(ctx, v.ID); code(err) != "member_deleted" {
		t.Fatalf("double delete: %v", err)
	}
	if _, err := e.Members.Update(ctx, v.ID, member.Patch{}); code(err) != "member_deleted" {
		t.Fatalf("update deleted: %v", err)
	}
	if list, _ := e.Members.List(ctx, member.Filter{Scope: authzclient.Scope{All: true}}, "", 10); len(list) != 0 {
		t.Fatal("deleted member listed")
	}
	r, err := e.Members.Restore(ctx, v.ID)
	if err != nil || r.DeletedAt != nil || e.Workspace.IsSuspended(v.WorkspaceEmail) || !e.Directory.IsEnabled(v.ID) {
		t.Fatalf("restore: %v", err)
	}
	_, _ = e.Members.Delete(ctx, v.ID)
	if n, err := e.Members.PurgeDue(context.Background()); n != 0 || err != nil {
		t.Fatalf("purged too early: %d %v", n, err)
	}
	e.Clock.T = e.Clock.T.Add(16 * 24 * time.Hour)
	if n, err := e.Members.PurgeDue(context.Background()); n != 1 || err != nil {
		t.Fatalf("purge: %d %v", n, err)
	}
	m, _ := e.Members.Load(ctx, v.ID)
	if m.ErasedAt == nil || m.FirstName != "" || m.WorkspaceEmail != "" || m.PersonalEmail != "" ||
		!strings.HasPrefix(m.DisplayName, "Ancien membre #") {
		t.Fatalf("stub: %+v", m)
	}
	if _, err := e.Keys.OpenString(ctx, v.ID, "v1:AAAA"); err == nil {
		t.Fatal("key not shredded")
	}
	if _, ok := e.Directory.Users[v.ID]; ok {
		t.Fatal("keycloak user kept")
	}
	if terms, _ := e.Membership.ListTerms(ctx, v.ID, "", 10); len(terms) != 1 {
		t.Fatal("membership history must be kept")
	}
	if _, err := e.Members.Erase(ctx, v.ID, true); code(err) != "member_erased" {
		t.Fatalf("double erase: %v", err)
	}
	if _, err := e.Members.Restore(ctx, v.ID); code(err) != "member_erased" {
		t.Fatalf("restore erased: %v", err)
	}
	if _, err := e.Members.ChangeStatus(ctx, v.ID, "active"); code(err) != "member_erased" {
		t.Fatalf("status erased: %v", err)
	}
	// Force delete of an active member.
	w := create(t, e, member.Input{FirstName: "Max", LastName: "Durand"})
	e.Directory.FailDelete = errors.New("down")
	if _, err := e.Members.Erase(ctx, w.ID, true); code(err) != "unavailable" {
		t.Fatalf("erase provider down: %v", err)
	}
	e.Directory.FailDelete = nil
	er, err := e.Members.Erase(ctx, w.ID, true)
	if err != nil || !er.Erased || er.Private != nil || !e.Workspace.IsSuspended(w.WorkspaceEmail) {
		t.Fatalf("force erase: %v %+v", err, er)
	}
	if _, err := e.Members.Delete(ctx, "nope"); code(err) != "member_not_found" {
		t.Fatalf("missing: %v", err)
	}
}

func TestSelfAndSync(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	e.Directory.Add(provision.User{ID: admin, Email: "admin@" + testenv.Domain, FirstName: "Admin", LastName: "Dev"})
	m, err := e.Members.EnsureSelf(ctx, admin)
	if err != nil || m.DisplayName != "Admin Dev" || m.WorkspaceEmail != "admin@"+testenv.Domain {
		t.Fatalf("ensure: %v %+v", err, m)
	}
	if again, err := e.Members.EnsureSelf(ctx, admin); err != nil || again.ID != admin {
		t.Fatalf("ensure again: %v", err)
	}
	unknown := provision.NewUUID()
	m, err = e.Members.EnsureSelf(testenv.As(unknown), unknown)
	if err != nil || !strings.HasPrefix(m.DisplayName, "Membre #") {
		t.Fatalf("minimal: %v %+v", err, m)
	}
	e.Directory.FailGet = errors.New("down")
	other := provision.NewUUID()
	if _, err := e.Members.EnsureSelf(ctx, other); code(err) != "unavailable" {
		t.Fatalf("directory down: %v", err)
	}
	if _, err := e.Members.Sync(ctx, other); code(err) != "unavailable" {
		t.Fatalf("sync down: %v", err)
	}
	e.Directory.FailGet = nil
	if _, err := e.Members.Sync(ctx, other); code(err) != "account_not_found" {
		t.Fatalf("sync unknown: %v", err)
	}
	e.Directory.Add(provision.User{ID: other, Email: "x@elsewhere.org", FirstName: "Zoé", LastName: "Roux"})
	v, err := e.Members.Sync(ctx, other)
	if err != nil || v.DisplayName != "Zoé Roux" || v.WorkspaceEmail != "" {
		t.Fatalf("sync create: %v %+v", err, v)
	}
	e.Directory.Add(provision.User{ID: other, FirstName: "Zoé", LastName: "Leroux"})
	if v, err := e.Members.Sync(ctx, other); err != nil || v.LastName != "Leroux" {
		t.Fatalf("sync update: %v %+v", err, v)
	}
}

func TestEnsureFromLogin(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	id := provision.NewUUID()
	list := func() []member.View {
		t.Helper()
		vs, err := e.Members.List(ctx, member.Filter{Scope: authzclient.Scope{All: true}}, "", 10)
		if err != nil {
			t.Fatal(err)
		}
		return vs
	}
	// Deleted Keycloak account: no ghost profile.
	if err := e.Members.EnsureFromLogin(ctx, id); err != nil || len(list()) != 0 {
		t.Fatalf("unknown account: %v %+v", err, list())
	}
	e.Directory.FailGet = errors.New("down")
	if err := e.Members.EnsureFromLogin(ctx, id); code(err) != "unavailable" {
		t.Fatalf("directory down: %v", err)
	}
	e.Directory.FailGet = nil
	e.Directory.Add(provision.User{ID: id, FirstName: "Zoé", LastName: "Roux"})
	for range 2 {
		if err := e.Members.EnsureFromLogin(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if vs := list(); len(vs) != 1 || vs[0].ID != id || vs[0].DisplayName != "Zoé Roux" {
		t.Fatalf("listed: %+v", vs)
	}
}

func TestList(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(admin)
	a := create(t, e, member.Input{FirstName: "Hélène", LastName: "Garçon", Poles: []string{"tech"}, SiteIDs: []string{"paris"}})
	b := create(t, e, member.Input{FirstName: "Bruno", LastName: "Helman", Poles: []string{"bike"}, SiteIDs: []string{"lyon"}, Status: "board"})
	all := authzclient.Scope{All: true}
	cases := []struct {
		f    member.Filter
		want int
	}{
		{member.Filter{Scope: all}, 2},
		{member.Filter{Scope: all, Query: "hel"}, 2},
		{member.Filter{Scope: all, Query: "HELENE gar"}, 1},
		{member.Filter{Scope: all, Query: "helene.garcon"}, 1},
		{member.Filter{Scope: all, Status: "board"}, 1},
		{member.Filter{Scope: all, Pole: "tech"}, 1},
		{member.Filter{Scope: all, Site: "lyon"}, 1},
		{member.Filter{Scope: authzclient.Scope{Sites: []string{"paris"}}}, 1},
		{member.Filter{Scope: authzclient.Scope{IDs: []string{b.ID}}}, 1},
		{member.Filter{Scope: authzclient.Scope{Projects: []string{"p"}}}, 0},
	}
	for i, c := range cases {
		got, err := e.Members.List(ctx, c.f, "", 10)
		if err != nil || len(got) != c.want {
			t.Fatalf("case %d: %v got %d want %d", i, err, len(got), c.want)
		}
	}
	first, _ := e.Members.List(ctx, member.Filter{Scope: all}, "", 1)
	rest, _ := e.Members.List(ctx, member.Filter{Scope: all}, first[0].ID, 10)
	if len(rest) != 1 || rest[0].ID == first[0].ID {
		t.Fatal("cursor")
	}
	_, _ = e.Members.Delete(ctx, a.ID)
	if got, _ := e.Members.List(ctx, member.Filter{Scope: all, IncludeDeleted: true}, "", 10); len(got) != 2 {
		t.Fatal("include deleted")
	}
	var n int
	err := e.Members.Each(ctx, member.Filter{Scope: all}, func(v member.View) error {
		n++
		if v.Private == nil {
			t.Fatal("export without private fields")
		}
		return nil
	})
	if err != nil || n != 1 {
		t.Fatalf("each: %v %d", err, n)
	}
	if err := e.Members.Each(ctx, member.Filter{Scope: all}, func(member.View) error { return errors.New("stop") }); err == nil {
		t.Fatal("each error not returned")
	}
	if err := e.Members.AuditRead(ctx, "members.member.export", member.Collection.String()); err != nil {
		t.Fatal(err)
	}
}
