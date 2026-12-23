package api

import (
	"net/http"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/projects/internal/preset"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

type body = map[string]any

type page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}

// sale creates a project of the owner made from an order of two shirts with an embroidery.
func (x *harness) sale(t *testing.T) (project.Project, []itemView) {
	t.Helper()
	x.authz.Grant(testenv.Owner, PermCreate, authzclient.Scope{All: true})
	if err := x.env.Presets.Seed(t.Context()); err != nil {
		t.Fatal(err)
	}
	order, shirt := ids.New(), ids.New()
	x.env.Sales.Plans[order] = production.Plan{OrderID: order, Number: "C-1", Status: "confirmed", SiteID: "paris", Revision: 1, Lines: []production.Line{
		{LineID: shirt, Kind: "item", Name: "T-shirt", Quantity: 2, Tasks: []production.TaskTemplate{{Name: "Presser", Mode: "per_unit"}}, Producible: true},
		{LineID: ids.New(), ParentLineID: shirt, Kind: "option", Name: "Broderie", Quantity: 2, PerParent: 1, Producible: true},
	}}
	var p project.Project
	x.Expect(x.Call(http.MethodPost, "/v1/projects", testenv.Owner, body{"name": "Vente", "site_id": "paris", "order_id": order}), http.StatusCreated, &p)
	if p.DefaultModule != "production" || !slices.Contains(p.Modules, "production") || p.PresetID == "" {
		t.Fatalf("sale project %+v", p)
	}
	var res production.Synced
	x.Expect(x.Call(http.MethodPost, "/v1/projects/"+p.ID+"/production/sync", testenv.Owner, nil), http.StatusOK, &res)
	if res.Created != 4 {
		t.Fatalf("synced %+v", res)
	}
	var list page[itemView]
	x.Expect(x.Call(http.MethodGet, "/v1/projects/"+p.ID+"/production/items?kind=unit", testenv.Owner, nil), http.StatusOK, &list)
	return p, list.Items
}

func TestProductionOfOwner(t *testing.T) {
	x := newHarness(t)
	p, us := x.sale(t)
	base, u := "/v1/projects/"+p.ID+"/production", us[0]
	if !u.Capabilities["update"] || !u.Options[0].Capabilities["report_failure"] {
		t.Fatalf("capabilities %+v", u)
	}
	call := func(method, path string, in any, status int, out any) {
		t.Helper()
		x.Expect(x.Call(method, path, testenv.Owner, in), status, out)
	}
	item := "/v1/projects/items/" + u.ID
	var changed struct{ Changed int }
	call(http.MethodPost, base+"/status", body{"item_ids": []string{u.ID}, "status": "done", "include_options": true}, 200, &changed)
	var o overview
	call(http.MethodGet, base, nil, 200, &o)
	if changed.Changed != 2 || o.Progress.UnitsDone != 1 || !o.Capabilities["update"] || o.Order.Number != "C-1" {
		t.Fatalf("overview %+v", o)
	}
	var v itemView
	call(http.MethodPatch, item, body{"notes": "ok", "status": "todo"}, 200, &v)
	if v.Status != "todo" || v.Notes != "ok" {
		t.Fatalf("patched %+v", v)
	}
	call(http.MethodGet, "/v1/projects/items/by-code/"+u.Code, nil, 200, &v)
	call(http.MethodGet, item, nil, 200, &v)
	var hist page[production.Event]
	call(http.MethodGet, item+"/history", nil, 200, &hist)
	if len(hist.Items) == 0 {
		t.Fatal("no history")
	}
	if w := x.Call(http.MethodGet, item+"/label.svg?template=checklist", testenv.Owner, nil); w.Code != 200 || w.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("label %d", w.Code)
	}
	call(http.MethodGet, item+"/label.svg?template=nope", nil, 422, nil)
	call(http.MethodPost, base+"/labels", body{}, 202, nil)

	var task production.Task
	call(http.MethodPost, item+"/tasks", body{"name": "Plier"}, 201, &task)
	call(http.MethodPatch, "/v1/projects/tasks/"+task.ID, body{"text": "en trois"}, 200, &task)
	call(http.MethodPost, "/v1/projects/tasks/"+task.ID+"/status", body{"status": "done"}, 200, nil)
	var tasks page[production.Task]
	call(http.MethodGet, base+"/tasks?status=done", nil, 200, &tasks)
	if len(tasks.Items) != 1 || tasks.Items[0].Text != "en trois" {
		t.Fatalf("tasks %+v", tasks)
	}

	var group itemView
	call(http.MethodPost, base+"/groups", body{"name": "Carton", "item_ids": []string{u.ID}}, 201, &group)
	if len(group.Children) != 1 {
		t.Fatalf("group %+v", group)
	}
	call(http.MethodPost, item+"/ungroup", nil, 204, nil)

	var designs page[production.Design]
	call(http.MethodPost, base+"/designs", body{"asset_id": ids.New(), "scope": "order"}, 201, &designs)
	d := base + "/designs/" + designs.Items[0].ID
	call(http.MethodPatch, d, body{"scope": "items", "item_ids": []string{u.ID}}, 200, nil)
	call(http.MethodGet, base+"/designs", nil, 200, &designs)
	call(http.MethodDelete, d, nil, 204, nil)
	call(http.MethodDelete, d, nil, 404, nil)

	var f production.Failure
	call(http.MethodPost, item+"/failure", body{"reason": "Tache", "rebuy": true}, 201, &f)
	if f.NeedID == "" || f.Replacement == nil {
		t.Fatalf("failure %+v", f)
	}
	for _, q := range []string{"/items?kind=x", "/items?limit=x", "/tasks?status=x"} {
		if w := x.Call(http.MethodGet, base+q, testenv.Owner, nil); w.Code < 400 {
			t.Errorf("%s accepted", q)
		}
	}
	call(http.MethodDelete, "/v1/projects/"+p.ID, nil, 204, nil)
	call(http.MethodGet, item, nil, 404, nil)
}

