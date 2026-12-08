package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/projects/internal/order"
)

func TestOrderTaskFile(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant("lead", PermCreate, authzclient.Scope{All: true})
	// What the "Membre" role holds.
	x.authz.Grant("maker", PermRead, authzclient.Scope{All: true})
	x.authz.Grant("maker", PermOrderProduce, authzclient.Scope{All: true})
	p := x.create("lead", "Pulls")
	base := "/v1/projects/" + p.ID + "/order"
	var a order.Article
	x.expect(x.call(http.MethodPost, base+"/articles", "lead", hoodie()), http.StatusCreated, &a)
	quote := a.Operations[1].ID

	var link linkState
	x.expect(x.call(http.MethodPost, base+"/link", "lead", map[string]any{}), http.StatusCreated, &link)
	submit := func(text string) {
		t.Helper()
		body := map[string]any{"token": link.Token, "items": []map[string]any{
			{"article_id": a.ID, "recipient": "Ada", "size": "L", "texts": map[string]string{quote: text}},
		}}
		x.expect(x.call(http.MethodPost, "/v1/public/orders/submit", "", body), http.StatusOK, nil)
	}
	tasks := func() (plain, personal order.Task) {
		t.Helper()
		var got listPage[order.Task]
		x.expect(x.call(http.MethodGet, base+"/tasks", "lead", nil), http.StatusOK, &got)
		for _, v := range got.Items {
			if v.OperationID == quote {
				personal = v
			} else {
				plain = v
			}
		}
		return plain, personal
	}
	unprepared := func(want int) {
		t.Helper()
		var sum order.Summary
		x.expect(x.call(http.MethodGet, base, "lead", nil), http.StatusOK, &sum)
		if sum.Total.Unprepared != want {
			t.Fatalf("unprepared: %d, want %d", sum.Total.Unprepared, want)
		}
	}
	attach := func(user, taskID, fileID string, status int) {
		t.Helper()
		body := map[string]any{"file_id": fileID}
		x.expect(x.call(http.MethodPut, base+"/tasks/"+taskID+"/file", user, body), status, nil)
	}

	submit("Hello")
	plain, personal := tasks()
	unprepared(1)
	file := ids.New()
	attach("maker", plain.ID, file, http.StatusConflict)
	attach("maker", personal.ID, "nope", http.StatusUnprocessableEntity)
	attach("stranger", personal.ID, file, http.StatusNotFound)
	attach("maker", personal.ID, file, http.StatusOK)
	unprepared(0)

	// Sending the same text again keeps the prepared file; another text drops it.
	submit("Hello")
	if _, got := tasks(); got.FileID != file {
		t.Fatalf("file after resubmission: %q", got.FileID)
	}
	submit("Bye")
	if _, got := tasks(); got.FileID != "" {
		t.Fatalf("file of another text: %q", got.FileID)
	}

	// Whoever produces an order adds files to it, but may not change the others.
	owner := "atl:projects:" + p.SiteID + ":project/" + p.ID
	for action, want := range map[string]int{
		"read": http.StatusNoContent, "create": http.StatusNoContent, "write": http.StatusForbidden,
	} {
		body := map[string]any{"owner": owner, "action": action}
		x.expect(x.call(http.MethodPost, "/internal/v1/attachments/authorize", "maker", body), want, nil)
	}
}
