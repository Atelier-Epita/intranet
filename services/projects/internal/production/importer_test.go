package production_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

type doc = map[string]any

// legacy fills sales with the production it used to own: three shirts, the second one replaced.
func (s *sale) legacy() (items []string, codes []string) {
	at := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	item := func(kind, status string, index int, more doc) string {
		id, code := ids.New(), production.NewCode()
		d := doc{"_id": id, "id": id, "version": 3, "order_id": s.order, "site_id": "paris", "project_id": s.p.ID, "line_id": s.shirt, "kind": kind,
			"name": "T-shirt", "code": code, "index": index, "count": 2, "status": status, "created_by": worker, "created_at": at, "updated_at": at}
		for k, v := range more {
			d[k] = v
		}
		s.Sales.Collections["items"] = append(s.Sales.Collections["items"], d)
		items, codes = append(items, id), append(codes, code)
		return id
	}
	group := item("group", "in_progress", 0, nil)
	first := item("unit", "done", 1, doc{"parent_id": group, "attributes": doc{"size": "M"}})
	failed := item("unit", "failed", 2, doc{"failure_reason": "Tache"})
	item("unit", "todo", 2, doc{"replaces_id": failed})
	item("unit", "todo", 2, nil) // same rank twice
	item("unit", "cancelled", 4, nil)
	for id, status := range map[string]string{first: "done", failed: "failed", "": "todo"} {
		s.Sales.Collections["tasks"] = append(s.Sales.Collections["tasks"], doc{"_id": ids.New(), "version": 1, "order_id": s.order, "site_id": "paris",
			"project_id": s.p.ID, "item_id": id, "name": "Presser", "mode": "per_unit", "status": status, "created_at": doc{"$date": at}, "updated_at": at})
	}
	s.Sales.Collections["events"] = []any{doc{"_id": ids.New(), "order_id": s.order, "item_id": first, "actor": worker, "action": "created", "at": at}}
	s.Sales.Collections["designs"] = []any{doc{"_id": ids.New(), "version": 1, "order_id": s.order, "site_id": "paris", "project_id": s.p.ID,
		"asset_id": ids.New(), "scope": "order", "created_by": worker, "created_at": at, "updated_at": at}}
	return items, codes
}

func (s *sale) runImport() int {
	s.Helper()
	n, err := s.Importer.Run(testenv.Service())
	s.must(err)
	return n
}

func TestImport(t *testing.T) {
	s := newSale(t, 3)
	list, codes := s.legacy()
	modules := []string{"needs"}
	p, err := s.Projects.Update(s.ctx, s.p, project.Patch{Modules: &modules})
	s.must(err)
	s.p = p
	s.must(s.Importer.Prepare(s.ctx))
	s.must(s.Importer.Prepare(s.ctx))
	_, err = s.Production.Sync(s.ctx, s.p)
	s.refused(err, "production_importing")

	// Sales stops answering in the middle, then the service restarts.
	s.Sales.LegacyErr = errors.New("down")
	if _, err := s.Importer.Run(testenv.Service()); err == nil {
		t.Fatal("import without sales")
	}
	s.Sales.LegacyErr, s.Sales.Err = nil, errors.New("down")
	if _, err := s.Importer.Run(testenv.Service()); err == nil {
		t.Fatal("import without plans")
	}
	s.Sales.Err = nil
	read := s.Sales.Pages
	s.runImport()
	if s.Sales.Pages != read {
		t.Fatal("pages read again")
	}
	if n := s.runImport(); n != 0 || s.Sales.Pages != read {
		t.Fatal("import run again")
	}

	units := s.units()
	if len(units) != 3 || units[0].ID != list[1] || units[0].Code != codes[1] || units[0].Overall != "done" || units[0].Sourcing != "purchased" {
		t.Fatalf("units %+v", units)
	}
	indexes := []int{units[0].Index, units[1].Index, units[2].Index}
	slices.Sort(indexes)
	if !slices.Equal(indexes, []int{1, 2, 3}) {
		t.Fatalf("indexes %v", indexes)
	}
	if units[0].UpdatedAt.Year() != 2026 || units[0].UpdatedAt.Month() != time.May {
		t.Fatalf("updated %v", units[0].UpdatedAt)
	}
	o := s.overview()
	if o.Progress.Items != 3 || o.Progress.TasksTotal != 2 || !o.Outdated || o.Blocked != 0 || len(o.Activity) != 1 || s.summary().Items != 3 {
		t.Fatalf("overview %+v", o)
	}
	if ds, err := s.Production.Designs(s.ctx, s.p.ID); err != nil || len(ds) != 1 {
		t.Fatalf("designs %+v %v", ds, err)
	}
	if got := s.Reload(t, s.p.ID); !slices.Equal(got.Modules, []string{"needs", "production"}) {
		t.Fatalf("modules %v", got.Modules)
	}
	// The options are the only thing missing.
	if res := s.sync(); res.Created != 9 || res.Cancelled != 0 || s.overview().Outdated {
		t.Fatalf("sync %+v", res)
	}
}