func TestProductionPermissions(t *testing.T) {
	x := newHarness(t)
	p, us := x.sale(t)
	base, item, task := "/v1/projects/"+p.ID+"/production", "/v1/projects/items/"+us[0].ID, "/v1/projects/tasks/"+us[0].Tasks[0].ID
	user := testenv.Stranger
	call := func(method, path string, in any, status int, out any) {
		t.Helper()
		x.Expect(x.Call(method, path, user, in), status, out)
	}
	scope := authzclient.Scope{Projects: []string{p.ID}}
	done, notes := body{"status": "done"}, body{"notes": "x"}

	call(http.MethodGet, base, nil, 404, nil) // the project itself is hidden
	call(http.MethodGet, item, nil, 404, nil)
	call(http.MethodPatch, item, notes, 404, nil)
	call(http.MethodPost, task+"/status", done, 404, nil)
	call(http.MethodGet, "/v1/projects/items/by-code/"+us[0].Code, nil, 404, nil)
	x.authz.Grant(user, PermRead, scope)
	call(http.MethodGet, base, nil, 403, nil)
	call(http.MethodGet, base+"/items", nil, 403, nil)
	call(http.MethodGet, base+"/tasks", nil, 403, nil)
	call(http.MethodGet, base+"/designs", nil, 403, nil)
	call(http.MethodGet, item, nil, 404, nil)

	x.authz.Grant(user, PermItemRead, scope)
	var o overview
	call(http.MethodGet, base, nil, 200, &o)
	if o.Capabilities["update"] {
		t.Fatal("update announced")
	}
	call(http.MethodGet, item, nil, 200, nil)
	call(http.MethodPatch, item, notes, 403, nil)
	call(http.MethodPost, item+"/failure", body{"reason": "x"}, 403, nil)
	call(http.MethodPost, item+"/ungroup", nil, 403, nil)
	call(http.MethodPost, item+"/tasks", body{"name": "x"}, 403, nil)
	call(http.MethodPost, task+"/status", done, 403, nil)
	call(http.MethodPatch, task, body{"text": "x"}, 403, nil)
	call(http.MethodPost, base+"/sync", nil, 403, nil)
	call(http.MethodPost, base+"/labels", body{}, 403, nil)
	call(http.MethodPost, base+"/groups", body{"name": "x", "item_ids": []string{us[0].ID}}, 403, nil)
	call(http.MethodPost, base+"/designs", body{"scope": "order"}, 403, nil)
	call(http.MethodDelete, base+"/designs/"+ids.New(), nil, 403, nil)

	call(http.MethodPatch, item, done, 403, nil) // reading is not enough for a status
	call(http.MethodPatch, "/v1/projects/items/"+us[0].Options[0].ID, done, 403, nil)
	call(http.MethodPost, base+"/status", body{"item_ids": []string{us[0].Options[0].ID}, "status": "done"}, 403, nil)

	// Updating an item does not allow to set its status, and a report does not allow to buy.
	x.authz.Grant(user, PermItemUpdate, scope)
	call(http.MethodPatch, item, notes, 200, nil)
	call(http.MethodPatch, item, done, 403, nil)
	call(http.MethodPost, base+"/status", body{"item_ids": []string{us[0].ID}, "status": "done"}, 403, nil)
	x.authz.Grant(user, PermItemReportFailure, scope)
	var list page[itemView]
	before := len(x.authz.Checks())
	call(http.MethodGet, base+"/items?roots=true", nil, 200, &list)
	if caps := list.Items[0].Capabilities; !caps["update"] || !caps["report_failure"] || caps["print"] {
		t.Fatalf("capabilities %v", caps)
	}
	if n := len(x.authz.Checks()) - before; n > 6 {
		t.Errorf("%d authz calls for a list", n)
	}
	var f production.Failure
	call(http.MethodPost, item+"/failure", body{"reason": "x", "rebuy": true}, 201, &f)
	if !f.NeedFailed || f.NeedID != "" {
		t.Fatalf("failure %+v", f)
	}
}

