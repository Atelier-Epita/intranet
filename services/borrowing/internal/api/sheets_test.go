package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

type sheetPage struct {
	Items      []sheet.View `json:"items"`
	NextCursor string       `json:"next_cursor"`
}

func (x *testAPI) createSheet(user string, in sheet.Input) sheet.View {
	x.t.Helper()
	var v sheet.View
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/sheets", user, in), http.StatusCreated, &v)
	return v
}

func (x *testAPI) list(user, query string) sheetPage {
	x.t.Helper()
	var p sheetPage
	x.Expect(x.Call(http.MethodGet, "/v1/borrowing/sheets"+query, user, nil), http.StatusOK, &p)
	return p
}

// TestSelfService lets a member borrow, approve and return their own sheet without grants.
func TestSelfService(t *testing.T) {
	x := newAPI(t)
	x.authz.Grant(testenv.Member, PermCreate, authzclient.Scope{Sites: []string{testenv.Site}})
	items := x.env.Items(2)
	v := x.createSheet(testenv.Member, x.env.MemberInput(items...))
	path := "/v1/borrowing/sheets/" + v.ID
	x.Expect(x.Call(http.MethodGet, path, testenv.Member, nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodGet, path, testenv.Other, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPatch, path, testenv.Member, map[string]string{"purpose": "expo"}), http.StatusOK, nil)
	x.submitSigned(testenv.Member, v.ID)
	x.Expect(x.Call(http.MethodPost, path+"/approve", testenv.Other, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, path+"/approve", "key:k1", nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, path+"/approve", testenv.Member, nil), http.StatusOK, &v)
	if v.Status != sheet.StatusOngoing || v.ApprovedBy != testenv.Member {
		t.Fatalf("approved %+v", v)
	}
	x.Expect(x.Call(http.MethodPost, path+"/returns", testenv.Member, sheet.ReturnInput{ItemIDs: items[:1]}), http.StatusOK, &v)
	if v.Status != sheet.StatusPartial {
		t.Fatalf("partial %s", v.Status)
	}
	x.Expect(x.Call(http.MethodPost, path+"/returns", testenv.Member, sheet.ReturnInput{ItemIDs: items[:1]}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, path+"/cancel", testenv.Member, nil), http.StatusConflict, nil)
	if p := x.list(testenv.Member, "?mine=true"); len(p.Items) != 1 {
		t.Fatalf("mine %d", len(p.Items))
	}
	if p := x.list(testenv.Member, ""); len(p.Items) != 1 {
		t.Fatalf("own sheets not listed: %d", len(p.Items))
	}
	if p := x.list(testenv.Other, ""); len(p.Items) != 0 {
		t.Fatal("foreign sheets listed")
	}
}

// TestStaffFlow covers an external borrower handled by staff with grants.
func TestStaffFlow(t *testing.T) {
	x := newAPI(t)
	p := x.createPerson()
	items := x.env.Items(1)
	in := x.env.ExternalInput(p.ID, items...)
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/sheets", testenv.Other, in), http.StatusForbidden, nil)
	x.authz.Grant(testenv.Other, PermCreate, authzclient.Scope{All: true})
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/sheets", testenv.Other, in), http.StatusForbidden, nil)
	bad := in
	bad.Borrower.PersonID = "01JZZZZZZZZZZZZZZZZZZZZZZZ"
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/sheets", admin, bad), http.StatusUnprocessableEntity, nil)
	bad.SiteID = "Bad"
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/sheets", admin, bad), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/sheets", admin, sheet.Input{SiteID: testenv.Site}), http.StatusUnprocessableEntity, nil)
	v := x.createSheet(admin, in)
	if v.Borrower.DisplayName != "Élodie Martin" {
		t.Fatalf("borrower %+v", v.Borrower)
	}
	path := "/v1/borrowing/sheets/" + v.ID
	sh, _ := x.env.Sheets.Load(testkit.As(admin), v.ID)
	photo := x.env.Photo(sh)
	x.env.Upstream.Codes = []clients.Code{{Text: "https://atelier.test/q/" + x.env.Upstream.Items[items[0]].ShortCode}}
	var d sheet.Detection
	x.Expect(x.Call(http.MethodPost, path+"/detect-items", admin, map[string]any{"file_ids": []string{photo}}), http.StatusOK, &d)
	if len(d.Suggestions) != 1 || !d.Suggestions[0].OnSheet {
		t.Fatalf("detect %+v", d)
	}
	x.Expect(x.Call(http.MethodPost, path+"/detect-items", admin, map[string]any{"file_ids": []string{}}), http.StatusUnprocessableEntity, nil)
	x.submitSigned(admin, v.ID)
	x.Expect(x.Call(http.MethodPost, path+"/detect-items", admin, map[string]any{"file_ids": []string{photo}}), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodPost, path+"/approve", admin, nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodPost, path+"/approve", admin, nil), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodPost, path+"/returns", admin, sheet.ReturnInput{ItemIDs: items}), http.StatusOK, &v)
	if v.Status != sheet.StatusReturned {
		t.Fatalf("returned %s", v.Status)
	}
	x.env.Upstream.Force("/v1/detect", http.StatusInternalServerError)
	x.Expect(x.Call(http.MethodPost, path+"/detect-items", admin, map[string]any{"file_ids": []string{photo}}), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/sheets/nope/approve", admin, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/borrowing/sheets/nope", admin, nil), http.StatusNotFound, nil)
}

