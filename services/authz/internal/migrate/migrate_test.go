package migrate_test

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/migrate"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
	"github.com/Atelier-Epita/intranet/services/authz/internal/seed"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

func grants(pairs ...string) []model.Grant {
	out := []model.Grant{}
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, model.Grant{Permission: pairs[i], Resource: pairs[i+1]})
	}
	return out
}

func TestGrants(t *testing.T) {
	for name, tc := range map[string]struct {
		in, want []model.Grant
		changed  bool
	}{
		"organization": {grants("sales.item.read", "atl:sales:*:item/*"), grants("projects.item.read", "atl:projects:*:item/*"), true},
		"site":         {grants("sales.item.print", "atl:sales:paris:item/*"), grants("projects.item.print", "atl:projects:paris:item/*"), true},
		"one item":     {grants("sales.item.update", "atl:sales:paris:item/I1"), grants("projects.item.update", "atl:projects:paris:item/I1"), true},
		"project": {grants("sales.item.update_task", "atl:projects:paris:project/p1/*"),
			grants("projects.item.update_task", "atl:projects:paris:project/p1/*"), true},
		"others kept in order": {
			grants("sales.order.read", "atl:sales:*:order/*", "sales.item.report_failure", "atl:sales:*:item/*", "projects.file.read", "atl:projects:*:file/*"),
			grants("sales.order.read", "atl:sales:*:order/*", "projects.item.report_failure", "atl:projects:*:item/*", "projects.file.read", "atl:projects:*:file/*"), true},
		"already granted": {
			grants("sales.item.read", "atl:sales:*:item/*", "projects.item.read", "atl:projects:*:item/*"),
			grants("projects.item.read", "atl:projects:*:item/*"), true},
		"nothing to do": {grants("sales.order.read", "atl:sales:*:order/*"), grants("sales.order.read", "atl:sales:*:order/*"), false},
		// Without effect before, so they must not start to grant anything.
		"invalid resource": {grants("sales.item.read", "atl:projects:*:item/*"), grants("sales.item.read", "atl:projects:*:item/*"), false},
		"unknown name":     {grants("sales.item.erase", "atl:sales:*:item/*"), grants("sales.item.erase", "atl:sales:*:item/*"), false},
	} {
		got, changed := migrate.Grants(tc.in)
		if changed != tc.changed || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v %v", name, got, changed)
		}
		if again, changed := migrate.Grants(got); changed || !reflect.DeepEqual(again, got) {
			t.Errorf("%s is not idempotent: %v", name, again)
		}
	}
}

// legacy gives the grants back the form they had when sales owned the production items.
func legacy(in []model.Grant) []model.Grant {
	out := slices.Clone(in)
	for i, g := range out {
		if name, ok := strings.CutPrefix(g.Permission, "projects.item."); ok {
			out[i].Permission = "sales.item." + name
			if strings.Contains(g.Resource, ":item/") {
				out[i].Resource = strings.Replace(g.Resource, "atl:projects:", "atl:sales:", 1)
			}
		}
	}
	return out
}

func setGrants(t *testing.T, c *mongo.Collection, id string, g []model.Grant) {
	t.Helper()
	if _, err := c.UpdateByID(context.Background(), id, bson.D{{Key: "$set", Value: bson.D{{Key: "grants", Value: g}}}}); err != nil {
		t.Fatal(err)
	}
}

type fixture struct {
	*testenv.Env
	custom, project model.Role
	key, revoked    model.APIKey
}