// Setting a status is production work: participants may, with or without tasks on the item.
func TestParticipantSetsStatus(t *testing.T) {
	x := newHarness(t)
	p, us := x.sale(t)
	for _, perm := range project.ParticipantPermissions {
		x.authz.Grant(testenv.Member, perm, authzclient.Scope{Projects: []string{p.ID}})
	}
	option, bulk := "/v1/projects/items/"+us[0].Options[0].ID, "/v1/projects/"+p.ID+"/production/status"
	patch := func(in body, status int) (v itemView) {
		t.Helper()
		var out any
		if status == http.StatusOK {
			out = &v
		}
		x.Expect(x.Call(http.MethodPatch, option, testenv.Member, in), status, out)
		return v
	}
	v := patch(body{"status": "waiting", "waiting_reason": "customer", "waiting_note": "Texte à valider"}, 200)
	if v.Status != "waiting" || v.WaitingReason != "customer" || len(v.Tasks) != 0 || !v.Capabilities["update_task"] || v.Capabilities["update"] {
		t.Fatalf("waiting %+v", v)
	}
	if v = patch(body{"status": "done"}, 200); v.Status != "done" {
		t.Fatalf("done %+v", v)
	}
	patch(body{"notes": "x"}, 403)
	patch(body{"notes": "x", "status": "todo"}, 403)
	patch(body{}, 403)
	if it, err := x.env.Production.Item(t.Context(), us[0].Options[0].ID); err != nil || it.Status != "done" || it.Notes != "" {
		t.Fatalf("refused patch applied %+v %v", it, err)
	}
	var changed struct{ Changed int }
	x.Expect(x.Call(http.MethodPost, bulk, testenv.Member, body{"item_ids": []string{us[1].ID}, "status": "done", "include_options": true}), http.StatusOK, &changed)
	if changed.Changed != 2 {
		t.Fatalf("changed %+v", changed)
	}
	x.authz.Grant(testenv.Member, PermItemUpdate, authzclient.Scope{Projects: []string{p.ID}})
	if v = patch(body{"notes": "x", "status": "todo"}, 200); v.Status != "todo" || v.Notes != "x" {
		t.Fatalf("both %+v", v)
	}
}

func TestItemFiles(t *testing.T) {
	x := newHarness(t)
	_, us := x.sale(t)
	ask := func(user, owner, action string, status int) {
		t.Helper()
		x.Expect(x.Call(http.MethodPost, "/internal/v1/attachments/authorize", user, body{"owner": owner, "action": action}), status, nil)
	}
	arn := us[0].ARN().String()
	ask(testenv.Owner, arn, "write", 204)
	ask(testenv.Stranger, arn, "read", 404)
	ask(testenv.Owner, production.ItemARN("lyon", us[0].ID).String(), "read", 404)
	ask(testenv.Owner, production.ItemARN("paris", ids.New()).String(), "read", 404)
	x.authz.Grant(testenv.Stranger, PermItemRead, authzclient.Scope{All: true})
	ask(testenv.Stranger, arn, "read", 204)
	ask(testenv.Stranger, arn, "write", 403)
}

