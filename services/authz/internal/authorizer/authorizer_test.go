package authorizer

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

type fakeDir struct {
	assign map[string][]string // subject id -> role ids
	roles  map[string]model.Role
	keys   map[string]model.APIKey
	err    error
	rerr   error // RoleUserIDs error
	lookup int
	sites  map[string]string // project id -> real site
	serr   error             // ProjectSite error
}

func (d *fakeDir) ProjectSite(_ context.Context, id string) (string, error) {
	return d.sites[id], d.serr
}

func (d *fakeDir) SubjectRoles(_ context.Context, _ model.SubjectKind, id string) ([]model.Role, error) {
	var out []model.Role
	for _, role := range slices.Compact(slices.Sorted(slices.Values(d.assign[id]))) {
		if r, ok := d.roles[role]; ok {
			out = append(out, r)
		}
	}
	return out, d.err
}

func (d *fakeDir) RoleByName(_ context.Context, name, _ string) (model.Role, bool, error) {
	d.lookup++
	for _, r := range d.roles {
		if r.Name == name {
			return r, true, d.err
		}
	}
	return model.Role{}, false, d.err
}

func (d *fakeDir) Key(_ context.Context, id string) (model.APIKey, bool, error) {
	k, ok := d.keys[id]
	return k, ok, nil
}

// fakeEngine allows subjects listed per Permify permission, honouring contextual memberships.
type fakeEngine struct {
	allow map[string]map[string]bool // permission -> subject key -> allowed
	err   error
	calls int
}

func (e *fakeEngine) Check(_ context.Context, q schema.Query, s schema.Subject, extra ...schema.Tuple) (bool, error) {
	e.calls++
	if e.allow[q.Permission][s.Type+":"+s.ID] {
		return true, e.err
	}
	for _, t := range extra {
		if e.allow[q.Permission][t.Entity.Type+":"+t.Entity.ID] {
			return true, e.err
		}
	}
	return false, e.err
}

func grant(perm, res string) model.Grant { return model.Grant{Permission: perm, Resource: res} }

func fixture() (*fakeDir, *fakeEngine, *Authorizer) {
	exp := time.Now().Add(-time.Hour)
	d := &fakeDir{
		sites:  map[string]string{"p1": "paris", "p2": "paris", "p9": "strasbourg"},
		assign: map[string][]string{"u1": {"lab"}, "k1": {"lab"}},
		roles: map[string]model.Role{
			"lab": {ID: "lab", Name: "Lab", Grants: []model.Grant{
				grant("inventory.item.update", "atl:inventory:paris:item/*"),
				grant("inventory.item.read_all", "atl:inventory:*:item/*"),
				grant("authz.role.update", "atl:authz:*:role/*"),
				grant("inventory.item.read", "atl:inventory:*:item/*"),
			}},
			"def": {ID: "def", Name: "Membre", Grants: []model.Grant{grant("events.event.create", "atl:events:*:event/*")}},
		},
		keys: map[string]model.APIKey{
			"k1":  {ID: "k1", OwnerKind: principal.OwnerUser, OwnerID: "u1", Grants: []model.Grant{grant("inventory.item.update", "atl:projects:paris:project/p1/*")}},
			"k2":  {ID: "k2", OwnerKind: principal.OwnerProject, OwnerID: "p1"},
			"sus": {ID: "sus", OwnerKind: principal.OwnerUser, OwnerID: "u1", Suspended: true},
			"old": {ID: "old", OwnerKind: principal.OwnerProject, OwnerID: "p1", ExpiresAt: &exp},
		},
	}
	e := &fakeEngine{allow: map[string]map[string]bool{
		"update":                  {"user:u1": true, "api_key:k1": true, "api_key:k2": true, "api_key:sus": true},
		"inventory_item_read_all": {"user:u1": true},
		"authz_role_update":       {"user:u1": true},
		"events_event_create":     {"role:def": true},
	}}
	return d, e, New(d, e, Options{DefaultRole: "Membre"})
}

