package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/projects/internal/order"
)

func hoodie() map[string]any {
	return map[string]any{"label": "Pull", "color": "Noir", "sizes": []string{"m", "L"}, "operations": []map[string]any{
		{"label": "Logo dos", "zone": "back", "technique": "embroidery", "minutes": 20},
		{"label": "Quote coeur", "zone": "heart", "technique": "embroidery", "minutes": 10, "personalised": true},
	}}
}

func TestOrderProduction(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant("lead", PermCreate, authzclient.Scope{All: true})
	p := x.create("lead", "Pulls")
	base := "/v1/projects/" + p.ID + "/order"

	var a order.Article
	x.expect(x.call(http.MethodPost, base+"/articles", "lead", hoodie()), http.StatusCreated, &a)
	quote := a.Operations[1].ID

	bad := map[string]any{"items": []map[string]any{{"article_id": a.ID, "recipient": "", "size": "XXS"}}}
	x.expect(x.call(http.MethodPost, base+"/items", "lead", bad), http.StatusUnprocessableEntity, nil)

	var items listPage[order.Item]
	x.expect(x.call(http.MethodPost, base+"/items", "lead", map[string]any{"items": []map[string]any{
		{"article_id": a.ID, "recipient": "Ada", "size": "m", "texts": map[string]string{quote: "Hello"}},
		{"article_id": a.ID, "recipient": "Linus", "size": "L"},
	}}), http.StatusCreated, &items)

	// The personalised operation is skipped without a text.
	var tasks listPage[order.Task]
	x.expect(x.call(http.MethodGet, base+"/tasks", "lead", nil), http.StatusOK, &tasks)
	if len(tasks.Items) != 3 {
		t.Fatalf("tasks: %d, want 3", len(tasks.Items))
	}

	act := func(user, action string, status int, id string) {
		t.Helper()
		body := map[string]any{"action": action, "ids": []string{id}, "reason": "thread broke"}
		x.expect(x.call(http.MethodPost, base+"/tasks/actions", user, body), status, nil)
	}
	first := tasks.Items[0]
	// No production before the order is in progress.
	act("lead", order.ActionClaim, http.StatusConflict, first.ID)
	x.expect(x.call(http.MethodPost, "/v1/projects/"+p.ID+"/status", "lead", map[string]any{"status": "in_progress"}),
		http.StatusOK, nil)
	act("lead", order.ActionClaim, http.StatusOK, first.ID)
	act("lead", order.ActionClaim, http.StatusConflict, first.ID)
	act("lead", order.ActionDone, http.StatusOK, first.ID)

	var sum order.Summary
	x.expect(x.call(http.MethodGet, base, "lead", nil), http.StatusOK, &sum)
	if sum.Total.Done != 1 || sum.Total.Todo != 2 {
		t.Fatalf("totals: %+v", sum.Total)
	}

	var todo listPage[order.TodoGroup]
	x.expect(x.call(http.MethodGet, "/v1/projects/orders/todo", "lead", nil), http.StatusOK, &todo)
	if len(todo.Items) == 0 || todo.Items[0].ProjectName != "Pulls" {
		t.Fatalf("todo: %+v", todo.Items)
	}
	var rows listPage[order.OrderRow]
	x.expect(x.call(http.MethodGet, "/v1/projects/orders", "lead", nil), http.StatusOK, &rows)
	if len(rows.Items) != 1 || rows.Items[0].Done != 1 {
		t.Fatalf("overview: %+v", rows.Items)
	}

	// Started items are frozen, and their operations cannot be removed.
	started := first.ItemID
	x.expect(x.call(http.MethodDelete, base+"/items/"+started, "lead", nil), http.StatusConflict, nil)
	x.expect(x.call(http.MethodDelete, base+"/articles/"+a.ID, "lead", nil), http.StatusConflict, nil)

	var given order.Item
	x.expect(x.call(http.MethodPost, base+"/items/"+started+"/handover", "lead", map[string]any{"given": true}),
		http.StatusOK, &given)
	if given.Status != order.ItemGiven {
		t.Fatalf("status: %s", given.Status)
	}

	// Strangers see nothing.
	x.expect(x.call(http.MethodGet, base, "stranger", nil), http.StatusNotFound, nil)
}