// setup stores seeded, custom and project roles and API keys as a former release did.
func setup(t *testing.T) fixture {
	t.Helper()
	f := fixture{Env: testenv.New(t, "Membre")}
	ctx := testenv.Admin()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(seed.Run(principal.ServiceContext(ctx, model.Service), f.Store, f.Roles, false))
	var err error
	f.custom, err = f.Roles.Create(ctx, roles.Input{Name: "Production", Grants: grants("projects.item.read", "atl:projects:paris:item/*",
		"projects.item.update", "atl:projects:paris:item/I1", "sales.order.read", "atl:sales:paris:order/*")}, false)
	must(err)
	svc := principal.ServiceContext(ctx, "projects")
	f.project, err = f.Roles.Create(svc, roles.Input{Name: "Participant", Scope: model.ScopeProject, ProjectID: "p1",
		Grants: grants("projects.item.read", "atl:projects:paris:project/p1/*", "projects.item.print", "atl:projects:paris:project/p1/*")}, false)
	must(err)
	for id, r := range map[string]model.Role{"custom": f.custom, "project": f.project} {
		_, err := f.Roles.Assign(ctx, r.ID, []roles.Subject{{Kind: model.SubjectUser, ID: id}}, model.SourceManual)
		must(err)
	}
	keyGrants := apikeys.Input{Name: "k", Grants: grants("projects.item.print", "atl:projects:paris:project/p1/*")}
	f.key, _, err = f.Keys.Create(ctx, principal.OwnerProject, "p1", keyGrants)
	must(err)
	f.revoked, _, err = f.Keys.Create(ctx, principal.OwnerProject, "p1", keyGrants)
	must(err)
	must(f.Keys.Revoke(ctx, f.revoked.ID))

	all, err := f.Store.AllRoles(ctx)
	must(err)
	// The tuples of the former schema.
	must(f.Permify.WriteSchema(ctx, strings.ReplaceAll(schema.Generate(), "projects_item", "sales_item")))
	var old, now []schema.Tuple
	stale := func(ts []schema.Tuple) {
		for _, tu := range ts {
			if strings.HasPrefix(tu.Relation, "projects_item") || tu.Entity.Type == "projects_item" {
				now = append(now, tu)
				tu.Relation = strings.Replace(tu.Relation, "projects_item", "sales_item", 1)
				tu.Entity.Type = strings.Replace(tu.Entity.Type, "projects_item", "sales_item", 1)
				old = append(old, tu)
			}
		}
	}
	for _, r := range all {
		stale(schema.RoleTuples(r))
		setGrants(t, f.Store.Roles, r.ID, legacy(r.Grants))
	}
	stale(schema.KeyTuples(f.key))
	for _, k := range []model.APIKey{f.key, f.revoked} {
		setGrants(t, f.Store.Keys, k.ID, legacy(k.Grants))
	}
	must(f.Permify.Apply(ctx, old, now))
	must(f.Permify.WriteSchema(ctx, schema.Generate()))
	return f
}

func (f fixture) allowed(t *testing.T, p principal.Principal, perm, target string, parents ...string) bool {
	t.Helper()
	r, err := f.Authz.Decide(context.Background(), p, perm, target, parents)
	if err != nil {
		t.Fatal(err)
	}
	return r == authzv1.Reason_REASON_ALLOWED
}

