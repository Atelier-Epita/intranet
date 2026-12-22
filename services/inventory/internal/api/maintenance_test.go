package api

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/inventory/internal/maintenance"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestMaintenancePlans(t *testing.T) {
	e := newAPI(t)
	it := e.id("/v1/inventory/items", map[string]any{"kind": "machine", "name": "Laser", "site_id": "paris"})
	const base = "/v1/inventory/maintenance"
	pl := e.id(base+"/plans", map[string]any{"item_id": it, "title": "Nettoyer", "every_days": 7, "assignee_id": "u2"})
	if e.lastCheck() != PermMaintenance+" atl:inventory:paris:maintenance/*" {
		t.Fatal(e.lastCheck())
	}
	e.expect(http.StatusNotFound, http.MethodPost, base+"/plans", map[string]any{"item_id": "missing", "title": "x", "every_days": 1})
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, base+"/plans", map[string]any{"item_id": it, "title": "x"})
	e.expect(http.StatusBadRequest, http.MethodPost, base+"/plans", "{")

	got := e.expect(http.StatusOK, http.MethodGet, base+"/plans/"+pl, nil).m()
	if got["title"] != "Nettoyer" || !strings.HasPrefix(e.lastCheck(), PermRead+" ") {
		t.Fatalf("get %v", got)
	}
	e.expect(http.StatusNotFound, http.MethodGet, base+"/plans/missing", nil)
	up := e.expect(http.StatusOK, http.MethodPatch, base+"/plans/"+pl, map[string]any{"title": "Nettoyer la lentille"}).m()
	if up["title"] != "Nettoyer la lentille" {
		t.Fatal(up)
	}
	e.expect(http.StatusBadRequest, http.MethodPatch, base+"/plans/"+pl, "[")

	var plans struct {
		Items []maintenance.Plan `json:"items"`
	}
	e.expect(http.StatusOK, http.MethodGet, base+"/plans?site=paris&item="+it, nil).json(&plans)
	if len(plans.Items) != 1 {
		t.Fatalf("plans %+v", plans)
	}
	e.expect(http.StatusBadRequest, http.MethodGet, base+"/plans?limit=-1", nil)

	e.Clock.Advance(8 * 24 * time.Hour)
	if n, err := e.Maintenance.Generate(testenv.Ctx()); err != nil || n != 1 {
		t.Fatalf("generate %d %v", n, err)
	}
	var tasks struct {
		Items []maintenance.TaskView `json:"items"`
	}
	e.expect(http.StatusOK, http.MethodGet, base+"/tasks?assignee=u2", nil).json(&tasks)
	if len(tasks.Items) != 1 {
		t.Fatalf("tasks %+v", tasks)
	}
	e.expect(http.StatusBadRequest, http.MethodGet, base+"/tasks?cursor=@", nil)
	task := tasks.Items[0].ID
	e.expect(http.StatusNotFound, http.MethodPost, base+"/tasks/missing/complete", nil)
	e.expect(http.StatusBadRequest, http.MethodPost, base+"/tasks/"+task+"/complete", "x")
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, base+"/tasks/"+task+"/complete", map[string]any{"notes": strings.Repeat("x", 4001)})
	done := e.expect(http.StatusOK, http.MethodPost, base+"/tasks/"+task+"/complete", map[string]any{"notes": "ok"}).m()
	if done["open_task"] != nil || done["last_done_at"] == nil {
		t.Fatalf("complete %v", done)
	}

	e.grant(PermRead)
	e.expect(http.StatusForbidden, http.MethodPatch, base+"/plans/"+pl, map[string]any{"title": "x"})
	e.expect(http.StatusForbidden, http.MethodDelete, base+"/plans/"+pl, nil)
	e.expect(http.StatusForbidden, http.MethodPost, base+"/plans", map[string]any{"item_id": it, "title": "x", "every_days": 1})
	e.authz.Grant("*", PermRead, onSite("strasbourg"))
	e.expect(http.StatusOK, http.MethodGet, base+"/plans", nil).json(&plans)
	if len(plans.Items) != 0 {
		t.Fatal("scope ignored")
	}
	e.grant(PermMaintenance)
	e.expect(http.StatusForbidden, http.MethodGet, base+"/tasks", nil)
	e.expect(http.StatusNoContent, http.MethodDelete, base+"/plans/"+pl, nil)
	e.expect(http.StatusNotFound, http.MethodDelete, base+"/plans/"+pl, nil)
}

