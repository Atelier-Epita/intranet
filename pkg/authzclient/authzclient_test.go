package authzclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"connectrpc.com/connect"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

type fake struct {
	authzv1connect.UnimplementedAuthzServiceHandler
	reason authzv1.Reason
	fail   bool
	short  bool
}

func (f *fake) Check(_ context.Context, r *connect.Request[authzv1.CheckRequest]) (*connect.Response[authzv1.CheckResponse], error) {
	if f.fail {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("down"))
	}
	if r.Msg.GetPrincipalToken() != "tok" || len(r.Msg.GetResource().GetParents()) != 1 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("bad request"))
	}
	return connect.NewResponse(&authzv1.CheckResponse{Allowed: f.reason == authzv1.Reason_REASON_ALLOWED, Reason: f.reason}), nil
}

func (f *fake) LookupResources(context.Context, *connect.Request[authzv1.LookupResourcesRequest]) (*connect.Response[authzv1.LookupResourcesResponse], error) {
	if f.fail {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("down"))
	}
	return connect.NewResponse(&authzv1.LookupResourcesResponse{Sites: []string{"paris"}}), nil
}

func (f *fake) SubjectRoles(_ context.Context, r *connect.Request[authzv1.SubjectRolesRequest]) (*connect.Response[authzv1.SubjectRolesResponse], error) {
	if f.fail || r.Msg.GetPrincipalToken() != "tok" {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("down"))
	}
	return connect.NewResponse(&authzv1.SubjectRolesResponse{RoleIds: []string{"R1"}, ProjectRoleIds: []string{"PR1"}}), nil
}

func (f *fake) CheckMany(_ context.Context, r *connect.Request[authzv1.CheckManyRequest]) (*connect.Response[authzv1.CheckManyResponse], error) {
	if f.fail {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("down"))
	}
	out := &authzv1.CheckManyResponse{}
	for i, it := range r.Msg.GetItems() {
		if f.short && i == 0 {
			continue
		}
		allowed := it.GetPermission() == "ok"
		out.Results = append(out.Results, &authzv1.CheckResponse{Allowed: allowed, Reason: map[bool]authzv1.Reason{true: authzv1.Reason_REASON_ALLOWED, false: authzv1.Reason_REASON_DENIED}[allowed]})
	}
	return connect.NewResponse(out), nil
}

func TestCheckMany(t *testing.T) {
	f := &fake{}
	_, h := authzv1connect.NewAuthzServiceHandler(f)
	srv := httptest.NewServer(h)
	defer srv.Close()
	c := New(srv.URL)
	ctx := principal.WithToken(principal.WithContext(context.Background(), principal.Principal{ID: "u", Kind: principal.KindUser}), "tok")
	item := arn.New("inventory", "paris", "item", "1")
	items := make([]Item, MaxBatch+5)
	for i := range items {
		items[i] = Item{Permission: "no", Target: item}
	}
	items[0].Permission, items[MaxBatch+1].Permission = "ok", "ok"
	res, err := c.CheckMany(ctx, items)
	if err != nil || len(res) != len(items) || res[0] != nil || res[MaxBatch+1] != nil || problem.From(res[1]).Status != http.StatusForbidden {
		t.Fatalf("results %v %v", res[:2], err)
	}
	anon, err := c.CheckMany(context.Background(), items[:2])
	if err != nil || problem.From(anon[0]).Status != http.StatusUnauthorized {
		t.Fatal("anonymous must be denied")
	}
	f.short = true
	if _, err := c.CheckMany(ctx, items[:2]); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("incomplete batch: %v", err)
	}
	f.fail = true
	if _, err := c.CheckMany(ctx, items[:2]); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("unavailable: %v", err)
	}
}

func TestClient(t *testing.T) {
	f := &fake{}
	_, h := authzv1connect.NewAuthzServiceHandler(f)
	srv := httptest.NewServer(h)
	defer srv.Close()
	c := New(srv.URL)

	ctx := principal.WithToken(principal.WithContext(context.Background(), principal.Principal{ID: "u", Kind: principal.KindUser}), "tok")
	item := arn.New("inventory", "paris", "item", "1")
	site := arn.New("settings", "paris", "site", "paris")

	cases := map[authzv1.Reason]int{
		authzv1.Reason_REASON_ALLOWED: 0, authzv1.Reason_REASON_DENIED: http.StatusForbidden,
		authzv1.Reason_REASON_STEP_UP_REQUIRED: http.StatusForbidden, authzv1.Reason_REASON_ADMIN_MODE_REQUIRED: http.StatusForbidden,
	}
	for reason, status := range cases {
		f.reason = reason
		err := c.Check(ctx, "inventory.item.update", item, site)
		if (status == 0) != (err == nil) || (err != nil && problem.From(err).Status != status) {
			t.Errorf("%v: %v", reason, err)
		}
	}
	f.reason = authzv1.Reason_REASON_STEP_UP_REQUIRED
	if err := c.Check(ctx, "x", item, site); problem.From(err).Code != "step_up_required" {
		t.Fatal("step-up code")
	}
	if ok, err := c.Allowed(ctx, "x", item, site); ok || err != nil {
		t.Fatal("allowed should be false without error")
	}
	if err := c.Check(context.Background(), "x", item); problem.From(err).Status != http.StatusUnauthorized {
		t.Fatal("anonymous must be unauthorized")
	}
	s, err := c.Lookup(ctx, "inventory.item.read")
	if err != nil || s.Empty() || s.Sites[0] != "paris" {
		t.Fatalf("lookup: %+v %v", s, err)
	}
	if s, _ := c.Lookup(context.Background(), "x"); !s.Empty() {
		t.Fatal("anonymous lookup must be empty")
	}
	roles, err := c.Roles(ctx)
	if err != nil || len(roles.Global) != 1 || roles.Global[0] != "R1" || roles.Project[0] != "PR1" {
		t.Fatalf("roles: %+v %v", roles, err)
	}
	if r, err := c.Roles(context.Background()); err != nil || len(r.Global)+len(r.Project) != 0 {
		t.Fatal("anonymous roles must be empty")
	}
	f.fail = true
	if _, err := c.Roles(ctx); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("roles unavailable: %v", err)
	}
	if _, err := c.Allowed(ctx, "x", item, site); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("unavailable: %v", err)
	}
	if _, err := c.Lookup(ctx, "x"); err == nil {
		t.Fatal("lookup error expected")
	}
	if NewWithRPC(c.RPC()).RPC() == nil {
		t.Fatal("rpc")
	}
}

func TestScopeUnion(t *testing.T) {
	a := Scope{Sites: []string{"paris"}, IDs: []string{"1"}}
	got := a.Union(Scope{All: true, Sites: []string{"lyon"}, Projects: []string{"P"}})
	if !got.All || !slices.Equal(got.Sites, []string{"paris", "lyon"}) || !slices.Equal(got.Projects, []string{"P"}) || len(got.IDs) != 1 {
		t.Fatalf("union %+v", got)
	}
	if a.All || len(a.Sites) != 1 {
		t.Fatalf("operand changed %+v", a)
	}
}
