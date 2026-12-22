package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

type taskBody struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	AssigneeID string `json:"assignee_id"`
	ItemID     string `json:"item_id"`
}

type itemBody struct {
	ID           string          `json:"id"`
	Code         string          `json:"code"`
	Kind         string          `json:"kind"`
	Status       string          `json:"status"`
	ParentID     string          `json:"parent_id"`
	Notes        string          `json:"notes"`
	Tasks        []taskBody      `json:"tasks"`
	Children     []itemBody      `json:"children"`
	Capabilities map[string]bool `json:"capabilities"`
}

type projectOrder struct {
	orderBody
	ProjectID string `json:"project_id"`
}

const user2 = "00000000-0000-4000-8000-0000000000d4"

// hoodieOrder creates and confirms an order of qty hoodies (a per-order and two per-unit tasks).
func (x *harness) hoodieOrder(t *testing.T, qty int) projectOrder {
	t.Helper()
	p, err := x.env.Catalog.CreateProduct(testkit.As(testenv.Seller), catalog.ProductInput{SKU: "HOODIE", Name: "Hoodie", Kind: catalog.KindGood,
		Unit: "pièce", PriceCents: 3000, VATRateBP: 2000, Active: true, Tasks: []catalog.TaskTemplate{
			{Name: "Digitaliser", Mode: catalog.TaskPerOrder}, {Name: "Broder", Mode: catalog.TaskPerUnit}, {Name: "Emballer", Mode: catalog.TaskPerUnit}}})
	if err != nil {
		t.Fatal(err)
	}
	var o projectOrder
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders", testenv.Seller, orderBodyOf("paris", p.ID, qty)), http.StatusCreated, &o)
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders/"+o.ID+"/status", testenv.Seller, map[string]string{"status": "confirmed"}), http.StatusOK, &o)
	return o
}

