package production_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

func tasks(statuses ...string) []production.Task {
	out := make([]production.Task, len(statuses))
	for i, s := range statuses {
		out[i] = production.Task{Status: s}
	}
	return out
}

func TestDerive(t *testing.T) {
	for _, c := range []struct {
		name, current string
		tasks         []production.Task
		want          string
	}{
		{"no tasks keeps the status", production.ItemDone, nil, production.ItemDone},
		{"all todo", production.ItemTodo, tasks("todo", "todo"), production.ItemTodo},
		{"one started", production.ItemTodo, tasks("todo", "in_progress"), production.ItemInProgress},
		{"one done among todo", production.ItemTodo, tasks("done", "todo"), production.ItemInProgress},
		{"all done", production.ItemInProgress, tasks("done", "done"), production.ItemDone},
		{"done and skipped", production.ItemTodo, tasks("done", "skipped"), production.ItemDone},
		{"reopened", production.ItemDone, tasks("done", "todo"), production.ItemInProgress},
		{"failed stays failed", production.ItemFailed, tasks("done"), production.ItemFailed},
		{"cancelled stays cancelled", production.ItemCancelled, tasks("todo"), production.ItemCancelled},
	} {
		if got := production.Derive(c.current, c.tasks); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestSummarize(t *testing.T) {
	items := []production.Item{
		{Kind: production.KindUnit, Status: production.ItemDone},
		{Kind: production.KindUnit, Status: production.ItemInProgress},
		{Kind: production.KindUnit, Status: production.ItemDone},
		{Kind: production.KindGroup, Status: production.ItemDone},
		{Kind: production.KindUnit, Status: production.ItemCancelled},
		{Kind: production.KindUnit, Status: production.ItemFailed},
	}
	p := production.Summarize(items, tasks("done", "todo", "todo", "failed"))
	if p.Items != 3 || p.Done != 2 || p.Percent != 66 || p.TasksTotal != 4 || p.Tasks["todo"] != 2 || p.Tasks["done"] != 1 ||
		p.Tasks["failed"] != 1 || p.Tasks["in_progress"] != 0 || p.Tasks["skipped"] != 0 {
		t.Fatalf("progress %+v", p)
	}
	if e := production.Summarize(nil, nil); e.Items != 0 || e.Percent != 0 || len(e.Tasks) != 5 {
		t.Fatalf("empty progress %+v", e)
	}
}

func TestResources(t *testing.T) {
	it := production.Item{ID: "01JCQSTM0R0000000000000001", SiteID: "paris", ProjectID: "01JCQSTM0R0000000000000002"}
	if got := it.ARN().String(); got != "atl:sales:paris:item/01JCQSTM0R0000000000000001" {
		t.Fatalf("item ARN %s", got)
	}
	parents := it.Parents()
	if len(parents) != 2 || parents[0].String() != "atl:settings:paris:site/paris" || parents[1].String() != "atl:projects:paris:project/01JCQSTM0R0000000000000002" {
		t.Fatalf("parents %v", parents)
	}
	if got := production.Parents("lyon", ""); len(got) != 1 {
		t.Fatalf("parents without project %v", got)
	}
	task := production.Task{ID: "01JCQSTM0R0000000000000003", SiteID: "paris", ProjectID: it.ProjectID}
	if task.ARN().String() != "atl:sales:paris:item/01JCQSTM0R0000000000000003" || len(task.Parents()) != 2 {
		t.Fatalf("task resource %s %v", task.ARN(), task.Parents())
	}
	if production.Collection("*").String() != "atl:sales:*:item/*" {
		t.Fatalf("collection %s", production.Collection("*"))
	}
	if !it.Live() || (production.Item{Status: production.ItemFailed}).Live() || (production.Item{Status: production.ItemCancelled}).Live() {
		t.Fatal("liveness")
	}
	if !production.Terminal("done") || !production.Terminal("skipped") || production.Terminal("todo") || production.Terminal("failed") {
		t.Fatal("terminal statuses")
	}
}
