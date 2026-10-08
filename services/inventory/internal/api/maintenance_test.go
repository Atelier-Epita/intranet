package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/maintenance"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestMaintenancePlans(t *testing.T) {
	e := newAPI(t)
	it := e.id("/v1/inventory/items", map[string]any{"kind": "machine", "name": "Laser", "site_id": "paris"})
	const base = "/v1/inventory/maintenance"
	pl := e.id(base+"/plans", map[string]any{"item_id": it, "title": "Nettoyer", "every_days": 7, "assignee_id": "u2"})
	if last := e.authz.Last(); last.Perm != PermMaintenance || last.Target != "atl:inventory:paris:maintenance/*" {
		t.Fatalf("create check %+v", last)
	}
	e.expect(http.StatusNotFound, http.MethodPost, base+"/plans", map[string]any{"item_id": "missing", "title": "x", "every_days": 1})
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, base+"/plans", map[string]any{"item_id": it, "title": "x"})
	e.expect(http.StatusBadRequest, http.MethodPost, base+"/plans", "{")

	got := e.expect(http.StatusOK, http.MethodGet, base+"/plans/"+pl, nil).m()
	if got["title"] != "Nettoyer" || e.authz.Last().Perm != PermRead {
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

	e.Clock.Add(8 * 24 * time.Hour)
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
	done := e.expect(http.StatusOK, http.MethodPost, base+"/tasks/"+task+"/complete", map[string]any{"notes": "ok"}).m()
	if done["open_task"] != nil || done["last_done_at"] == nil {
		t.Fatalf("complete %v", done)
	}

	e.authz.Set(PermRead)
	e.expect(http.StatusForbidden, http.MethodPatch, base+"/plans/"+pl, map[string]any{"title": "x"})
	e.expect(http.StatusForbidden, http.MethodDelete, base+"/plans/"+pl, nil)
	e.expect(http.StatusForbidden, http.MethodPost, base+"/plans", map[string]any{"item_id": it, "title": "x", "every_days": 1})
	e.authz.Scopes[PermRead] = authzclient.Scope{Sites: []string{"strasbourg"}}
	e.expect(http.StatusOK, http.MethodGet, base+"/plans", nil).json(&plans)
	if len(plans.Items) != 0 {
		t.Fatal("scope ignored")
	}
	e.authz.Set(PermMaintenance)
	e.authz.Scopes = map[string]authzclient.Scope{}
	e.expect(http.StatusForbidden, http.MethodGet, base+"/tasks", nil)
	e.expect(http.StatusNoContent, http.MethodDelete, base+"/plans/"+pl, nil)
	e.expect(http.StatusNotFound, http.MethodDelete, base+"/plans/"+pl, nil)
}

func TestIssues(t *testing.T) {
	e := newAPI(t)
	it := e.id("/v1/inventory/items", map[string]any{"kind": "tool", "name": "Scie", "site_id": "paris", "project_id": "p1"})
	const base = "/v1/inventory/issues"
	id := e.id(base, map[string]any{"item_id": it, "title": "Lame cassée", "description": "dents"})
	if last := e.authz.Last(); last.Perm != PermIssueReport || len(last.Parents) != 2 {
		t.Fatalf("report check %+v", last)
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
	e.authz.Set(PermRead, PermIssueReport)
	e.expect(http.StatusOK, http.MethodPatch, base+"/"+id, map[string]any{"description": "trois dents"})
	e.expect(http.StatusForbidden, http.MethodPatch, base+"/"+id, map[string]any{"assignee_id": "u3"})
	e.expect(http.StatusForbidden, http.MethodPut, base+"/"+id+"/status", map[string]any{"status": "in_progress"})
	e.user.ID = "00000000-0000-4000-8000-000000000009"
	e.expect(http.StatusForbidden, http.MethodPatch, base+"/"+id, map[string]any{"description": "x"})

	e.authz.Set(allPerms...)
	e.expect(http.StatusOK, http.MethodPatch, base+"/"+id, map[string]any{"assignee_id": "u3"})
	e.expect(http.StatusBadRequest, http.MethodPatch, base+"/"+id, "[")
	e.expect(http.StatusNotFound, http.MethodPatch, base+"/missing", map[string]any{"title": "x"})
	st := e.expect(http.StatusOK, http.MethodPut, base+"/"+id+"/status", map[string]any{"status": "resolved", "resolution": "lame changée"}).m()
	if st["status"] != "resolved" || st["resolution"] != "lame changée" {
		t.Fatal(st)
	}
	e.expect(http.StatusUnprocessableEntity, http.MethodPut, base+"/"+id+"/status", map[string]any{"status": "x"})
	e.expect(http.StatusNotFound, http.MethodPut, base+"/missing/status", map[string]any{"status": "resolved"})

	e.authz.Set()
	e.expect(http.StatusForbidden, http.MethodGet, base, nil)
	e.expect(http.StatusForbidden, http.MethodPost, base, map[string]any{"item_id": it, "title": "x"})
	e.expect(http.StatusForbidden, http.MethodGet, base+"/"+id, nil)
}