func TestSheetCommands(t *testing.T) {
	x := newAPI(t)
	v := x.createSheet(admin, x.env.MemberInput(x.env.Items(1)...))
	path := "/v1/borrowing/sheets/" + v.ID
	x.Expect(x.Call(http.MethodPatch, path, testenv.Other, map[string]string{}), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPatch, path, admin, map[string]string{"due_at": "x"}), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodPost, path+"/returns", admin, "x"), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodPost, path+"/detect-items", admin, "x"), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodPost, path+"/returns", admin, sheet.ReturnInput{}), http.StatusConflict, nil)
	x.Expect(x.Call(http.MethodPost, path+"/cancel", testenv.Other, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, path+"/cancel", admin, nil), http.StatusOK, &v)
	if v.Status != sheet.StatusCancelled {
		t.Fatalf("cancel %s", v.Status)
	}
	x.authz.Grant(testenv.Other, PermReadAll, authzclient.Scope{All: true})
	x.Expect(x.Call(http.MethodGet, path, testenv.Other, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodGet, path, testenv.Other+"!", nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/borrowing/sheets", admin, "x"), http.StatusBadRequest, nil)
}

func TestListAndExport(t *testing.T) {
	x := newAPI(t)
	for range 3 {
		x.createSheet(admin, x.env.MemberInput(x.env.Items(1)...))
	}
	p := x.list(admin, "?limit=2")
	if len(p.Items) != 2 || p.NextCursor == "" {
		t.Fatalf("page %+v", p)
	}
	if next := x.list(admin, "?limit=2&cursor="+p.NextCursor); len(next.Items) != 1 {
		t.Fatal("next page")
	}
	if got := x.list(admin, "?status=draft&site=paris&borrower_kind=member&q=ada&overdue=false"); len(got.Items) != 3 {
		t.Fatalf("filters %d", len(got.Items))
	}
	x.authz.Grant(testenv.Other, PermReadAll, authzclient.Scope{All: true})
	if got := x.list(testenv.Other+"!", ""); len(got.Items) != 3 {
		t.Fatal("read_all scope in admin mode")
	}
	w := x.Call(http.MethodGet, "/v1/borrowing/sheets?status=x&site=X&borrower_kind=x&project_id=x", admin, nil)
	x.Expect(w, http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/borrowing/sheets?limit=x", admin, nil), http.StatusBadRequest, nil)

	x.Expect(x.Call(http.MethodGet, "/v1/borrowing/sheets/export.csv", admin, nil), http.StatusForbidden, nil)
	w = x.Call(http.MethodGet, "/v1/borrowing/sheets/export.csv?status=draft", admin+"!", nil)
	x.Expect(w, http.StatusOK, nil)
	lines := strings.Split(strings.TrimSpace(w.Body.String()), "\n")
	if len(lines) != 4 || !strings.Contains(lines[0], "borrower_name") || !strings.Contains(lines[1], "Ada Lovelace") {
		t.Fatalf("csv %q", w.Body.String())
	}
	if len(x.env.Audits(t, "borrowing.sheet.export")) != 1 {
		t.Fatal("export not audited")
	}
	x.Expect(x.Call(http.MethodGet, "/v1/borrowing/sheets/export.csv?status=x", admin+"!", nil), http.StatusUnprocessableEntity, nil)
	x.authz.Fail = true
	x.Expect(x.Call(http.MethodGet, "/v1/borrowing/sheets", admin, nil), http.StatusServiceUnavailable, nil)
}
