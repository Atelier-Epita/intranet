// Package openapi indexes the public operations of the services' OpenAPI specs so that MCP clients
// can find, describe and call any intranet feature without one tool per endpoint.
package openapi

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
)

// The specs are copies of services/*/openapi.yaml (gateway browser flows excluded).
//go:generate sh sync.sh

//go:embed gen/*.yaml
var specs embed.FS

var (
	permName = regexp.MustCompile(`\b[a-z][a-z-]*\.[a-z_]+\.[a-z_]+\b`)
	// alternative marks permission expressions that other callers satisfy without step-up.
	alternative = regexp.MustCompile(`(?i)\bor\b|\(scope\)|requester|\bown\b`)
	methods     = []string{"get", "post", "put", "patch", "delete"}
)

// Param is an operation parameter (path or query).
type Param struct {
	Name     string
	In       string
	Required bool
	Desc     string
	Schema   map[string]any
}

// Operation is one public REST operation.
type Operation struct {
	// ID is "<service>.<operationId>".
	ID         string
	Service    string
	Method     string
	Path       string
	Summary    string
	Desc       string
	Permission string
	// StepUp is set when the operation needs a recent second factor, which connectors cannot provide.
	StepUp bool
	// JSON is false when the request body is not JSON (uploads): such operations are web-only.
	JSON         bool
	Params       []Param
	Body         map[string]any
	BodyRequired bool
	doc          map[string]any
}

// ReadOnly reports whether the operation is a GET.
func (o *Operation) ReadOnly() bool { return o.Method == "GET" }

// Catalog is the operation index.
type Catalog struct {
	ops  []*Operation
	byID map[string]*Operation
}

// Load parses the embedded specs.
func Load() (*Catalog, error) {
	files, err := fs.Glob(specs, "gen/*.yaml")
	if err != nil {
		return nil, err
	}
	c := &Catalog{byID: map[string]*Operation{}}
	for _, f := range files {
		b, err := specs.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var doc map[string]any
		if err := yaml.Unmarshal(b, &doc); err != nil {
			return nil, fmt.Errorf("openapi: %s: %w", f, err)
		}
		c.add(strings.TrimSuffix(path.Base(f), ".yaml"), doc)
	}
	sort.Slice(c.ops, func(i, j int) bool { return c.ops[i].ID < c.ops[j].ID })
	return c, nil
}

func (c *Catalog) add(service string, doc map[string]any) {
	paths, _ := doc["paths"].(map[string]any)
	for p, raw := range paths {
		item, _ := raw.(map[string]any)
		if !strings.HasPrefix(p, "/v1/") || truthy(item["x-internal"]) {
			continue
		}
		shared := params(doc, item["parameters"])
		for _, m := range methods {
			op, ok := item[m].(map[string]any)
			if !ok || truthy(op["x-internal"]) {
				continue
			}
			o := newOperation(service, strings.ToUpper(m), p, doc, op)
			o.Params = merge(shared, params(doc, op["parameters"]))
			c.ops = append(c.ops, o)
			c.byID[strings.ToLower(o.ID)] = o
		}
	}
}

func newOperation(service, method, p string, doc, op map[string]any) *Operation {
	o := &Operation{Service: service, Method: method, Path: p, doc: doc, JSON: true}
	o.Summary, _ = op["summary"].(string)
	o.Desc, _ = op["description"].(string)
	o.Permission, _ = op["x-permission"].(string)
	id, _ := op["operationId"].(string)
	if id == "" {
		id = strings.ToLower(method) + strings.ReplaceAll(p, "/", "_")
	}
	o.ID = service + "." + id
	o.StepUp = stepUp(o.Permission, o.Summary+" "+o.Desc)
	if rb, ok := resolve(doc, op["requestBody"]).(map[string]any); ok {
		o.BodyRequired = truthy(rb["required"])
		content, _ := rb["content"].(map[string]any)
		if js, ok := content["application/json"].(map[string]any); ok {
			o.Body, _ = resolve(doc, js["schema"]).(map[string]any)
		} else if len(content) > 0 {
			o.JSON = false
		}
	}
	return o
}

// stepUp reports a documented step-up requirement, or an expression whose permissions are all
// sensitive with no alternative: ambiguous cases are left to the gateway answer.
func stepUp(permission, text string) bool {
	if strings.Contains(strings.ToLower(text), "step-up") {
		return true
	}
	names := permName.FindAllString(permission, -1)
	if len(names) == 0 || alternative.MatchString(permission) {
		return false
	}
	for _, n := range names {
		if p, ok := catalog.Get(n); !ok || !p.Sensitive {
			return false
		}
	}
	return true
}

func params(doc map[string]any, raw any) []Param {
	list, _ := raw.([]any)
	out := make([]Param, 0, len(list))
	for _, r := range list {
		p, ok := resolve(doc, r).(map[string]any)
		if !ok {
			continue
		}
		in, _ := p["in"].(string)
		if in != "path" && in != "query" {
			continue
		}
		name, _ := p["name"].(string)
		desc, _ := p["description"].(string)
		s, _ := resolve(doc, p["schema"]).(map[string]any)
		out = append(out, Param{Name: name, In: in, Required: truthy(p["required"]) || in == "path", Desc: desc, Schema: s})
	}
	return out
}

// merge appends operation params to path-level ones, the operation winning on name clashes.
func merge(shared, own []Param) []Param {
	out := append([]Param{}, own...)
	for _, s := range shared {
		dup := false
		for _, o := range own {
			dup = dup || o.Name == s.Name
		}
		if !dup {
			out = append(out, s)
		}
	}
	return out
}

// resolve follows a local $ref ("#/components/...").
func resolve(doc map[string]any, v any) any {
	for range 8 {
		m, ok := v.(map[string]any)
		if !ok {
			return v
		}
		ref, ok := m["$ref"].(string)
		if !ok {
			return v
		}
		var cur any = doc
		for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
			cm, _ := cur.(map[string]any)
			cur = cm[part]
		}
		v = cur
	}
	return v
}

func truthy(v any) bool {
	b, _ := v.(bool)
	return b
}

// Get returns an operation by ID, case-insensitive; the service prefix may be omitted when unique.
func (c *Catalog) Get(id string) (*Operation, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	if o, ok := c.byID[id]; ok {
		return o, true
	}
	var found *Operation
	for k, o := range c.byID {
		if strings.HasSuffix(k, "."+id) {
			if found != nil {
				return nil, false
			}
			found = o
		}
	}
	return found, found != nil
}

// Len returns the number of indexed operations.
func (c *Catalog) Len() int { return len(c.ops) }

// Services lists the indexed services.
func (c *Catalog) Services() []string {
	var out []string
	for _, o := range c.ops {
		if len(out) == 0 || out[len(out)-1] != o.Service {
			out = append(out, o.Service)
		}
	}
	return out
}
