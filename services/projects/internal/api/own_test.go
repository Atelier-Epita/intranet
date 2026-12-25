package api

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

// TestMyTasks: users read the tasks assigned to them, even in a project they are not in.
func TestMyTasks(t *testing.T) {
	x := newHarness(t)
	for _, task := range []production.Task{
		{Name: "Presser", AssigneeID: testenv.Member, Text: "SECRET", OrderID: "ORDER", AssetIDs: []string{"DESIGN"}},
		{Name: "Broder", AssigneeID: testenv.Member},
		{Name: "Importée", AssigneeID: testenv.Member, Importing: true},
		{Name: "Couper", AssigneeID: testenv.Owner},
		{Name: "Libre"},
	} {
		task.ID, task.ProjectID, task.SiteID, task.Status = ids.New(), "p1", "paris", production.TaskTodo
		if _, err := x.env.Store.Tasks.InsertOne(t.Context(), task); err != nil {
			t.Fatal(err)
		}
	}
	got := x.Own("/v1/projects/me/tasks", testenv.Member)
	if len(got) != 2 || !strings.Contains(string(got[0]), "Presser") || !strings.Contains(string(got[1]), "Broder") {
		t.Fatalf("tasks %s", got)
	}
	for _, v := range got {
		for _, hidden := range []string{"SECRET", "ORDER", "DESIGN", "assignee"} {
			if strings.Contains(string(v), hidden) {
				t.Errorf("%s in %s", hidden, v)
			}
		}
	}
	if got := x.Own("/v1/projects/me/tasks", testenv.Stranger); len(got) != 0 {
		t.Errorf("a stranger reads %s", got)
	}
}
