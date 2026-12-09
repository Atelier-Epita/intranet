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
	t, f := true, false
	s.AddTool(&mcp.Tool{
		Name:        "search_operations",
		Description: "Find intranet API operations by keywords (English), e.g. 'invoice list', 'project member add'.",
		InputSchema: object(schema{"q": str, "service": str, "limit": limit}, "q"),
		Annotations: readOnly("Search operations"),
	}, d.searchOperations)
	s.AddTool(&mcp.Tool{
		Name:        "describe_operation",
		Description: "Parameters and body of an operation (* = required).",
		InputSchema: object(schema{"id": opID}, "id"),
		Annotations: readOnly("Describe operation"),
	}, d.describeOperation)
	s.AddTool(&mcp.Tool{
		Name:        "read_operation",
		Description: "Run a read-only (GET) operation.",
		InputSchema: object(schema{"id": opID, "params": params, "admin": admin}, "id"),
		Annotations: readOnly("Read"),
	}, d.operation(true))
	s.AddTool(&mcp.Tool{
		Name:        "call_operation",
		Description: "Run a write operation (POST, PUT, PATCH, DELETE). Describe it first.",
		InputSchema: object(schema{"id": opID, "params": params, "body": schema{"type": "object"}, "admin": admin}, "id"),
		Annotations: &mcp.ToolAnnotations{Title: "Write", DestructiveHint: &t, OpenWorldHint: &f},
	}, d.operation(false))
}

func parse(req *mcp.CallToolRequest) (opArgs, *mcp.CallToolResult) {
	var a opArgs
	if err := unmarshal(req.Params.Arguments, &a); err != nil {
		return a, errResult("invalid arguments: %v", err)
	}
	return a, nil
}

func (d Deps) searchOperations(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	a, bad := parse(req)
	if bad != nil {
		return bad, nil
	}
	n := a.Limit
	if n <= 0 || n > maxSearch {
		n = d.DefaultLimit
	}
	ops := d.Catalog.Search(a.Q, a.Service, n)
	if len(ops) == 0 {
		return textResult("no match; services: " + strings.Join(d.Catalog.Services(), ", ")), nil
	}
	lines := make([]string, 0, len(ops))
	for _, o := range ops {
		lines = append(lines, o.Line())
	}
	return textResult(strings.Join(lines, "\n")), nil
}

func (d Deps) describeOperation(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	a, bad := parse(req)
	if bad != nil {
		return bad, nil
	}
	o, ok := d.Catalog.Get(a.ID)
	if !ok {
		return errResult("unknown operation %q: use search_operations", a.ID), nil
	}
	return textResult(o.Describe()), nil
}

// operation runs an operation; read selects GET operations, otherwise writes.
func (d Deps) operation(read bool) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		a, bad := parse(req)
		if bad != nil {
			return bad, nil
		}
		o, ok := d.Catalog.Get(a.ID)
		switch {
		case !ok:
			return errResult("unknown operation %q: use search_operations", a.ID), nil
		case read && !o.ReadOnly():
			return errResult("%s is a %s: use call_operation", o.ID, o.Method), nil
		case !read && o.ReadOnly():
			return errResult("%s is a GET: use read_operation", o.ID), nil
		}
		var body json.RawMessage
		if !read && len(a.Body) > 0 && string(a.Body) != "null" {
			body = a.Body
		}
		return d.invoke(ctx, req, o, a.Params, body, a.Admin), nil
	}
}
