package openapi

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

const fixture = `
paths:
  /internal/v1/x:
    post: {operationId: internalOnly}
  /v1/things:
    x-internal: false
    parameters:
      - {name: site, in: query, schema: {type: string}}
      - {name: q, in: query, schema: {type: string}}
    get:
      operationId: listThings
      summary: List things
      x-permission: shop.thing.read (scope)
      parameters:
        - $ref: '#/components/parameters/limit'
        - {name: q, in: query, required: true, description: "Prefix\n  search", schema: {type: string}}
        - {name: X-Trace, in: header, schema: {type: string}}
    post:
      summary: Create a thing
      requestBody:
        required: true
        content: {application/json: {schema: {$ref: '#/components/schemas/ThingInput'}}}
  /v1/things/{id}:
    get: {operationId: getThing, x-permission: shop.secret.read}
    put:
      operationId: uploadThing
      requestBody: {content: {multipart/form-data: {schema: {type: object}}}}
    delete: {operationId: deleteThing, x-internal: true}
  /v1/other:
    get: {operationId: listOther, description: Unrelated clash}
components:
  parameters:
    limit: {name: limit, in: query, schema: {type: integer, minimum: 1, maximum: 50, default: 25}}
  schemas:
    Kind: {type: string, enum: [a, b, c, d, e, f, g, h, i, j, k, l, m, n]}
    Base:
      type: object
      required: [name]
      properties: {name: {type: string}, id: {type: string, readOnly: true}}
    ThingInput:
      allOf:
        - $ref: '#/components/schemas/Base'
        - type: object
          properties:
            kind: {$ref: '#/components/schemas/Kind'}
            at: {type: [string, "null"], format: date-time}
            tags: {type: array, items: {type: string}}
            meta: {type: object, additionalProperties: {type: integer}}
            mode: {const: fast}
            target: {oneOf: [{type: string}, {type: integer}]}
            deep: {type: object, properties: {a: {type: object, properties: {b: {type: object, properties: {c: {type: string}}}}}}}
            free: {}
            bag: {type: object}
`

func fixtureCatalog(t *testing.T) *Catalog {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(fixture), &doc); err != nil {
		t.Fatal(err)
	}
	c := &Catalog{byID: map[string]*Operation{}}
	c.add("shop", doc)
	return c
}

func TestAddSkipsInternalAndMergesParams(t *testing.T) {
	c := fixtureCatalog(t)
	ids := []string{}
	for _, o := range c.ops {
		ids = append(ids, o.ID)
	}
	slices.Sort(ids)
	want := []string{"shop.getThing", "shop.listOther", "shop.listThings", "shop.post_v1_things", "shop.uploadThing"}
	if !slices.Equal(ids, want) {
		t.Fatalf("ids = %v", ids)
	}
	o, _ := c.Get("shop.listthings")
	var names []string
	for _, p := range o.Params {
		names = append(names, p.Name)
		if p.Name == "q" && !p.Required {
			t.Error("operation param must override the path-level one")
		}
	}
	if !slices.Equal(names, []string{"limit", "q", "site"}) {
		t.Errorf("params = %v", names)
	}
	if up, _ := c.Get("uploadThing"); up.JSON {
		t.Error("multipart body must be flagged web-only")
	}
	if g, _ := c.Get("getThing"); len(g.Params) != 0 {
		t.Errorf("getThing params = %+v", g.Params)
	}
}

func TestGet(t *testing.T) {
	c := fixtureCatalog(t)
	if _, ok := c.Get("SHOP.GETTHING"); !ok {
		t.Error("ids are case-insensitive")
	}
	if _, ok := c.Get("getThing"); !ok {
		t.Error("service prefix is optional when unique")
	}
	if _, ok := c.Get("nothing"); ok {
		t.Error("unknown id found")
	}
	c.byID["other.getthing"] = c.byID["shop.getthing"]
	if _, ok := c.Get("getThing"); ok {
		t.Error("ambiguous id must not resolve")
	}
}