// TestImportOfAmendedOrder: sales let an order be amended without aligning its items.
func TestImportOfAmendedOrder(t *testing.T) {
	for name, tc := range map[string]struct {
		units    int64
		size     string
		status   string
		outdated bool
	}{
		"aligned":          {units: 3, size: "M", status: "in_production"},
		"unit added":       {units: 4, size: "M", status: "in_production", outdated: true},
		"unit removed":     {units: 2, size: "M", status: "in_production", outdated: true},
		"attribute edited": {units: 3, size: "L", status: "in_production", outdated: true},
		"closed":           {units: 4, size: "M", status: "closed"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newSale(t, tc.units)
			s.legacy()
			for _, it := range s.Sales.Collections["items"] {
				it.(doc)["attributes"] = doc{"size": "M"}
			}
			pl := s.plan(1, tc.units)
			pl.Status, pl.Lines = tc.status, pl.Lines[:1]
			pl.Lines[0].Attributes = map[string]string{"size": tc.size}
			s.set(pl)
			s.must(s.Importer.Prepare(s.ctx))
			s.runImport()
			if o := s.overview(); o.Outdated != tc.outdated || o.Order.Revision != 1 {
				t.Fatalf("outdated %v, order %+v", o.Outdated, o.Order)
			}
			if tc.status == "closed" {
				return
			}
			s.sync()
			if s.overview().Outdated {
				t.Fatal("still outdated after a sync")
			}
		})
	}
}

func TestImportOfMissingOrderAndProject(t *testing.T) {
	s := newSale(t, 2)
	s.legacy()
	gone := doc{}
	for k, v := range s.Sales.Collections["items"][1].(doc) {
		gone[k] = v
	}
	gone["_id"], gone["project_id"], gone["code"] = ids.New(), ids.New(), production.NewCode()
	s.Sales.Collections["items"] = append(s.Sales.Collections["items"], gone)
	delete(s.Sales.Plans, s.order)
	s.must(s.Importer.Prepare(s.ctx))
	s.runImport()
	if o := s.overview(); len(o.Lines) != 1 || o.Lines[0].Quantity != 3 || o.Lines[0].Counts.Done != 1 {
		t.Fatalf("lines %+v", o.Lines)
	}
}

func TestImportRejectsBadDocuments(t *testing.T) {
	s := newSale(t, 1)
	s.must(s.Importer.Prepare(s.ctx))
	for _, bad := range []any{"text", doc{"_id": "x"}, doc{"_id": 4}} {
		s.Sales.Collections["items"] = []any{bad}
		_, err := s.Importer.Run(testenv.Service())
		s.refused(err, "bad_gateway")
	}
}

func TestPurgeRemovesProduction(t *testing.T) {
	s := newSale(t, 1)
	s.sync()
	s.must(s.Projects.Delete(s.ctx, s.p))
	s.Clock.Advance(testenv.PurgeDelay)
	if n, err := s.Projects.PurgeDue(testenv.Service()); err != nil || n != 1 {
		t.Fatalf("purged %d %v", n, err)
	}
	if o := s.overview(); o.Progress.Items != 0 || o.Progress.TasksTotal != 0 || len(o.Lines) != 0 || len(o.Activity) != 0 {
		t.Fatalf("left %+v", o)
	}
}