func TestIssues(t *testing.T) {
	e := newAPI(t)
	it := e.id("/v1/inventory/items", map[string]any{"kind": "tool", "name": "Scie", "site_id": "paris", "project_id": "p1"})
	const base = "/v1/inventory/issues"
	id := e.id(base, map[string]any{"item_id": it, "title": "Lame cassée", "description": "dents"})
	if !strings.HasPrefix(e.lastCheck(), PermIssueReport+" atl:inventory:paris:issue/") {
		t.Fatal(e.lastCheck())
	}
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, base, map[string]any{"item_id": "missing", "title": "x"})
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, base, map[string]any{"item_id": it})
	e.expect(http.StatusBadRequest, http.MethodPost, base, "{")

	got := e.expect(http.StatusOK, http.MethodGet, base+"/"+id, nil).m()
	if got["status"] != "open" || got["reported_by"] == nil {
		t.Fatalf("get %v", got)
	}
	e.expect(http.StatusNotFound, http.MethodGet, base+"/missing", nil)

	var page struct {
		Items []map[string]any `json:"items"`
	}
	e.expect(http.StatusOK, http.MethodGet, base+"?site=paris&status=open&item="+it+"&project=p1", nil).json(&page)
	if len(page.Items) != 1 {
		t.Fatalf("list %+v", page)
	}
	e.expect(http.StatusUnprocessableEntity, http.MethodGet, base+"?status=x", nil)
	e.expect(http.StatusBadRequest, http.MethodGet, base+"?limit=x", nil)

	// The reporter edits their own issue without the handle permission, but cannot assign it.
	e.grant(PermRead, PermIssueReport)
	e.expect(http.StatusOK, http.MethodPatch, base+"/"+id, map[string]any{"description": "trois dents"})
	e.expect(http.StatusForbidden, http.MethodPatch, base+"/"+id, map[string]any{"assignee_id": "u3"})
	e.expect(http.StatusForbidden, http.MethodPut, base+"/"+id+"/status", map[string]any{"status": "in_progress"})
	e.user = other
	e.expect(http.StatusForbidden, http.MethodPatch, base+"/"+id, map[string]any{"description": "x"})

	e.grant(allPerms...)
	e.expect(http.StatusOK, http.MethodPatch, base+"/"+id, map[string]any{"assignee_id": "u3"})
	e.expect(http.StatusBadRequest, http.MethodPatch, base+"/"+id, "[")
	e.expect(http.StatusNotFound, http.MethodPatch, base+"/missing", map[string]any{"title": "x"})
	st := e.expect(http.StatusOK, http.MethodPut, base+"/"+id+"/status", map[string]any{"status": "resolved", "resolution": "lame changée"}).m()
	if st["status"] != "resolved" || st["resolution"] != "lame changée" {
		t.Fatal(st)
	}
	for _, body := range []map[string]any{{"status": "x"}, {"status": "open", "resolution": strings.Repeat("x", 4001)}} {
		e.expect(http.StatusUnprocessableEntity, http.MethodPut, base+"/"+id+"/status", body)
	}
	e.expect(http.StatusNotFound, http.MethodPut, base+"/missing/status", map[string]any{"status": "resolved"})

	e.grant()
	e.expect(http.StatusForbidden, http.MethodGet, base, nil)
	e.expect(http.StatusForbidden, http.MethodPost, base, map[string]any{"item_id": it, "title": "x"})
	e.expect(http.StatusForbidden, http.MethodGet, base+"/"+id, nil)
	// A permission held through the project of the item covers its issues.
	e.authz.Grant("*", PermRead, onProject("p1"))
	e.expect(http.StatusOK, http.MethodGet, base+"/"+id, nil)
}
