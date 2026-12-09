package tools

import (
	"context"
	"strings"
	"testing"
)

func TestSearchAndDescribeOperations(t *testing.T) {
	d := newDeps(t, &fakeGateway{})
	r, _ := tool(t, d, "search_operations")(context.Background(), request(`{"q":"invoice","service":"finance","limit":5}`))
	got := text(t, r)
	if r.IsError || !strings.Contains(got, "finance.") || strings.Count(got, "\n") > 4 {
		t.Errorf("search = %q", got)
	}
	r, _ = tool(t, d, "search_operations")(context.Background(), request(`{"q":"zzzz-nothing"}`))
	if !strings.Contains(text(t, r), "no match; services:") {
		t.Errorf("empty search = %q", text(t, r))
	}
	r, _ = tool(t, d, "describe_operation")(context.Background(), request(`{"id":"listItems"}`))
	if got := text(t, r); !strings.HasPrefix(got, "inventory.listItems GET /v1/inventory/items") || !strings.Contains(got, "cursor") {
		t.Errorf("describe = %q", got)
	}
	r, _ = tool(t, d, "describe_operation")(context.Background(), request(`{"id":"nope"}`))
	if !r.IsError {
		t.Error("unknown operation should fail")
	}
	for _, n := range []string{"search_operations", "describe_operation", "read_operation"} {
		if r, _ := tool(t, d, n)(context.Background(), request(`{"id":`)); !r.IsError {
			t.Errorf("%s with invalid JSON should fail", n)
		}
	}
}

func TestReadOperation(t *testing.T) {
	gw := &fakeGateway{res: jsonRes(200, `{"id":"i1","name":"Scie"}`)}
	d := newDeps(t, gw)
	r, _ := tool(t, d, "read_operation")(context.Background(), request(`{"id":"inventory.getItem","params":{"id":"a/b"},"admin":true}`))
	if r.IsError || gw.got.Path != "/v1/inventory/items/a%2Fb" || !gw.got.Admin {
		t.Errorf("read = %q %+v", text(t, r), gw.got)
	}
	cases := map[string]string{
		`{"id":"inventory.createItem"}`:                 "use call_operation",
		`{"id":"inventory.getItem"}`:                    `missing path parameter "id"`,
		`{"id":"inventory.listItems","params":{"x":1}}`: `unknown parameter "x"`,
		`{"id":"missing.op"}`:                           "unknown operation",
	}
	for args, want := range cases {
		r, _ := tool(t, d, "read_operation")(context.Background(), request(args))
		if !r.IsError || !strings.Contains(text(t, r), want) {
			t.Errorf("%s = %q, want %q", args, text(t, r), want)
		}
	}
}

func TestCallOperation(t *testing.T) {
	gw := &fakeGateway{res: jsonRes(201, `{"id":"new"}`)}
	d := newDeps(t, gw)
	r, _ := tool(t, d, "call_operation")(context.Background(), request(`{"id":"inventory.createItem","body":{"name":"Scie"}}`))
	if r.IsError || gw.got.Method != "POST" || string(gw.got.Body) != `{"name":"Scie"}` || gw.got.Query.Has("limit") {
		t.Errorf("call = %q %+v", text(t, r), gw.got)
	}
	r, _ = tool(t, d, "call_operation")(context.Background(), request(`{"id":"inventory.listItems"}`))
	if !r.IsError || !strings.Contains(text(t, r), "use read_operation") {
		t.Errorf("GET via call = %q", text(t, r))
	}
	r, _ = tool(t, d, "call_operation")(context.Background(), request(`{"id":"nope"}`))
	if !r.IsError {
		t.Error("unknown operation should fail")
	}
}

func TestBlockedOperationsNeverReachTheGateway(t *testing.T) {
	gw := &fakeGateway{}
	d := newDeps(t, gw)
	var stepUp, upload string
	for _, o := range d.Catalog.Search("", "", 1000) {
		switch {
		case o.StepUp && o.ReadOnly() && stepUp == "":
			stepUp = o.ID
		case !o.JSON && upload == "":
			upload = o.ID
		}
	}
	if stepUp == "" || upload == "" {
		t.Fatalf("catalog lacks step-up (%q) or upload (%q) operations", stepUp, upload)
	}
	r, _ := tool(t, d, "read_operation")(context.Background(), request(`{"id":"`+stepUp+`"}`))
	if !r.IsError || !strings.Contains(text(t, r), "https://intranet.test") {
		t.Errorf("step-up = %q", text(t, r))
	}
	r, _ = tool(t, d, "call_operation")(context.Background(), request(`{"id":"`+upload+`"}`))
	if !r.IsError || !strings.Contains(text(t, r), "upload") {
		t.Errorf("upload = %q", text(t, r))
	}
	if gw.calls != 0 {
		t.Errorf("gateway called %d times", gw.calls)
	}
}

func TestFormat(t *testing.T) {
	for in, want := range map[any]string{nil: "", "a": "a", 2.5: "2.5", true: "true"} {
		if got := format(in); got != want {
			t.Errorf("format(%v) = %q", in, got)
		}
	}
	if got := format([]any{"a", 1.0}); got != "a,1" {
		t.Errorf("format(list) = %q", got)
	}
}