func TestDecide(t *testing.T) {
	_, e, a := fixture()
	ctx := context.Background()
	user := principal.Principal{ID: "u1", Kind: principal.KindUser}
	now := time.Now()
	cases := []struct {
		p      principal.Principal
		perm   string
		target string
		want   authzv1.Reason
	}{
		{user, "nope.nope.nope", "atl:x:*:y/*", authzv1.Reason_REASON_UNKNOWN_PERMISSION},
		{user, "inventory.item.update", "atl:inventory:paris:item/i1", authzv1.Reason_REASON_ALLOWED},
		{user, "inventory.item.update", "garbage", authzv1.Reason_REASON_DENIED},
		{principal.Principal{ID: "u2", Kind: principal.KindUser}, "inventory.item.update", "atl:inventory:paris:item/i1", authzv1.Reason_REASON_DENIED},
		{principal.Principal{ID: "u2", Kind: principal.KindUser}, "events.event.create", "atl:events:*:event/*", authzv1.Reason_REASON_ALLOWED},
		{user, "inventory.item.read_all", "atl:inventory:*:item/*", authzv1.Reason_REASON_ADMIN_MODE_REQUIRED},
		{principal.Principal{ID: "u1", Kind: principal.KindUser, AdminMode: true}, "inventory.item.read_all", "atl:inventory:*:item/*", authzv1.Reason_REASON_ALLOWED},
		{user, "authz.role.update", "atl:authz:*:role/*", authzv1.Reason_REASON_STEP_UP_REQUIRED},
		{principal.Principal{ID: "u1", Kind: principal.KindUser, ACR: "passkey", AuthTime: now}, "authz.role.update", "atl:authz:*:role/*", authzv1.Reason_REASON_ALLOWED},
		{principal.Principal{ID: "u1", Kind: principal.KindUser, ACR: "passkey", AuthTime: now.Add(-time.Hour)}, "authz.role.update", "atl:authz:*:role/*", authzv1.Reason_REASON_STEP_UP_REQUIRED},
		{principal.Principal{ID: "k1", Kind: principal.KindAPIKey}, "inventory.item.update", "atl:inventory:paris:item/i1", authzv1.Reason_REASON_ALLOWED},
		{principal.Principal{ID: "k2", Kind: principal.KindAPIKey}, "inventory.item.update", "atl:inventory:paris:item/i1", authzv1.Reason_REASON_ALLOWED},
		{principal.Principal{ID: "old", Kind: principal.KindAPIKey}, "inventory.item.update", "atl:inventory:paris:item/i1", authzv1.Reason_REASON_DENIED},
		{principal.Principal{ID: "sus", Kind: principal.KindAPIKey}, "inventory.item.update", "atl:inventory:paris:item/i1", authzv1.Reason_REASON_DENIED},
		{principal.Principal{ID: "missing", Kind: principal.KindAPIKey}, "inventory.item.update", "atl:inventory:paris:item/i1", authzv1.Reason_REASON_DENIED},
		{principal.Principal{Kind: principal.KindAnonymous}, "inventory.item.update", "atl:inventory:paris:item/i1", authzv1.Reason_REASON_DENIED},
		{principal.Principal{ID: "events", Kind: principal.KindService}, "finance.export.run", "atl:finance:*:export/*", authzv1.Reason_REASON_DENIED},
		{principal.Principal{ID: "notifications", Kind: principal.KindService}, "members.member.read", "atl:members:*:member/*", authzv1.Reason_REASON_ALLOWED},
	}
	for _, c := range cases {
		got, err := a.Decide(ctx, c.p, c.perm, c.target, nil)
		if err != nil || got != c.want {
			t.Errorf("%+v %s %s: %v %v, want %v", c.p, c.perm, c.target, got, err, c.want)
		}
	}
	// The owner of a user key must also hold the permission.
	delete(e.allow["update"], "user:u1")
	if got, _ := a.Decide(ctx, principal.Principal{ID: "k1", Kind: principal.KindAPIKey}, "inventory.item.update", "atl:inventory:paris:item/i1", nil); got != authzv1.Reason_REASON_DENIED {
		t.Fatalf("key beyond owner: %v", got)
	}
	e.err = errors.New("down")
	if _, err := a.Decide(ctx, user, "inventory.item.update", "atl:inventory:paris:item/i1", nil); err == nil {
		t.Fatal("engine error must surface")
	}
}

func TestCheck(t *testing.T) {
	_, e, a := fixture()
	user := principal.WithContext(context.Background(), principal.Principal{ID: "u1", Kind: principal.KindUser})
	if err := a.Check(context.Background(), "inventory.item.update", arn.New("inventory", "paris", "item", "i1")); problem.From(err).Status != http.StatusUnauthorized {
		t.Fatalf("anonymous: %v", err)
	}
	if err := a.Check(user, "inventory.item.update", arn.New("inventory", "paris", "item", "i1"), arn.New("settings", "paris", "site", "paris")); err != nil {
		t.Fatalf("allowed: %v", err)
	}
	for perm, code := range map[string]string{"authz.role.update": "step_up_required", "inventory.item.read_all": "admin_mode_required", "finance.export.run": "forbidden"} {
		if err := a.Check(user, perm, arn.New("x", "*", "y", "*")); problem.From(err).Code != code {
			t.Errorf("%s: %v", perm, err)
		}
	}
	e.err = errors.New("down")
	if err := a.Check(user, "inventory.item.update", arn.New("inventory", "paris", "item", "i1")); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("down: %v", err)
	}
}

func TestDefaultRoleCache(t *testing.T) {
	d, _, a := fixture()
	ctx := context.Background()
	now := time.Now()
	a.now = func() time.Time { return now }
	for range 3 {
		if r, err := a.defaultRole(ctx); err != nil || r == nil || r.ID != "def" {
			t.Fatalf("default role: %v %v", r, err)
		}
	}
	if d.lookup != 1 {
		t.Fatalf("lookups: %d", d.lookup)
	}
	now = now.Add(time.Minute)
	d.err = errors.New("down")
	if _, err := a.defaultRole(ctx); err == nil {
		t.Fatal("expired cache must reload")
	}
	if r, _ := New(d, nil, Options{}).defaultRole(ctx); r != nil {
		t.Fatal("no default role configured")
	}
}
