package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/dispatch"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/inbox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/prefs"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

func TestInboxAPI(t *testing.T) {
	x := newHarness(t)
	for _, id := range []string{"e1", "e2", "e3"} {
		x.env.Clock.Advance(time.Second)
		m := model.Message{EventID: id, Type: catalog.InventoryIssue, Params: map[string]string{"title": id}, Link: "/app/inventory/i1"}
		if _, err := x.env.Dispatcher.Dispatch(testenv.Service(), dispatch.Request{Message: m, Users: []string{alice}}); err != nil {
			t.Fatal(err)
		}
	}
	x.Expect(x.Call(http.MethodGet, "/v1/notifications", "", nil), http.StatusUnauthorized, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/notifications", "service", nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/notifications?limit=x", alice, nil), http.StatusBadRequest, nil)
	var page listPage[inbox.View]
	x.Expect(x.Call(http.MethodGet, "/v1/notifications?limit=2", alice, nil, "Accept-Language", "en-GB"), http.StatusOK, &page)
	if len(page.Items) != 2 || page.NextCursor == "" || page.Items[0].Title != "Issue reported" {
		t.Fatalf("page: %+v", page)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/notifications?locale=fr&cursor="+page.NextCursor, alice, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].Title != "Problème signalé" {
		t.Fatalf("next page: %+v", page)
	}
	var count struct{ Count int }
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/unread-count", alice, nil), http.StatusOK, &count)
	if count.Count != 3 {
		t.Fatalf("count: %+v", count)
	}
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/"+page.Items[0].ID+"/read", alice, nil), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/"+page.Items[0].ID+"/read", bob, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/notifications?unread=true", alice, nil), http.StatusOK, &page)
	if len(page.Items) != 2 {
		t.Fatalf("unread: %d", len(page.Items))
	}
	var upd struct{ Updated int }
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/read-all", alice, nil), http.StatusOK, &upd)
	if upd.Updated != 2 {
		t.Fatalf("read all: %+v", upd)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/unread-count", alice, nil), http.StatusOK, &count)
	if count.Count != 0 {
		t.Fatal("all read")
	}
	for _, path := range []string{"/v1/notifications/unread-count", "/v1/notifications/preferences"} {
		x.Expect(x.Call(http.MethodGet, path, "service", nil), http.StatusForbidden, nil)
	}
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/read-all", "service", nil), http.StatusForbidden, nil)
}

func TestPreferencesAPI(t *testing.T) {
	x := newHarness(t)
	var p prefs.Preferences
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/preferences", alice, nil), http.StatusOK, &p)
	if len(p.Types) != len(catalog.All()) {
		t.Fatalf("prefs: %d", len(p.Types))
	}
	x.Expect(x.Call(http.MethodPut, "/v1/notifications/preferences", alice, map[string]any{"nope": 1}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPut, "/v1/notifications/preferences", alice, map[string]any{"types": map[string]any{"x": []string{}}}),
		http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPut, "/v1/notifications/preferences", alice, map[string]any{"types": map[string]any{
		catalog.EventsPublicCreated: []string{"in_app", "email"},
	}}), http.StatusOK, &p)
	for _, e := range p.Types {
		if e.Type == catalog.EventsPublicCreated && (len(e.Channels) != 2 || !e.Customised) {
			t.Fatalf("updated: %+v", e)
		}
	}
	x.Expect(x.Call(http.MethodPut, "/v1/notifications/preferences", "service", map[string]any{"types": map[string]any{}}), http.StatusForbidden, nil)
}

func TestAlertsAPI(t *testing.T) {
	x := newHarness(t)
	body := map[string]any{"version": "4", "status": "firing", "alerts": []map[string]any{{"status": "firing", "labels": map[string]string{"alertname": "Down"}}}}
	x.Expect(x.Call(http.MethodPost, "/internal/v1/alerts", "", body), http.StatusUnauthorized, nil)
	x.Expect(x.Call(http.MethodPost, "/internal/v1/alerts", "", body, "Authorization", "Bearer wrong"), http.StatusUnauthorized, nil)
	x.Expect(x.Call(http.MethodPost, "/internal/v1/alerts", "", "nope", "Authorization", "Bearer secret"), http.StatusBadRequest, nil)
	var res struct{ Processed int }
	x.Expect(x.Call(http.MethodPost, "/internal/v1/alerts", "", body, "Authorization", "Bearer secret"), http.StatusOK, &res)
	if res.Processed != 1 || x.alerts.kind != "service" {
		t.Fatalf("alerts: %+v %v", res, x.alerts.kind)
	}
}