func TestPresetsAPI(t *testing.T) {
	x := newHarness(t)
	if err := x.env.Presets.Seed(t.Context()); err != nil {
		t.Fatal(err)
	}
	call := func(user, method, path string, in any, status int, out any) {
		t.Helper()
		x.Expect(x.Call(method, "/v1/projects"+path, user, in), status, out)
	}
	in := body{"name": "Couture", "purpose": "general", "modules": []string{"files"}, "tags": []string{"tissu"},
		"needs": []body{{"kind": "material", "description": "Fil", "quantity": 1}}}
	call(testenv.Stranger, http.MethodPost, "/presets", in, 403, nil)
	call("", http.MethodGet, "/presets", nil, 401, nil)
	x.authz.Grant(testenv.Owner, PermPresetManage, authzclient.Scope{All: true})
	x.authz.Grant(testenv.Owner, PermCreate, authzclient.Scope{All: true})
	var p preset.Preset
	call(testenv.Owner, http.MethodPost, "/presets", in, 201, &p)
	call(testenv.Stranger, http.MethodGet, "/presets/"+p.ID, nil, 403, nil)
	call(testenv.Owner, http.MethodGet, "/presets/"+p.ID, nil, 200, &p)
	in["name"], in["version"] = "Broderie", 9
	call(testenv.Owner, http.MethodPut, "/presets/"+p.ID, in, 409, nil)
	in["version"] = 1
	call(testenv.Owner, http.MethodPut, "/presets/"+p.ID, in, 200, &p)
	var list page[preset.Preset]
	call(testenv.Stranger, http.MethodGet, "/presets?purpose=general&limit=2", nil, 200, &list)
	if len(list.Items) != 2 || list.NextCursor == "" {
		t.Fatalf("list %+v", list)
	}
	call(testenv.Stranger, http.MethodGet, "/presets?purpose=x", nil, 422, nil)

	var pr project.Project
	call(testenv.Owner, http.MethodPost, "", body{"name": "Sac", "site_id": "paris", "preset_id": p.ID}, 201, &pr)
	if pr.PresetID != p.ID || !slices.Equal(pr.Modules, []string{"files"}) || !slices.Equal(pr.Tags, []string{"tissu"}) {
		t.Fatalf("project %+v", pr)
	}
	var needs page[body]
	call(testenv.Owner, http.MethodGet, "/"+pr.ID+"/needs", nil, 200, &needs)
	if len(needs.Items) != 1 {
		t.Fatalf("needs %+v", needs)
	}
	call(testenv.Owner, http.MethodPatch, "/"+pr.ID, body{"modules": []string{"costs", "files"}}, 200, &pr)
	if !slices.Equal(pr.Modules, []string{"costs", "files"}) {
		t.Fatalf("modules %v", pr.Modules)
	}
	call(testenv.Owner, http.MethodPatch, "/"+pr.ID, body{"modules": []string{"nope"}}, 422, nil)
	call(testenv.Owner, http.MethodPost, "", body{"name": "Sac", "site_id": "paris", "preset_id": ids.New()}, 422, nil)
	call(testenv.Owner, http.MethodDelete, "/presets/"+p.ID, nil, 204, nil)
	call(testenv.Owner, http.MethodDelete, "/presets/"+p.ID, nil, 404, nil)
}

func TestOldProjectsHaveModules(t *testing.T) {
	x := newHarness(t)
	p := x.env.Create(t, testenv.Owner, "Ancien")
	sold := x.env.Create(t, testenv.Owner, "Vente")
	for id, order := range map[string]any{p.ID: nil, sold.ID: ids.New()} {
		if _, err := x.env.Store.Projects.UpdateByID(t.Context(), id, body{"$unset": body{"modules": ""}, "$set": body{"order_id": order}}); err != nil {
			t.Fatal(err)
		}
	}
	var list page[project.Project]
	x.Expect(x.Call(http.MethodGet, "/v1/projects?mine=true", testenv.Owner, nil), http.StatusOK, &list)
	if len(list.Items) != 2 || len(list.Items[0].Modules) != 7 || slices.Contains(list.Items[0].Modules, "production") ||
		len(list.Items[1].Modules) != 8 || list.Items[1].DefaultModule != "production" {
		t.Fatalf("projects %+v", list.Items)
	}
}
