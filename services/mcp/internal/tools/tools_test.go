package tools

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	sdkauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Atelier-Epita/intranet/services/mcp/internal/auth"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/gateway"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/openapi"
)

type fakeGateway struct {
	res   gateway.Response
	err   error
	got   gateway.Request
	who   gateway.Caller
	calls int
}

func (f *fakeGateway) Do(_ context.Context, c gateway.Caller, r gateway.Request) (gateway.Response, error) {
	f.calls++
	f.got, f.who = r, c
	return f.res, f.err
}

func jsonRes(status int, body string) gateway.Response {
	return gateway.Response{Status: status, ContentType: "application/json", Body: []byte(body)}
}

func newDeps(t *testing.T, gw *fakeGateway) Deps {
	t.Helper()
	cat, err := openapi.Load()
	if err != nil {
		t.Fatal(err)
	}
	return Deps{Gateway: gw, Catalog: cat, WebURL: "https://intranet.test", MaxBytes: 4000, DefaultLimit: 10}
}

func request(args string) *mcp.CallToolRequest {
	h := http.Header{}
	h.Set("X-Forwarded-For", "203.0.113.7")
	h.Set("X-Request-Id", "rid-1")
	return &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{Arguments: json.RawMessage(args)},
		Extra:  &mcp.RequestExtra{TokenInfo: &sdkauth.TokenInfo{Extra: map[string]any{auth.TokenKey: "tok"}}, Header: h},
	}
}

func text(t *testing.T, r *mcp.CallToolResult) string {
	t.Helper()
	if len(r.Content) == 0 {
		t.Fatal("empty result")
	}
	return r.Content[0].(*mcp.TextContent).Text
}

func tool(t *testing.T, d Deps, name string) mcp.ToolHandler {
	t.Helper()
	for _, a := range aliases {
		if a.name == name {
			op, _ := d.Catalog.Get(a.op)
			return d.aliasHandler(op)
		}
	}
	switch name {
	case "whoami":
		return d.whoami
	case "search_operations":
		return handler(d.searchOperations)
	case "describe_operation":
		return handler(d.describeOperation)
	case "read_operation":
		return handler(d.readOperation)
	case "call_operation":
		return handler(d.callOperation)
	}
	t.Fatalf("unknown tool %s", name)
	return nil
}

func TestRegisterListsEveryTool(t *testing.T) {
	ctx := context.Background()
	s := mcp.NewServer(&mcp.Implementation{Name: "t", Version: "1"}, nil)
	Register(s, newDeps(t, &fakeGateway{}))
	ct, st := mcp.NewInMemoryTransports()
	if _, err := s.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()
	res, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]*mcp.Tool{}
	for _, tl := range res.Tools {
		got[tl.Name] = tl
	}
	for _, n := range []string{"search", "whoami", "find_members", "find_items", "list_borrowings", "list_events",
		"search_operations", "describe_operation", "read_operation", "call_operation"} {
		if got[n] == nil {
			t.Errorf("missing tool %s", n)
		}
	}
	if len(got) != 10 {
		t.Errorf("tools = %d, want 10", len(got))
	}
	if w := got["call_operation"].Annotations; w.ReadOnlyHint || w.DestructiveHint == nil || !*w.DestructiveHint {
		t.Errorf("call_operation annotations = %+v", w)
	}
	if r := got["read_operation"].Annotations; !r.ReadOnlyHint || !r.IdempotentHint {
		t.Errorf("read_operation annotations = %+v", r)
	}
	call, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "find_items", Arguments: map[string]any{"q": "drill"}})
	if err != nil || !call.IsError {
		t.Fatalf("in-memory call without HTTP context should fail as unauthenticated: %v %+v", err, call)
	}
}

