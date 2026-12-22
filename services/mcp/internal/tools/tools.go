package tools

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Atelier-Epita/intranet/services/mcp/internal/compact"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/gateway"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/openapi"
)

// Instructions are sent to clients at initialization.
const Instructions = "Atelier intranet (French makerspace association). Prefer the specific tools; for anything " +
	"else: search_operations, describe_operation, then read_operation (GET) or call_operation (writes). " +
	"Lists are paginated: pass next_cursor back as cursor. Step-up actions are web-app only."

type schema = map[string]any

var (
	str     = schema{"type": "string"}
	boolean = schema{"type": "boolean"}
	limit   = schema{"type": "integer", "minimum": 1, "maximum": 50}
	cursor  = schema{"type": "string"}
)

func object(props schema, required ...string) schema {
	s := schema{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func described(s schema, desc string) schema {
	out := maps.Clone(s)
	out["description"] = desc
	return out
}

func readOnly(title string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{Title: title, ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(false)}
}

// alias is a curated tool backed by one catalog operation; its arguments are the operation params.
type alias struct {
	name, title, desc, op string
	input                 schema
}

var aliases = []alias{
	{"search", "Search", "Fuzzy search over members, items, locations, events, projects, borrowings and finance records.",
		"search.search", object(schema{"q": str, "types": described(str,
			"comma list of member,project,item,location,event,sheet,customer,supplier,quote,invoice,purchase"),
			"limit": limit, "cursor": cursor}, "q")},
	{"find_members", "Find members", "List members, filtered by name or e-mail prefix.", "members.listMembers",
		object(schema{"q": str, "status": str, "limit": limit, "cursor": cursor})},
	{"find_items", "Find items", "List inventory items (tools, machines, consumables) by name, code, brand or tag.",
		"inventory.listItems", object(schema{"q": str, "site": described(str, "site slug"), "limit": limit, "cursor": cursor})},
	{"list_borrowings", "List borrowings", "List borrowing sheets.", "borrowing.listSheets",
		object(schema{"status": str, "mine": boolean, "overdue": boolean, "q": described(str, "borrower name"),
			"item_id": str, "limit": limit, "cursor": cursor})},
	{"list_events", "List events", "List readable events.", "events.listEvents",
		object(schema{"site": str, "mine": boolean, "limit": limit, "cursor": cursor})},
}

// Register adds every tool to s.
func Register(s *mcp.Server, d Deps) {
	for _, a := range aliases {
		op, ok := d.Catalog.Get(a.op)
		if !ok {
			panic("tools: unknown operation " + a.op)
		}
		s.AddTool(&mcp.Tool{Name: a.name, Description: a.desc, InputSchema: a.input, Annotations: readOnly(a.title)},
			d.aliasHandler(op))
	}
	s.AddTool(whoamiTool, d.whoami)
	d.registerOperations(s)
}

func (d Deps) aliasHandler(op *openapi.Operation) mcp.ToolHandler {
	return handler(func(ctx context.Context, req *mcp.CallToolRequest, args map[string]any) *mcp.CallToolResult {
		return d.invoke(ctx, req, op, args, nil, false)
	})
}

// handler decodes the arguments of a tool call for run.
func handler[T any](run func(ctx context.Context, req *mcp.CallToolRequest, args T) *mcp.CallToolResult) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args T
		if raw := req.Params.Arguments; len(raw) > 0 {
			if err := json.Unmarshal(raw, &args); err != nil {
				return errResult("invalid arguments: %v", err), nil
			}
		}
		return run(ctx, req, args), nil
	}
}

var whoamiTool = &mcp.Tool{
	Name: "whoami", Description: "Profile of the connected user.", InputSchema: object(schema{}),
	OutputSchema: object(schema{"id": str, "name": str, "email": str}, "id"),
	Annotations:  readOnly("Who am I"),
	Meta:         mcp.Meta{"openai/profile": true},
}

type profile struct {
	ID    string `json:"id"`
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

func (d Deps) whoami(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	res, failure := d.send(ctx, req, gateway.Request{Method: http.MethodGet, Path: "/v1/members/me"})
	if failure != nil {
		return failure, nil
	}
	if !res.OK() {
		return d.render(res), nil
	}
	var m struct {
		ID             string `json:"id"`
		DisplayName    string `json:"display_name"`
		WorkspaceEmail string `json:"workspace_email"`
	}
	if err := json.Unmarshal(res.Body, &m); err != nil || strings.TrimSpace(m.ID) == "" {
		return errResult("profile unavailable"), nil
	}
	p := profile{ID: m.ID, Name: m.DisplayName, Email: m.WorkspaceEmail}
	b, _ := json.Marshal(p)
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: compact.Text(string(b), d.MaxBytes)}},
		StructuredContent: p}, nil
}