func TestProductionAPI(t *testing.T) {
	x := newHarness(t)
	o := x.hoodieOrder(t, 3)
	base := "/v1/sales/orders/" + o.ID
	if !o.Capabilities["project"] || o.Capabilities["sync"] {
		t.Fatalf("confirmed order capabilities %+v", o.Capabilities)
	}

	// Creating the project needs the order update permission.
	x.expect(x.Call(http.MethodPost, base+"/project", testenv.Reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, base+"/project", "", nil), http.StatusUnauthorized, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders/nope/project", testenv.Seller, nil), http.StatusNotFound, nil)
	x.expect(x.Call(http.MethodPost, base+"/project", testenv.Seller, nil), http.StatusCreated, &o)
	if o.ProjectID == "" || o.Status != "in_production" || o.Capabilities["project"] || !o.Capabilities["sync"] || len(x.env.Projects.Created) != 1 {
		t.Fatalf("project %+v", o)
	}
	x.expect(x.Call(http.MethodPost, base+"/project", testenv.Seller, nil), http.StatusConflict, nil)

	// Items: a seller may act, a reader only reads, a stranger sees nothing.
	var items listPage[itemBody]
	x.expect(x.Call(http.MethodGet, "/v1/sales/items?order="+o.ID, testenv.Seller, nil), http.StatusOK, &items)
	if len(items.Items) != 3 || len(items.Items[0].Tasks) != 2 || !items.Items[0].Capabilities["update_task"] || !items.Items[0].Capabilities["print"] {
		t.Fatalf("seller items %+v", items)
	}
	var seen listPage[itemBody]
	x.expect(x.Call(http.MethodGet, "/v1/sales/items?order="+o.ID, testenv.Reader, nil), http.StatusOK, &seen)
	if len(seen.Items) != 3 || seen.Items[0].Capabilities["update_task"] || seen.Items[0].Capabilities["update"] {
		t.Fatalf("reader items %+v", seen.Items[0].Capabilities)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/items?order="+o.ID, testenv.Stranger, nil), http.StatusOK, &seen)
	if len(seen.Items) != 0 {
		t.Fatal("a stranger sees items")
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/items?order=nope", testenv.Seller, nil), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/items?kind=box", testenv.Seller, nil), http.StatusUnprocessableEntity, nil)
	var page listPage[itemBody]
	x.expect(x.Call(http.MethodGet, "/v1/sales/items?order="+o.ID+"&limit=2", testenv.Seller, nil), http.StatusOK, &page)
	if len(page.Items) != 2 || page.NextCursor == "" {
		t.Fatalf("paging %+v", page)
	}

	first := items.Items[0]
	var one, scanned itemBody
	x.expect(x.Call(http.MethodGet, "/v1/sales/items/"+first.ID, testenv.Reader, nil), http.StatusOK, &one)
	x.expect(x.Call(http.MethodGet, "/v1/sales/items/"+first.ID, testenv.Stranger, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/items/nope", testenv.Seller, nil), http.StatusNotFound, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/items/by-code/"+strings.ToLower(first.Code), testenv.Seller, nil), http.StatusOK, &scanned)
	if one.ID != first.ID || scanned.ID != first.ID {
		t.Fatalf("read %+v / scanned %+v", one, scanned)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/items/by-code/"+first.Code, testenv.Stranger, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/items/by-code/P-ZZZZZZZZ", testenv.Seller, nil), http.StatusNotFound, nil)

	// Tasks.
	broder := first.Tasks[0]
	var changed struct {
		Items []taskBody `json:"items"`
	}
	st := "/v1/sales/tasks/" + broder.ID + "/status"
	x.expect(x.Call(http.MethodPost, st, testenv.Reader, map[string]any{"status": "in_progress"}), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, st, testenv.Seller, map[string]any{"status": "failed"}), http.StatusConflict, nil)
	x.expect(x.Call(http.MethodPost, st, testenv.Seller, map[string]any{"status": "nope"}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPost, st, testenv.Seller, map[string]any{}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/tasks/nope/status", testenv.Seller, map[string]any{"status": "done"}), http.StatusNotFound, nil)
	x.expect(x.Call(http.MethodPost, st, testenv.Seller, map[string]any{"status": "in_progress"}), http.StatusOK, &changed)
	if len(changed.Items) != 1 || changed.Items[0].Status != "in_progress" {
		t.Fatalf("status %+v", changed)
	}
	var task taskBody
	tp := "/v1/sales/tasks/" + broder.ID
	x.expect(x.Call(http.MethodPatch, tp, testenv.Reader, map[string]any{"assignee_id": user2}), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPatch, tp, testenv.Seller, map[string]any{"assignee_id": "nope"}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPatch, tp, testenv.Seller, map[string]any{"text": strings.Repeat("é", 2001)}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPatch, tp, testenv.Seller, map[string]any{"assignee_id": user2}), http.StatusOK, &task)
	if task.AssigneeID != user2 {
		t.Fatalf("assignee %+v", task)
	}
	var tasks listPage[taskBody]
	x.expect(x.Call(http.MethodGet, "/v1/sales/tasks?assignee="+user2, testenv.Seller, nil), http.StatusOK, &tasks)
	if len(tasks.Items) != 1 || tasks.Items[0].ID != broder.ID {
		t.Fatalf("tasks of the assignee %+v", tasks)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/tasks?order_level=true&order="+o.ID, testenv.Seller, nil), http.StatusOK, &tasks)
	if len(tasks.Items) != 1 || tasks.Items[0].Name != "Digitaliser" || tasks.Items[0].ItemID != "" {
		t.Fatalf("order tasks %+v", tasks)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/tasks?status=bogus", testenv.Seller, nil), http.StatusUnprocessableEntity, nil)

	// Items: notes, extra task, history.
	ip := "/v1/sales/items/" + first.ID
	x.expect(x.Call(http.MethodPatch, ip, testenv.Reader, map[string]any{"notes": "x"}), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPatch, ip, testenv.Seller, map[string]any{"notes": strings.Repeat("é", 2001)}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPatch, ip, testenv.Seller, map[string]any{"notes": "Texte « Léa »"}), http.StatusOK, &one)
	if one.Notes != "Texte « Léa »" || len(one.Tasks) != 2 {
		t.Fatalf("patched %+v", one)
	}
	x.expect(x.Call(http.MethodPost, ip+"/tasks", testenv.Seller, map[string]any{"name": ""}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPost, ip+"/tasks", testenv.Seller, map[string]any{"name": "Reprise"}), http.StatusCreated, &task)
	var history struct {
		Items []struct {
			Action string `json:"action"`
		} `json:"items"`
	}
	x.expect(x.Call(http.MethodGet, ip+"/history", testenv.Reader, nil), http.StatusOK, &history)
	// Newest first: the added task, the notes, the assignee, the started task and the creation.
	if len(history.Items) != 5 || history.Items[0].Action != "task_added" || history.Items[4].Action != "created" {
		t.Fatalf("history %+v", history)
	}

	// Labels.
	w := x.Call(http.MethodGet, ip+"/label.svg?template=small", testenv.Reader, nil)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(w.Body.String(), first.Code) {
		t.Fatalf("label %d %s %s", w.Code, w.Header().Get("Content-Type"), w.Body)
	}
	x.expect(x.Call(http.MethodGet, ip+"/label.svg?template=huge", testenv.Seller, nil), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodGet, ip+"/label.svg", testenv.Stranger, nil), http.StatusForbidden, nil)
}

