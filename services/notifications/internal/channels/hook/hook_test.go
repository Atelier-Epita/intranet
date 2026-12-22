package hook_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/channels/hook"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

func TestForbidden(t *testing.T) {
	for _, a := range []string{"127.0.0.1", "10.1.2.3", "192.168.1.1", "169.254.1.1", "::1", "0.0.0.0", "100.64.0.1", "::ffff:10.0.0.1",
		"0.1.2.3", "255.255.255.255", "fe80::1%eth0", "64:ff9b::a00:1", "64:ff9b::7f00:1", "64:ff9b:1::1", "2002:a00:1::", "2002:c0a8:101::1"} {
		if !hook.Forbidden(netip.MustParseAddr(a)) {
			t.Errorf("%s must be forbidden", a)
		}
	}
	for _, a := range []string{"1.1.1.1", "2606:4700::1111", "64:ff9b::101:101"} {
		if hook.Forbidden(netip.MustParseAddr(a)) {
			t.Errorf("public address %s forbidden", a)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer srv.Close()
	res, err := hook.NewHTTPClient(time.Second, false).Post(srv.URL, "text/plain", nil)
	if err == nil {
		_ = res.Body.Close()
		t.Fatal("loopback destination allowed")
	}
}

type receiver struct {
	mu     sync.Mutex
	status int
	bodies [][]byte
	sigs   []string
}

func (r *receiver) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	b, _ := io.ReadAll(req.Body)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bodies = append(r.bodies, b)
	r.sigs = append(r.sigs, req.Header.Get(hook.SignatureHeader))
	w.WriteHeader(r.status)
}

type contacts map[string]clients.Contact

func (cs contacts) Contact(_ context.Context, id string) (clients.Contact, bool, error) {
	if cs == nil {
		return clients.Contact{}, false, errors.New("members service down")
	}
	c, ok := cs[id]
	return c, ok, nil
}

// TestDeletedOwner: nothing leaves through the webhooks of a deleted member until they are restored.
func TestDeletedOwner(t *testing.T) {
	e := testenv.New(t)
	rcv := &receiver{status: http.StatusNoContent}
	srv := httptest.NewServer(rcv)
	defer srv.Close()
	s := &hook.Sender{Webhooks: e.Webhooks, HTTP: hook.NewHTTPClient(2*time.Second, true)}
	ctx := testkit.As(testenv.Alice)
	send := func(scope, owner string) string {
		t.Helper()
		v, err := e.Webhooks.Create(ctx, webhooks.Input{Scope: scope, Kind: model.KindWebhook, Name: "W", URL: srv.URL}, owner)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Send(ctx, model.Delivery{ID: "d", WebhookID: v.ID, Message: model.Message{Type: catalog.InventoryIssue}}); err != nil {
			return delivery.Reason(err)
		}
		return "sent"
	}
	for _, tc := range []struct {
		name     string
		contacts contacts
		want     string
	}{
		{"deleted", contacts{testenv.Alice: {DeletedAt: new(e.Clock.Now())}}, "member_unreachable"},
		{"erased", contacts{testenv.Alice: {Erased: true}}, "member_unreachable"},
		{"members down", nil, "members_unavailable"},
		{"restored", contacts{testenv.Alice: {}}, "sent"},
	} {
		s.Contacts = tc.contacts
		before := len(rcv.bodies)
		got := send(model.ScopeUser, testenv.Alice)
		if posted := len(rcv.bodies) > before; got != tc.want || posted != (tc.want == "sent") {
			t.Errorf("%s: %s, posted %v", tc.name, got, posted)
		}
	}
	s.Contacts = contacts{}
	if got := send(model.ScopeOrganization, ""); got != "sent" {
		t.Errorf("organisation webhook: %s", got)
	}
}

func TestSender(t *testing.T) {
	e := testenv.New(t)
	rcv := &receiver{status: http.StatusNoContent}
	srv := httptest.NewServer(rcv)
	defer srv.Close()
	s := &hook.Sender{Webhooks: e.Webhooks, Contacts: contacts{testenv.Alice: {}}, HTTP: hook.NewHTTPClient(2*time.Second, true), WebURL: "https://intranet.test/", Clock: e.Clock.Now}
	ctx := testkit.As(testenv.Alice)
	v, err := e.Webhooks.Create(ctx, webhooks.Input{Scope: model.ScopeUser, Kind: model.KindWebhook, Name: "W", URL: srv.URL + "/in",
		Locale: "en"}, testenv.Alice)
	if err != nil {
		t.Fatal(err)
	}
	m := model.Message{EventID: "e1", Type: catalog.InventoryIssue, Link: "/app/inventory/i1", Params: map[string]string{"title": "Broken"}}
	if err := s.Send(ctx, model.Delivery{ID: "d1", WebhookID: v.ID, Message: m}); err != nil {
		t.Fatal(err)
	}
	var ev hook.Event
	if err := json.Unmarshal(rcv.bodies[0], &ev); err != nil || ev.ID != "d1" || ev.Type != "atl.notification.inventory.issue_reported" ||
		ev.Data.Title != "Issue reported" || ev.Data.Link != "https://intranet.test/app/inventory/i1" {
		t.Fatalf("event: %+v %v", ev, err)
	}
	if rcv.sigs[0] != hook.Sign(v.Secret, rcv.bodies[0]) || !strings.HasPrefix(rcv.sigs[0], "sha256=") {
		t.Fatalf("signature: %s", rcv.sigs[0])
	}
	rcv.status = http.StatusServiceUnavailable
	err = s.Send(ctx, model.Delivery{ID: "d2", WebhookID: v.ID, Message: m})
	if delivery.Reason(err) != "http_503" {
		t.Fatalf("transient: %v", err)
	}
	if e, ok := errors.AsType[*delivery.Error](err); !ok || e.Permanent {
		t.Fatalf("503 must be transient: %v", err)
	}
	rcv.status = http.StatusGone
	if err := s.Send(ctx, model.Delivery{ID: "d3", WebhookID: v.ID, Message: m}); delivery.Reason(err) != "http_410" {
		t.Fatalf("permanent: %v", err)
	}
	if w, _ := e.Webhooks.Get(ctx, v.ID); w.FailureCount != 2 || w.LastStatus != "http_410" {
		t.Fatalf("recorded attempts: %+v", w)
	}
	if err := s.Send(ctx, model.Delivery{ID: "d4", WebhookID: "missing", Message: m}); delivery.Reason(err) != "webhook_gone" {
		t.Fatalf("gone: %v", err)
	}
	w, _ := e.Webhooks.Get(ctx, v.ID)
	_, _ = e.Webhooks.Update(ctx, w, webhooks.Patch{Active: new(bool)})
	if err := s.Send(ctx, model.Delivery{ID: "d5", WebhookID: v.ID, Message: m}); delivery.Reason(err) != "webhook_inactive" {
		t.Fatalf("inactive: %v", err)
	}

	rcv.status = http.StatusNoContent
	d, _ := e.Webhooks.Create(ctx, webhooks.Input{Scope: model.ScopeUser, Kind: model.KindDiscord, Name: "D",
		URL: "https://discord.com/api/webhooks/1/x"}, testenv.Alice)
	dw, _ := e.Webhooks.Get(ctx, d.ID)
	_, _ = e.Webhooks.Update(ctx, dw, webhooks.Patch{})
	// Point the Discord webhook to the test receiver by sealing another URL directly.
	sealed, _ := e.Keys.SealString(context.Background(), d.ID, srv.URL+"/discord")
	_, _ = e.Store.Webhooks.UpdateOne(context.Background(), map[string]any{"_id": d.ID}, map[string]any{"$set": map[string]any{"url": sealed}})
	long := model.Message{EventID: "e2", Type: catalog.Broadcast, Params: map[string]string{"title": strings.Repeat("t", 300), "body": "b"}}
	if err := s.Send(ctx, model.Delivery{ID: "d6", WebhookID: d.ID, Message: long}); err != nil {
		t.Fatal(err)
	}
	var body struct {
		Embeds []struct {
			Title string `json:"title"`
		} `json:"embeds"`
	}
	if err := json.Unmarshal(rcv.bodies[len(rcv.bodies)-1], &body); err != nil || len([]rune(body.Embeds[0].Title)) != 256 {
		t.Fatalf("discord body: %+v %v", body, err)
	}
	srv.Close()
	if err := s.Send(ctx, model.Delivery{ID: "d7", WebhookID: d.ID, Message: long}); delivery.Reason(err) != "network_error" {
		t.Fatalf("network: %v", err)
	}
}
