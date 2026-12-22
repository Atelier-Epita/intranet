package mail

import (
	"context"
	"errors"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
)

type fakeTransport struct {
	from string
	to   []string
	msg  string
}

func (f *fakeTransport) Send(_ context.Context, from string, to []string, msg []byte) error {
	f.from, f.to, f.msg = from, to, string(msg)
	return nil
}

type fakeContacts map[string]clients.Contact

func (f fakeContacts) Contact(_ context.Context, id string) (clients.Contact, bool, error) {
	if id == "down" {
		return clients.Contact{}, false, errors.New("down")
	}
	c, ok := f[id]
	return c, ok, nil
}

func TestRenderAndBuild(t *testing.T) {
	text, html, err := Render(Content{Locale: "en", Title: "T <b>", Body: "line1\nline2", Link: "https://x.test/app", Settings: "https://x.test/s"})
	if err != nil || !strings.Contains(text, "Open in the intranet: https://x.test/app") || !strings.Contains(html, "T &lt;b&gt;") {
		t.Fatalf("render: %q %q %v", text, html, err)
	}
	if _, html, _ := Render(Content{Locale: "xx", Link: "javascript:alert(1)"}); strings.Contains(html, "javascript:") ||
		!strings.Contains(html, "Ouvrir") {
		t.Fatalf("unsafe link or locale fallback: %s", html)
	}
	msg := string(Build("Atelier <noreply@atelier.test>", []string{"a@x.test"}, "Évènement\r\nBcc: evil@x", "é", "<p>é</p>", time.Unix(0, 0)))
	if strings.Contains(msg, "\r\nBcc:") || !strings.Contains(msg, "Subject: =?utf-8?q?") || !strings.Contains(msg, "@atelier.test>") ||
		!strings.Contains(msg, "multipart/alternative") {
		t.Fatalf("build: %s", msg)
	}
	if as, err := ParseAddresses("A <a@x.test>, b@x.test"); err != nil || len(as) != 2 || as[0] != "a@x.test" {
		t.Fatalf("addresses: %v %v", as, err)
	}
	if as, err := ParseAddresses(" "); err != nil || as != nil {
		t.Fatal("empty list")
	}
	if _, err := ParseAddresses("nope"); err == nil {
		t.Fatal("invalid list accepted")
	}
}

func TestClassify(t *testing.T) {
	if delivery.Reason(classify(&textproto.Error{Code: 550})) != "smtp_550" {
		t.Fatal("5xx")
	}
	if e, ok := errors.AsType[*delivery.Error](classify(&textproto.Error{Code: 421})); !ok || e.Permanent {
		t.Fatal("4xx must be transient")
	}
	if delivery.Reason(classify(errors.New("x"))) != "smtp_error" {
		t.Fatal("other")
	}
}

func TestSender(t *testing.T) {
	tr := &fakeTransport{}
	s := &Sender{Transport: tr, From: "Atelier <noreply@atelier.test>", AlertList: []string{"ops@atelier.test"}, WebURL: "https://x.test/",
		Contacts: fakeContacts{
			"u1": {Email: "u1@x.test", Locale: "en"}, "gone": {Email: "g@x.test", Erased: true}, "deleted": {Email: "d@x.test", DeletedAt: new(time.Now())}, "noaddr": {},
		}}
	m := model.Message{Type: catalog.InventoryIssue, Params: map[string]string{"title": "Saw"}, Link: "/app/inventory/i1"}
	if err := s.Send(context.Background(), model.Delivery{UserID: "u1", Message: m}); err != nil {
		t.Fatal(err)
	}
	if tr.from != "noreply@atelier.test" || tr.to[0] != "u1@x.test" || !strings.Contains(tr.msg, "https://x.test/app/inventory/i1") ||
		!strings.Contains(tr.msg, "Issue reported") {
		t.Fatalf("member mail: %+v", tr)
	}
	if err := s.Send(context.Background(), model.Delivery{Target: model.TargetAlertList, Message: m}); err != nil || tr.to[0] != "ops@atelier.test" {
		t.Fatalf("alert list: %v %v", tr.to, err)
	}
	for id, reason := range map[string]string{"gone": "member_unreachable", "deleted": "member_unreachable", "missing": "member_unreachable", "noaddr": "no_address", "down": "members_unavailable"} {
		if err := s.Send(context.Background(), model.Delivery{UserID: id, Message: m}); delivery.Reason(err) != reason {
			t.Errorf("%s: %v", id, err)
		}
	}
	s.AlertList = nil
	if err := s.Send(context.Background(), model.Delivery{Target: model.TargetAlertList, Message: m}); delivery.Reason(err) != "no_address" {
		t.Fatalf("empty alert list: %v", err)
	}
}