func (f fixture) count(t *testing.T, c *mongo.Collection, filter bson.D) int64 {
	t.Helper()
	n, err := c.CountDocuments(context.Background(), filter)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// staleTuples returns the tuples of the former permissions, on every kind of node.
func (f fixture) staleTuples(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, typ := range []string{schema.Organization, schema.Site, schema.Project, "sales_item"} {
		ts, err := f.Permify.Read(context.Background(), typ)
		if err != nil {
			t.Fatal(err)
		}
		for _, tu := range ts {
			if strings.Contains(tu.Key(), "sales_item") {
				out = append(out, tu.Key())
			}
		}
	}
	return out
}

func TestRun(t *testing.T) {
	f := setup(t)
	ctx := principal.ServiceContext(context.Background(), model.Service)
	stale := strings.Join(f.staleTuples(t), " ")
	for _, node := range []string{"organization:", "site:", "project:", "sales_item:"} {
		if !strings.Contains(stale, node) {
			t.Fatalf("no former tuple on %s in %s", node, stale)
		}
	}

	// Before the migration the old names are ignored: roles are listed and edited as usual.
	if _, err := f.Sync.Desired(ctx); err != nil {
		t.Fatal(err)
	}
	desc := "Atelier"
	if r, err := f.Roles.Update(testenv.Admin(), f.custom.ID, roles.Patch{Description: &desc}); err != nil || r.Description != desc {
		t.Fatalf("role with an unknown permission not editable: %v", err)
	}

	// Replicas starting together share the work.
	var wg sync.WaitGroup
	var changed [3]int
	var errs [3]error
	for i := range changed {
		wg.Go(func() { changed[i], errs[i] = migrate.Run(ctx, f.Roles, f.Keys) })
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	const want = 4 + 2 + 1 // Bureau, Trésorier, Coordinateur, Lab Manager; custom and project roles; active key
	if n := changed[0] + changed[1] + changed[2]; n != want {
		t.Fatalf("changed %v, want %d in all", changed, want)
	}
	if n, err := migrate.Run(ctx, f.Roles, f.Keys); n != 0 || err != nil {
		t.Fatalf("second run: %d %v", n, err)
	}
	if err := f.Sync.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}

	left := bson.D{{Key: "grants.permission", Value: bson.D{{Key: "$regex", Value: `^sales\.item\.`}}}}
	if n := f.count(t, f.Store.Roles, left); n != 0 {
		t.Fatalf("%d roles left", n)
	}
	if n := f.count(t, f.Store.Keys, left); n != 1 { // the revoked key is history
		t.Fatalf("%d keys left", n)
	}
	for typ, n := range map[string]int64{"authz.role.grants_replaced": want - 1, "authz.apikey.updated": 1} {
		if got := f.count(t, f.Store.DB.Collection(eventstore.Collection), bson.D{{Key: "type", Value: typ}}); got != n {
			t.Errorf("%s: %d events, want %d", typ, got, n)
		}
	}
	for _, in := range seed.Roles() {
		r, found, err := f.Store.RoleByName(ctx, in.Name, "")
		if err != nil || !found || !reflect.DeepEqual(r.Grants, in.Grants) {
			t.Errorf("%s differs from a new installation: %v %v", in.Name, r.Grants, err)
		}
	}
	if left := f.staleTuples(t); len(left) != 0 {
		t.Errorf("stale tuples %v", left)
	}

	user := func(id string) principal.Principal { return principal.Principal{ID: id, Kind: principal.KindUser} }
	key := principal.Principal{ID: f.key.ID, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerProject, OwnerID: "p1"}
	item1, item2, project := "atl:projects:paris:item/I1", "atl:projects:paris:item/I2", "atl:projects:paris:project/p1"
	for _, tc := range []struct {
		who     principal.Principal
		perm    string
		target  string
		parents []string
		want    bool
	}{
		{user("custom"), "projects.item.read", item2, nil, true},
		{user("custom"), "projects.item.read", "atl:projects:strasbourg:item/I2", nil, false},
		{user("custom"), "projects.item.update", item1, nil, true},
		{user("custom"), "projects.item.update", item2, nil, false},
		{user("project"), "projects.item.read", item1, []string{project}, true},
		{user("project"), "projects.item.read", item1, nil, false},
		{user("project"), "projects.item.update", item1, []string{project}, false},
		{key, "projects.item.print", item1, []string{project}, true},
		{key, "projects.item.read", item1, []string{project}, false},
		{user("nobody"), "projects.item.read", item1, []string{project}, false},
	} {
		if got := f.allowed(t, tc.who, tc.perm, tc.target, tc.parents...); got != tc.want {
			t.Errorf("%s %s on %s %v = %v", tc.who.ID, tc.perm, tc.target, tc.parents, got)
		}
	}
}

func TestRunOutage(t *testing.T) {
	f := setup(t)
	if err := f.Mongo.Disconnect(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := migrate.Run(context.Background(), f.Roles, f.Keys); err == nil {
		t.Fatal("outage ignored")
	}
}