func TestBroadcastsAPI(t *testing.T) {
	x := newHarness(t)
	body := map[string]any{"title": "Fermeture", "body": "Lundi"}
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/broadcasts", alice, body), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/broadcasts", alice, nil), http.StatusForbidden, nil)
	x.authz.Grant(alice, PermBroadcastSend, authzclient.Scope{All: true})
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/broadcasts", alice, "x"), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/broadcasts", alice, map[string]any{"title": "t", "body": "b", "link": "javascript:x"}),
		http.StatusUnprocessableEntity, nil)
	var b model.Broadcast
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/broadcasts", alice, body), http.StatusAccepted, &b)
	var page listPage[model.Broadcast]
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/broadcasts", alice, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].ID != b.ID || x.authz.Checks()[0] != PermBroadcastSend+" atl:notifications:*:broadcast/*" {
		t.Fatalf("broadcasts: %+v %v", page, x.authz.Checks())
	}
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/broadcasts?cursor=!!!", alice, nil), http.StatusBadRequest, nil)
}

func TestWebhooksAPI(t *testing.T) {
	x := newHarness(t)
	in := map[string]any{"kind": "webhook", "name": "Mine", "url": "https://example.org/hook"}
	var v webhooks.View
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/webhooks", "service", in), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/webhooks", alice, "x"), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/webhooks", alice, map[string]any{"kind": "x"}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/webhooks", alice, in), http.StatusCreated, &v)
	if v.Secret == "" || v.Scope != model.ScopeUser || v.OwnerID != alice {
		t.Fatalf("created: %+v", v)
	}
	path := "/v1/notifications/webhooks/" + v.ID
	x.Expect(x.Call(http.MethodGet, path, bob, nil), http.StatusNotFound, nil)
	v = webhooks.View{}
	x.Expect(x.Call(http.MethodGet, path, alice, nil), http.StatusOK, &v)
	if v.Secret != "" {
		t.Fatal("the secret is only shown once")
	}
	x.Expect(x.Call(http.MethodPatch, path, alice, "x"), http.StatusBadRequest, nil)
	x.Expect(x.Call(http.MethodPatch, path, alice, map[string]any{"name": "Renamed"}), http.StatusOK, &v)
	if v.Name != "Renamed" {
		t.Fatalf("patched: %+v", v)
	}
	x.Expect(x.Call(http.MethodPatch, path, alice, map[string]any{"name": ""}), http.StatusUnprocessableEntity, nil)
	var test struct{ Status, Error string }
	x.Expect(x.Call(http.MethodPost, path+"/test", alice, nil), http.StatusOK, &test)
	if test.Status != model.StatusSent {
		t.Fatalf("test: %+v", test)
	}
	x.tester.fail = true
	x.Expect(x.Call(http.MethodPost, path+"/test", alice, nil), http.StatusOK, &test)
	if test.Status != model.StatusFailed || test.Error != "http_404" {
		t.Fatalf("failed test: %+v", test)
	}
	var log listPage[deliveryView]
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/deliveries?webhook="+v.ID+"&status=failed", alice, nil, "Accept-Language", "en"), http.StatusOK, &log)
	if len(log.Items) != 1 || log.Items[0].Title != "Webhook test" {
		t.Fatalf("delivery log: %+v", log)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/deliveries", alice, nil), http.StatusOK, &log)
	if len(log.Items) != 2 {
		t.Fatalf("own deliveries: %d", len(log.Items))
	}
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/deliveries?webhook="+v.ID, bob, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/deliveries?limit=0", bob, nil), http.StatusBadRequest, nil)
	var list listPage[webhooks.View]
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/webhooks", alice, nil), http.StatusOK, &list)
	if len(list.Items) != 1 {
		t.Fatalf("mine: %+v", list)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/webhooks?limit=-1", alice, nil), http.StatusBadRequest, nil)

	org := map[string]any{"scope": "organization", "kind": "discord", "name": "Serveur", "url": "https://discord.com/api/webhooks/1/x",
		"types": []string{catalog.InventoryIssue}}
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/webhooks", bob, org), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/webhooks?scope=organization", bob, nil), http.StatusForbidden, nil)
	x.authz.Grant(bob, PermWebhookManage, authzclient.Scope{All: true})
	x.Expect(x.Call(http.MethodPost, "/v1/notifications/webhooks", bob, org), http.StatusCreated, &v)
	list = listPage[webhooks.View]{}
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/webhooks?scope=organization", bob, nil), http.StatusOK, &list)
	if len(list.Items) != 1 || list.Items[0].OwnerID != "" {
		t.Fatalf("organisation: %+v", list)
	}
	orgPath := "/v1/notifications/webhooks/" + v.ID
	x.Expect(x.Call(http.MethodGet, orgPath, alice, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/deliveries?webhook="+v.ID, bob, nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodDelete, orgPath, bob, nil), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodDelete, orgPath, bob, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodDelete, path, alice, nil), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/notifications/webhooks/x", "service", nil), http.StatusForbidden, nil)
}
