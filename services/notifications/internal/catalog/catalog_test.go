package catalog

import (
	"strings"
	"testing"
)

func TestCatalogue(t *testing.T) {
	all := All()
	if len(all) < 18 || all[0].ID > all[1].ID {
		t.Fatalf("catalogue: %d types", len(all))
	}
	for _, typ := range all {
		if typ.Category == "" || typ.Recipients == "" || (len(typ.Defaults) == 0) != typ.OptIn {
			t.Errorf("%s: incomplete type %+v", typ.ID, typ)
		}
		for _, l := range Locales {
			title, body := Render(typ.ID, l, map[string]string{
				"items": "2", "due_at": "2026-10-09T08:00:00Z", "amount_cents": "1234", "decision": "approved",
				"title": "T", "body": "B", "alertname": "Down", "status": "resolved", "summary": "S", "instance": "i",
				"expires_at": "2026-10-09T08:00:00Z", "starts_at": "2026-10-09T08:00:00Z", "training": "Laser", "number": "F-1",
				"provider": "wise", "quantity": "1", "threshold": "2", "unit": "kg", "name": "P", "count": "1",
			})
			if title == typ.ID || title == "" || strings.Contains(title+body, "<no value>") {
				t.Errorf("%s/%s: %q %q", typ.ID, l, title, body)
			}
		}
	}
	if _, ok := Get("nope"); ok {
		t.Fatal("unknown type found")
	}
	if !ValidChannels([]Channel{InApp, Email}) || ValidChannels([]Channel{"sms"}) {
		t.Fatal("channel validation")
	}
	if Locale("de") != "fr" || Locale("en") != "en" {
		t.Fatal("locale fallback")
	}
}

func TestRender(t *testing.T) {
	if title, body := Render("nope", "fr", nil); title != "nope" || body != "" {
		t.Fatalf("unknown: %q %q", title, body)
	}
	if title, _ := Render(WebhookTest, "en", nil); title != "Webhook test" {
		t.Fatalf("test type: %q", title)
	}
	_, body := Render(FinancePurchaseDone, "fr", map[string]string{"decision": "rejected", "amount_cents": "-1050"})
	if !strings.Contains(body, "refusée") || !strings.Contains(body, "-10,50 €") {
		t.Fatalf("fr body: %q", body)
	}
	_, body = Render(BorrowingDueSoon, "en", map[string]string{"items": "1", "due_at": "2026-10-09T23:30:00Z"})
	if !strings.Contains(body, "October 10, 2026") {
		t.Fatalf("en date in Paris: %q", body)
	}
	if FormatDate("fr", "2026-10-09T08:00:00Z") != "09/10/2026" || FormatDate("fr", "x") != "x" {
		t.Fatal("dates")
	}
	if FormatMoney("en", "123456") != "€1234.56" || FormatMoney("fr", "x") != "x" {
		t.Fatal("money")
	}
	if title, _ := Render(ProjectsMemberAdded, "fr", nil); title != "Ajout à un projet" {
		t.Fatalf("nil params: %q", title)
	}
	if _, err := execute("fr", "{{", nil); err == nil {
		t.Fatal("parse error expected")
	}
	if _, err := execute("fr", "{{.a.b}}", map[string]string{"a": "x"}); err == nil {
		t.Fatal("exec error expected")
	}
}
