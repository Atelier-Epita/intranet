package api

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/projects/internal/order"
)

// upload posts data as the multipart field "file".
func (x *harness) upload(path, user string, data []byte) *httptest.ResponseRecorder {
	x.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	f, err := w.CreateFormFile("file", "commande.xlsx")
	if err != nil {
		x.t.Fatal(err)
	}
	_, _ = f.Write(data)
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("X-Test-User", user)
	rec := httptest.NewRecorder()
	x.srv.ServeHTTP(rec, req)
	return rec
}

func TestOrderIntake(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant("lead", PermCreate, authzclient.Scope{All: true})
	p := x.create("lead", "Pulls")
	base := "/v1/projects/" + p.ID + "/order"
	var a order.Article
	x.expect(x.call(http.MethodPost, base+"/articles", "lead", hoodie()), http.StatusCreated, &a)

	// The blank spreadsheet, filled with one good and one bad row.
	w := x.call(http.MethodGet, base+"/template", "lead", nil)
	x.expect(w, http.StatusOK, nil)
	sheet, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	row := func(cell string, values ...any) {
		t.Helper()
		if err := sheet.SetSheetRow("Commande", cell, &values); err != nil {
			t.Fatal(err)
		}
	}
	filled := func() []byte {
		t.Helper()
		var buf bytes.Buffer
		if err := sheet.Write(&buf); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	row("A2", "Ada", "pull", "m", 2, "Hello")
	row("A3", "Linus", "Pull", "XXS")
	var report order.ImportReport
	x.expect(x.upload(base+"/import", "lead", filled()), http.StatusOK, &report)
	if report.Created != 0 || len(report.Errors) != 1 || report.Errors[0].Row != 3 {
		t.Fatalf("report: %+v", report)
	}
	row("C3", "L")
	x.expect(x.upload(base+"/import?dry_run=true", "lead", filled()), http.StatusOK, &report)
	if report.Created != 0 || report.Items != 3 {
		t.Fatalf("dry run: %+v", report)
	}
	x.expect(x.upload(base+"/import", "lead", filled()), http.StatusOK, &report)
	if report.Created != 3 {
		t.Fatalf("import: %+v", report)
	}
	x.expect(x.upload(base+"/import", "lead", []byte("not a spreadsheet")), http.StatusUnprocessableEntity, nil)

	// The client link, without an account.
	var link linkState
	x.expect(x.call(http.MethodPost, base+"/link", "lead", map[string]any{}), http.StatusCreated, &link)
	submit := func(token string, status int, recipients ...string) order.PublicOrder {
		t.Helper()
		items := []map[string]any{}
		for _, r := range recipients {
			items = append(items, map[string]any{"article_id": a.ID, "recipient": r, "size": "L"})
		}
		var out order.PublicOrder
		body := map[string]any{"token": token, "items": items}
		w := x.call(http.MethodPost, "/v1/public/orders/submit", "", body)
		if status != http.StatusOK {
			x.expect(w, status, nil)
			return out
		}
		x.expect(w, status, &out)
		return out
	}
	submit("wrong", http.StatusNotFound, "Grace")
	submit(link.Token, http.StatusOK, "Grace", "Alan")
	// A new submission replaces the previous one, never the imported garments.
	view := submit(link.Token, http.StatusOK, "Grace")
	if len(view.Items) != 1 || view.Items[0].Recipient != "Grace" {
		t.Fatalf("view: %+v", view.Items)
	}
	var all listPage[order.Item]
	x.expect(x.call(http.MethodGet, base+"/items", "lead", nil), http.StatusOK, &all)
	if len(all.Items) != 4 {
		t.Fatalf("items: %d, want 4", len(all.Items))
	}
	x.expect(x.call(http.MethodDelete, base+"/link", "lead", nil), http.StatusNoContent, nil)
	submit(link.Token, http.StatusNotFound, "Grace")
}