func TestAliasForwardsCallerAndDefaultLimit(t *testing.T) {
	gw := &fakeGateway{res: jsonRes(200, `{"items":[{"id":"1","name":"Perceuse","note":"","tags":[]}],"next_cursor":"c2"}`)}
	d := newDeps(t, gw)
	r, _ := tool(t, d, "find_items")(context.Background(), request(`{"q":"perceuse","site":"paris"}`))
	if r.IsError {
		t.Fatal(text(t, r))
	}
	if got := text(t, r); got != `{"items":[{"id":"1","name":"Perceuse"}],"next_cursor":"c2"}` {
		t.Errorf("result = %s", got)
	}
	if gw.got.Path != "/v1/inventory/items" || gw.got.Query.Get("limit") != "10" || gw.got.Query.Get("site") != "paris" {
		t.Errorf("request = %+v", gw.got)
	}
	if gw.who != (gateway.Caller{Token: "tok", ForwardedFor: "203.0.113.7", RequestID: "rid-1"}) {
		t.Errorf("caller = %+v", gw.who)
	}
}

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		name string
		res  gateway.Response
		err  error
		want string
	}{
		{"unauthorized", jsonRes(401, `{}`), nil, "reconnect"},
		{"step-up", jsonRes(403, `{"code":"step_up_required"}`), nil, "second-factor"},
		{"admin", jsonRes(403, `{"code":"admin_mode_required"}`), nil, "admin=true"},
		{"validation", jsonRes(422, `{"code":"validation_failed","detail":"bad","fields":{"q":"too_long"}}`), nil,
			`HTTP 422 validation_failed: bad {"q":"too_long"}`},
		{"down", gateway.Response{}, errors.New("boom"), "unavailable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := newDeps(t, &fakeGateway{res: c.res, err: c.err})
			r, _ := tool(t, d, "list_events")(context.Background(), request(`{}`))
			if !r.IsError || !strings.Contains(text(t, r), c.want) {
				t.Errorf("result = %v %q", r.IsError, text(t, r))
			}
		})
	}
}

func TestRenderContentTypes(t *testing.T) {
	d := newDeps(t, &fakeGateway{})
	if got := text(t, d.render(gateway.Response{Status: 204})); got != "ok" {
		t.Errorf("204 = %q", got)
	}
	if got := text(t, d.render(gateway.Response{Status: 200, ContentType: "text/csv", Body: []byte("a;b")})); got != "a;b" {
		t.Errorf("text = %q", got)
	}
	if got := text(t, d.render(gateway.Response{Status: 200, ContentType: "image/webp", Body: []byte{1, 2}})); !strings.Contains(got, "binary") {
		t.Errorf("binary = %q", got)
	}
}

func TestWhoami(t *testing.T) {
	gw := &fakeGateway{res: jsonRes(200, `{"id":"u1","display_name":"Ada","workspace_email":"ada@x.fr","phone":"0600"}`)}
	r, _ := tool(t, newDeps(t, gw), "whoami")(context.Background(), request(`{}`))
	if p, ok := r.StructuredContent.(profile); !ok || p != (profile{ID: "u1", Name: "Ada", Email: "ada@x.fr"}) {
		t.Errorf("profile = %+v", r.StructuredContent)
	}
	if gw.got.Path != "/v1/members/me" {
		t.Errorf("path = %s", gw.got.Path)
	}
	for _, res := range []gateway.Response{jsonRes(200, `{}`), jsonRes(404, `{"code":"not_found"}`)} {
		r, _ = tool(t, newDeps(t, &fakeGateway{res: res}), "whoami")(context.Background(), request(`{}`))
		if !r.IsError {
			t.Errorf("whoami(%d) should fail", res.Status)
		}
	}
	r, _ = tool(t, newDeps(t, &fakeGateway{err: errors.New("x")}), "whoami")(context.Background(), request(`{}`))
	if !r.IsError {
		t.Error("whoami with gateway down should fail")
	}
}

func TestUnauthenticatedRequests(t *testing.T) {
	d := newDeps(t, &fakeGateway{})
	for _, req := range []*mcp.CallToolRequest{
		{Params: &mcp.CallToolParamsRaw{}},
		{Params: &mcp.CallToolParamsRaw{}, Extra: &mcp.RequestExtra{}},
	} {
		for _, n := range []string{"whoami", "list_events"} {
			if r, _ := tool(t, d, n)(context.Background(), req); !r.IsError {
				t.Errorf("%s without token should fail", n)
			}
		}
	}
}
