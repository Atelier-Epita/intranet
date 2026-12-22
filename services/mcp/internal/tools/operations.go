package tools

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxSearch = 25

type opArgs struct {
	ID      string          `json:"id"`
	Q       string          `json:"q"`
	Service string          `json:"service"`
	Limit   int             `json:"limit"`
	Params  map[string]any  `json:"params"`
	Body    json.RawMessage `json:"body"`
	Admin   bool            `json:"admin"`
}

var (
	opID   = described(str, "operation id from search_operations")
	params = schema{"type": "object", "description": "path and query parameters"}
	admin  = described(boolean, "admin mode, for elevated permissions")
)

func (d Deps) registerOperations(s *mcp.Server) {
	s.AddTool(&mcp.Tool{
		Name:        "search_operations",
		Description: "Find intranet API operations by keywords (English), e.g. 'invoice list', 'project member add'.",
		InputSchema: object(schema{"q": str, "service": str, "limit": limit}, "q"),
		Annotations: readOnly("Search operations"),
	}, handler(d.searchOperations))
	s.AddTool(&mcp.Tool{
		Name:        "describe_operation",
		Description: "Parameters and body of an operation (* = required).",
		InputSchema: object(schema{"id": opID}, "id"),
		Annotations: readOnly("Describe operation"),
	}, handler(d.describeOperation))
	s.AddTool(&mcp.Tool{
		Name:        "read_operation",
		Description: "Run a read-only (GET) operation.",
		InputSchema: object(schema{"id": opID, "params": params, "admin": admin}, "id"),
		Annotations: readOnly("Read"),
	}, handler(d.readOperation))
	s.AddTool(&mcp.Tool{
		Name:        "call_operation",
		Description: "Run a write operation (POST, PUT, PATCH, DELETE). Describe it first.",
		InputSchema: object(schema{"id": opID, "params": params, "body": schema{"type": "object"}, "admin": admin}, "id"),
		Annotations: &mcp.ToolAnnotations{Title: "Write", DestructiveHint: new(true), OpenWorldHint: new(false)},
	}, handler(d.callOperation))
}

func (d Deps) searchOperations(_ context.Context, _ *mcp.CallToolRequest, a opArgs) *mcp.CallToolResult {
	n := a.Limit
	if n <= 0 || n > maxSearch {
		n = d.DefaultLimit
	}
	ops := d.Catalog.Search(a.Q, a.Service, n)
	if len(ops) == 0 {
		return textResult("no match; services: " + strings.Join(d.Catalog.Services(), ", "))
	}
	lines := make([]string, len(ops))
	for i, o := range ops {
		lines[i] = o.Line()
	}
	return textResult(strings.Join(lines, "\n"))
}

func (d Deps) describeOperation(_ context.Context, _ *mcp.CallToolRequest, a opArgs) *mcp.CallToolResult {
	o, ok := d.Catalog.Get(a.ID)
	if !ok {
		return errResult("unknown operation %q: use search_operations", a.ID)
	}
	return textResult(o.Describe())
}

func (d Deps) readOperation(ctx context.Context, req *mcp.CallToolRequest, a opArgs) *mcp.CallToolResult {
	o, ok := d.Catalog.Get(a.ID)
	switch {
	case !ok:
		return errResult("unknown operation %q: use search_operations", a.ID)
	case !o.ReadOnly():
		return errResult("%s is a %s: use call_operation", o.ID, o.Method)
	}
	return d.invoke(ctx, req, o, a.Params, nil, a.Admin)
}

func (d Deps) callOperation(ctx context.Context, req *mcp.CallToolRequest, a opArgs) *mcp.CallToolResult {
	o, ok := d.Catalog.Get(a.ID)
	switch {
	case !ok:
		return errResult("unknown operation %q: use search_operations", a.ID)
	case o.ReadOnly():
		return errResult("%s is a GET: use read_operation", o.ID)
	}
	if string(a.Body) == "null" {
		a.Body = nil
	}
	return d.invoke(ctx, req, o, a.Params, a.Body, a.Admin)
}
