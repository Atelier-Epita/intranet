// Package tools defines the MCP tools: a few curated hot-path tools plus a generic trio
// (search, describe, call) over every public operation of the intranet API.
package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/auth"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/compact"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/gateway"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/openapi"
)

// Doer sends REST calls through the gateway.
type Doer interface {
	Do(ctx context.Context, c gateway.Caller, r gateway.Request) (gateway.Response, error)
}

// Deps are the tool dependencies.
type Deps struct {
	Gateway      Doer
	Catalog      *openapi.Catalog
	WebURL       string
	MaxBytes     int
	DefaultLimit int
}

func textResult(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

func errResult(format string, args ...any) *mcp.CallToolResult {
	r := textResult(fmt.Sprintf(format, args...))
	r.IsError = true
	return r
}

func (d Deps) stepUpError() *mcp.CallToolResult {
	return errResult("This action needs a recent second-factor check (step-up), which connectors cannot perform. "+
		"Do it in the intranet web app: %s", d.WebURL)
}

func caller(req *mcp.CallToolRequest) (gateway.Caller, error) {
	if req.Extra == nil {
		return gateway.Caller{}, errors.New("tools: no request context")
	}
	tok, err := auth.Token(req.Extra.TokenInfo)
	if err != nil {
		return gateway.Caller{}, err
	}
	return gateway.Caller{Token: tok, ForwardedFor: req.Extra.Header.Get("X-Forwarded-For"),
		RequestID: req.Extra.Header.Get("X-Request-Id")}, nil
}

// invoke runs op with params (path and query values) and an optional JSON body.
func (d Deps) invoke(ctx context.Context, req *mcp.CallToolRequest, op *openapi.Operation, params map[string]any,
	body json.RawMessage, admin bool) *mcp.CallToolResult {
	if op.StepUp {
		return d.stepUpError()
	}
	if !op.JSON {
		return errResult("%s takes a file upload: use the intranet web app (%s)", op.ID, d.WebURL)
	}
	r, err := d.request(op, params)
	if err != nil {
		return errResult("%v", err)
	}
	r.Body, r.Admin = body, admin
	res, failure := d.send(ctx, req, r)
	if failure != nil {
		return failure
	}
	return d.render(res)
}

// send calls the gateway as the caller of req; failure is the tool result when it gave no answer.
func (d Deps) send(ctx context.Context, req *mcp.CallToolRequest, r gateway.Request) (res gateway.Response, failure *mcp.CallToolResult) {
	c, err := caller(req)
	if err != nil {
		return res, errResult("not authenticated")
	}
	if res, err = d.Gateway.Do(ctx, c, r); err != nil {
		return res, errResult("intranet unavailable, retry later")
	}
	return res, nil
}

// request maps params onto the path template and the query, rejecting unknown names.
func (d Deps) request(op *openapi.Operation, params map[string]any) (gateway.Request, error) {
	r := gateway.Request{Method: op.Method, Path: op.Path, Query: url.Values{}}
	known := map[string]openapi.Param{}
	for _, p := range op.Params {
		known[p.Name] = p
	}
	for k, v := range params {
		p, ok := known[k]
		if !ok {
			return r, fmt.Errorf("unknown parameter %q; valid: %s", k, names(op.Params))
		}
		s := format(v)
		if p.In == "path" {
			r.Path = strings.ReplaceAll(r.Path, "{"+k+"}", url.PathEscape(s))
		} else if s != "" {
			r.Query.Set(k, s)
		}
	}
	for _, p := range op.Params {
		switch {
		case p.In == "path" && strings.Contains(r.Path, "{"+p.Name+"}"):
			return r, fmt.Errorf("missing path parameter %q", p.Name)
		case p.Name == "limit" && op.ReadOnly() && !r.Query.Has("limit"):
			r.Query.Set("limit", strconv.Itoa(d.DefaultLimit))
		}
	}
	return r, nil
}

func names(ps []openapi.Param) string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Name)
	}
	slices.Sort(out)
	return strings.Join(out, ", ")
}

func format(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case []any:
		parts := make([]string, 0, len(t))
		for _, e := range t {
			parts = append(parts, format(e))
		}
		return strings.Join(parts, ",")
	}
	return fmt.Sprint(v)
}

// render turns a gateway answer into a compact tool result.
func (d Deps) render(res gateway.Response) *mcp.CallToolResult {
	if !res.OK() {
		var p problem.Problem
		_ = json.Unmarshal(res.Body, &p)
		switch {
		case res.Status == http.StatusUnauthorized:
			return errResult("authentication expired or revoked: reconnect the intranet connector")
		case p.Code == "step_up_required":
			return d.stepUpError()
		case p.Code == "admin_mode_required":
			return errResult("needs admin mode: retry with admin=true (elevated permission required)")
		}
		msg := fmt.Sprintf("HTTP %d %s", res.Status, p.Code)
		if p.Detail != "" {
			msg += ": " + p.Detail
		}
		if len(p.Fields) > 0 {
			f, _ := json.Marshal(p.Fields)
			msg += " " + string(f)
		}
		return errResult("%s", msg)
	}
	switch ct := res.ContentType; {
	case len(res.Body) == 0:
		return textResult("ok")
	case strings.Contains(ct, "json"):
		return textResult(compact.JSON(res.Body, d.MaxBytes))
	case strings.HasPrefix(ct, "text/"):
		return textResult(compact.Text(string(res.Body), d.MaxBytes))
	default:
		return textResult(fmt.Sprintf("binary answer (%s, %d bytes) not shown: open it in the web app %s", ct, len(res.Body), d.WebURL))
	}
}
