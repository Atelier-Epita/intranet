package dispatch_test

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/dispatch"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

func TestRecipients(t *testing.T) {
	got := dispatch.Recipients([]string{"a", "", "b", "a", "me"}, "me")
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("recipients: %v", got)
	}
}

func TestDispatch(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	alice := testenv.As(testenv.Alice)
	_ = e.Prefs.Set(alice, testenv.Alice, map[string][]catalog.Channel{
		catalog.InventoryIssue: {catalog.InApp, catalog.Email, catalog.Discord, catalog.Webhook},
	})
	discord, err := e.Webhooks.Create(alice, webhooks.Input{Scope: model.ScopeUser, Kind: model.KindDiscord, Name: "D",
		URL: "https://discord.com/api/webhooks/1/abc"}, testenv.Alice)
	if err != nil {
		t.Fatal(err)
	}
	org, _ := e.Webhooks.Create(alice, webhooks.Input{Scope: model.ScopeOrganization, Kind: model.KindWebhook, Name: "O",
		URL: "https://example.org/hook", Types: []string{catalog.InventoryIssue}}, "")
	_, _ = e.Webhooks.Create(alice, webhooks.Input{Scope: model.ScopeOrganization, Kind: model.KindWebhook, Name: "Other",
		URL: "https://example.org/other", Types: []string{catalog.InventoryStockLow}}, "")
	m := model.Message{EventID: "ev1", Type: catalog.InventoryIssue, SiteID: "paris", Link: "/app/inventory/i1",
		OccurredAt: time.Now(), ActorID: testenv.Carol}
	req := dispatch.Request{Message: m, Users: []string{testenv.Alice, testenv.Bob, testenv.Carol}, AlertList: true}
	res, err := e.Dispatcher.Dispatch(ctx, req)
	// Alice: in-app + e-mail + Discord; Bob: in-app (defaults); org webhook; alert list.
	if err != nil || res.Notifications != 2 || res.Deliveries != 4 {
		t.Fatalf("dispatch: %+v %v", res, err)
	}
	if n := testenv.Count(t, e.Store.Deliveries, bson.D{{Key: "webhook_id", Value: discord.ID}}); n != 1 {
		t.Fatalf("discord deliveries: %d", n)
	}
	if n := testenv.Count(t, e.Store.Deliveries, bson.D{{Key: "webhook_id", Value: org.ID}}); n != 1 {
		t.Fatalf("org deliveries: %d", n)
	}
	if n := testenv.Count(t, e.Store.Notifications, bson.D{{Key: "user_id", Value: testenv.Carol}}); n != 0 {
		t.Fatal("the actor must not be notified")
	}
	again, err := e.Dispatcher.Dispatch(ctx, req)
	if err != nil || again.Notifications+again.Deliveries != 0 {
		t.Fatalf("idempotency: %+v %v", again, err)
	}
	if n := len(e.Audits(t, "notifications.notification.create")); n != 1 {
		t.Fatalf("audits: %d", n)
	}
	if res, err := e.Dispatcher.Dispatch(ctx, dispatch.Request{Message: model.Message{EventID: "x", Type: "nope"}}); err != nil || res.Notifications != 0 {
		t.Fatal("unknown types are ignored")
	}
	personal := model.Message{EventID: "ev2", Type: catalog.BorrowingDueSoon}
	if res, err := e.Dispatcher.Dispatch(ctx, dispatch.Request{Message: personal, Users: []string{testenv.Bob}}); err != nil || res.Deliveries != 1 {
		t.Fatalf("personal types skip organisation webhooks: %+v %v", res, err)
	}
}
