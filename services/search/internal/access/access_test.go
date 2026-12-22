package access

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
)

type fakeAuthz struct {
	authzclient.Authorizer
	mu      sync.Mutex
	scopes  map[string]authzclient.Scope
	roles   authzclient.Roles
	fail    bool
	lookups []string
}

func (f *fakeAuthz) Lookup(_ context.Context, perm string) (authzclient.Scope, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lookups = append(f.lookups, perm)
	if f.fail {
		return authzclient.Scope{}, errors.New("down")
	}
	return f.scopes[perm], nil
}

func (f *fakeAuthz) Roles(context.Context) (authzclient.Roles, error) { return f.roles, nil }

func user(admin bool) context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: "u1", Kind: principal.KindUser, AdminMode: admin})
}

// byType returns the JSON of each filter keyed by its type.
func byType(t *testing.T, fs []any) map[string]string {
	out := map[string]string{}
	for _, f := range fs {
		b, _ := json.Marshal(f)
		s := string(b)
		for _, typ := range model.Types {
			if strings.Contains(s, `{"term":{"type":"`+typ+`"}}`) {
				out[typ] = s
			}
		}
	}
	return out
}

func TestFiltersUser(t *testing.T) {
	az := &fakeAuthz{scopes: map[string]authzclient.Scope{
		PermItemRead:       {Sites: []string{"paris"}, Projects: []string{"P1"}, IDs: []string{"I9"}},
		PermInvoiceRead:    {All: true},
		PermEventPrivate:   {Sites: []string{"paris"}},
		PermEventUpdate:    {Projects: []string{"P2"}},
		PermProjectReadAll: {All: true},
	}, roles: authzclient.Roles{Global: []string{"R1"}, Project: []string{"PR1"}}}
	fs, err := Filters(user(false), az, model.Types)
	if err != nil {
		t.Fatal(err)
	}
	m := byType(t, fs)
	for typ, want := range map[string][]string{
		model.TypeMember:   {"match_all"},
		model.TypeItem:     {`"site_id":["paris"]`, `"project_id":["P1"]`, `"id":["I9"]`},
		model.TypeInvoice:  {"match_all"},
		model.TypeEvent:    {`"acl.visibility":"public"`, `"acl.creator_id":"u1"`, `"acl.invitee_ids":"u1"`, `"acl.invitee_role_ids":["R1"]`, `"acl.invitee_project_role_ids":["PR1"]`, `"project_id":["P2"]`, `"acl.read_private_holders":true`},
		model.TypeSheet:    {`"acl.borrower_id":"u1"`, `"acl.creator_id":"u1"`},
		model.TypeProject:  {`"acl.member_ids":"u1"`},
		model.TypePurchase: {`"acl.creator_id":"u1"`},
	} {
		for _, w := range want {
			if !strings.Contains(m[typ], w) {
				t.Errorf("%s filter lacks %s: %s", typ, w, m[typ])
			}
		}
	}
	// read_all is only used in admin mode; types without grant nor owner rule are absent.
	if strings.Contains(m[model.TypeProject], "match_all") {
		t.Error("read_all used outside admin mode")
	}
	for _, typ := range []string{model.TypeLocation, model.TypeCustomer, model.TypeSupplier, model.TypeQuote} {
		if _, ok := m[typ]; ok {
			t.Errorf("%s visible without scope", typ)
		}
	}
	admin, _ := Filters(user(true), az, []string{model.TypeProject, model.TypeEvent})
	if am := byType(t, admin); !strings.Contains(am[model.TypeProject], "match_all") {
		t.Errorf("admin read_all: %s", am[model.TypeProject])
	}
}

func TestFiltersAPIKey(t *testing.T) {
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: "k1", Kind: principal.KindAPIKey,
		OwnerKind: principal.OwnerUser, OwnerID: "u1"})
	az := &fakeAuthz{scopes: map[string]authzclient.Scope{PermMemberRead: {IDs: []string{"u9"}}}}
	fs, err := Filters(ctx, az, []string{model.TypeMember, model.TypeEvent, model.TypeSheet})
	if err != nil {
		t.Fatal(err)
	}
	m := byType(t, fs)
	if !strings.Contains(m[model.TypeMember], `"id":["u9"]`) || strings.Contains(m[model.TypeEvent], "u1") {
		t.Fatalf("api key filters: %v", m)
	}
	if _, ok := m[model.TypeSheet]; ok {
		t.Fatal("api key sees sheets without scope")
	}
	if _, err := Filters(ctx, &fakeAuthz{fail: true}, []string{model.TypeItem}); err == nil {
		t.Fatal("authz error expected")
	}
	// Unknown types are ignored, and only the needed permissions are looked up.
	az.lookups = nil
	if fs, _ := Filters(user(false), az, []string{"unknown", model.TypeQuote}); len(fs) != 0 || len(az.lookups) != 1 {
		t.Fatalf("lookups: %v %v", fs, az.lookups)
	}
}