func TestStepUp(t *testing.T) {
	cases := []struct {
		perm, text string
		want       bool
	}{
		{"finance.account.manage", "", true},
		{"finance.account.manage, settings.site.manage", "", true},
		{"requester or finance.expense.approve", "", false},
		{"finance.account.manage (scope)", "", false},
		{"finance.account.manage, finance.purchase.read for project budgets", "", false},
		{"inventory.item.read", "", false},
		{"nope.thing.read", "", false},
		{"", "Decrypted identity (step-up, audited)", true},
		{"", "", false},
	}
	for _, c := range cases {
		if got := stepUp(c.perm, c.text); got != c.want {
			t.Errorf("stepUp(%q, %q) = %v", c.perm, c.text, got)
		}
	}
}

func TestDescribe(t *testing.T) {
	c := fixtureCatalog(t)
	o, _ := c.Get("shop.post_v1_things")
	got := o.Describe()
	for _, want := range []string{
		"shop.post_v1_things POST /v1/things - Create a thing",
		`kind: "a"|"b"|"c"|"d"|"e"|"f"|"g"|"h"|"i"|"j"|"k"|"l"|…`,
		"name*: string", "at: string(date-time)", "tags: string[]", "meta: {[k]: int}", `mode: "fast"`,
		"target: string|int", "deep: {a: {b: object}}", "free: any", "bag: object", "body*: {",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("describe misses %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "id:") {
		t.Error("readOnly fields must be hidden from bodies")
	}
	l, _ := c.Get("listThings")
	list := l.Describe()
	for _, want := range []string{"perm: shop.thing.read (scope)", "limit (query): int(1..50,=25)", "q* (query): string - Prefix search"} {
		if !strings.Contains(list, want) {
			t.Errorf("describe misses %q in:\n%s", want, list)
		}
	}
	if up, _ := c.Get("uploadThing"); !strings.HasSuffix(up.Line(), "[upload: web app only]") {
		t.Errorf("upload line = %q", up.Line())
	}
	g, _ := c.Get("getThing")
	g.StepUp = true
	if !strings.HasSuffix(g.Line(), "[step-up: web app only]") {
		t.Errorf("step-up line = %q", g.Line())
	}
	long := &Operation{ID: "x", Desc: strings.Repeat("é", maxDesc+5)}
	if d := long.Describe(); !strings.HasSuffix(d, "…") {
		t.Error("long descriptions must be clipped")
	}
}

func TestSearch(t *testing.T) {
	c := fixtureCatalog(t)
	if got := c.Search("thing create", "", 10); len(got) != 1 || got[0].ID != "shop.post_v1_things" {
		t.Errorf("search = %v", got)
	}
	if got := c.Search("things", "", 1); len(got) != 1 {
		t.Errorf("limit not applied: %d", len(got))
	}
	if got := c.Search("clash", "", 10); len(got) != 1 {
		t.Errorf("description match = %v", got)
	}
	if got := c.Search("thing", "other", 10); len(got) != 0 {
		t.Errorf("service filter = %v", got)
	}
	if got := c.Search("", "SHOP", 100); len(got) != len(c.ops) {
		t.Errorf("empty query = %d", len(got))
	}
}

func TestLoadEmbeddedSpecs(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Len() < 300 {
		t.Errorf("only %d operations", c.Len())
	}
	svcs := c.Services()
	if slices.Contains(svcs, "gateway") || !slices.Contains(svcs, "inventory") {
		t.Errorf("services = %v", svcs)
	}
	for _, id := range []string{"search.search", "members.listMembers", "inventory.listItems", "borrowing.listSheets", "events.listEvents"} {
		if _, ok := c.Get(id); !ok {
			t.Errorf("curated operation %s missing", id)
		}
	}
}

// The embedded copies must equal the services' specs: run `go generate ./...` after editing one.
func TestEmbeddedSpecsAreUpToDate(t *testing.T) {
	sources, _ := filepath.Glob("../../../*/openapi.yaml")
	n := 0
	for _, src := range sources {
		svc := filepath.Base(filepath.Dir(src))
		if svc == "gateway" || svc == "mcp" {
			continue
		}
		n++
		want, _ := os.ReadFile(src)
		got, err := specs.ReadFile("gen/" + svc + ".yaml")
		if err != nil || string(got) != string(want) {
			t.Errorf("gen/%s.yaml is stale: run go generate ./... in services/mcp", svc)
		}
	}
	if files, _ := specs.ReadDir("gen"); len(files) != n || n == 0 {
		t.Errorf("embedded %d specs, services have %d", len(files), n)
	}
}