func TestProductionGroupsLabelsAndProgress(t *testing.T) {
	x := newHarness(t)
	o := x.hoodieOrder(t, 3)
	base := "/v1/sales/orders/" + o.ID
	x.expect(x.Call(http.MethodPost, base+"/project", testenv.Seller, nil), http.StatusCreated, &o)
	var items listPage[itemBody]
	x.expect(x.Call(http.MethodGet, "/v1/sales/items?order="+o.ID, testenv.Seller, nil), http.StatusOK, &items)
	ids := []string{items.Items[0].ID, items.Items[1].ID}

	x.expect(x.Call(http.MethodPost, base+"/groups", testenv.Reader, map[string]any{"name": "Carton", "item_ids": ids}), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, base+"/groups", testenv.Seller, map[string]any{"name": "Carton", "item_ids": []string{}}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPost, base+"/groups", testenv.Seller, map[string]any{"name": "Carton", "item_ids": []string{"nope"}}), http.StatusUnprocessableEntity, nil)
	var g itemBody
	x.expect(x.Call(http.MethodPost, base+"/groups", testenv.Seller, map[string]any{"name": "Carton", "item_ids": ids}), http.StatusCreated, &g)
	if g.Kind != "group" || len(g.Children) != 2 || g.Children[0].ParentID != g.ID || !g.Capabilities["update"] {
		t.Fatalf("group %+v", g)
	}
	var kids listPage[itemBody]
	x.expect(x.Call(http.MethodGet, "/v1/sales/items?parent="+g.ID, testenv.Seller, nil), http.StatusOK, &kids)
	x.expect(x.Call(http.MethodGet, "/v1/sales/items?order="+o.ID+"&roots=true", testenv.Seller, nil), http.StatusOK, &items)
	if len(kids.Items) != 2 || len(items.Items) != 2 {
		t.Fatalf("children %d, roots %d", len(kids.Items), len(items.Items))
	}

	// Cascade from a task of the group.
	var pack taskBody
	x.expect(x.Call(http.MethodPost, "/v1/sales/items/"+g.ID+"/tasks", testenv.Seller, map[string]any{"name": "Emballer"}), http.StatusCreated, &pack)
	var changed struct {
		Items []taskBody `json:"items"`
	}
	x.expect(x.Call(http.MethodPost, "/v1/sales/tasks/"+pack.ID+"/status", testenv.Seller, map[string]any{"status": "done", "cascade": true}), http.StatusOK, &changed)
	if len(changed.Items) != 3 {
		t.Fatalf("cascade changed %d tasks", len(changed.Items))
	}

	// Labels: the group and the loose unit by default.
	var out struct {
		Requested int `json:"requested"`
	}
	x.expect(x.Call(http.MethodPost, base+"/labels", testenv.Reader, map[string]any{}), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, base+"/labels", testenv.Seller, map[string]any{"copies": 99}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPost, base+"/labels", testenv.Seller, map[string]any{"template": "small", "copies": 2}), http.StatusAccepted, &out)
	if out.Requested != 2 {
		t.Fatalf("requested %d", out.Requested)
	}

	// Progress follows the items the caller may read.
	var p struct {
		Items      int            `json:"items"`
		Done       int            `json:"done"`
		Percent    int            `json:"percent"`
		TasksTotal int            `json:"tasks_total"`
		Tasks      map[string]int `json:"tasks"`
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/production/progress?order="+o.ID, testenv.Reader, nil), http.StatusOK, &p)
	if p.Items != 3 || p.Done != 0 || p.TasksTotal != 8 || p.Tasks["done"] != 3 {
		t.Fatalf("progress %+v", p)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/production/progress?project="+o.ProjectID, testenv.Stranger, nil), http.StatusOK, &p)
	if p.Items != 0 || p.TasksTotal != 0 {
		t.Fatalf("stranger progress %+v", p)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/production/progress", testenv.Seller, nil), http.StatusUnprocessableEntity, nil)

	// Ungroup and sync.
	x.expect(x.Call(http.MethodPost, "/v1/sales/items/"+g.Children[0].ID+"/ungroup", testenv.Reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/items/"+g.Children[0].ID+"/ungroup", testenv.Seller, nil), http.StatusNoContent, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/items/"+g.Children[0].ID+"/ungroup", testenv.Seller, nil), http.StatusConflict, nil)
	var synced struct {
		Created, Tasks, Cancelled, Kept int
	}
	x.expect(x.Call(http.MethodPost, base+"/production/sync", testenv.Reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, base+"/production/sync", testenv.Seller, nil), http.StatusOK, &synced)
	if synced.Created != 0 || synced.Cancelled != 0 {
		t.Fatalf("sync %+v", synced)
	}
}
