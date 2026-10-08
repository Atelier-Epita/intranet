package inbox_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/dispatch"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/inbox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

type forgetter struct{ ids []string }

func (f *forgetter) Forget(id string) { f.ids = append(f.ids, id) }

func TestInbox(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Alice)
	for _, id := range []string{"e1", "e2", "e3"} {
		e.Clock.Advance(time.Second)
		m := model.Message{EventID: id, Type: catalog.InventoryIssue, Params: map[string]string{"title": id}}
		if _, err := e.Dispatcher.Dispatch(testenv.Service(), dispatch.Request{Message: m, Users: []string{testenv.Alice, testenv.Bob}}); err != nil {
			t.Fatal(err)
		}
	}
	ns, err := e.Inbox.List(ctx, testenv.Alice, false, "", 2)
	if err != nil || len(ns) != 2 || ns[0].EventID != "e3" {
		t.Fatalf("list: %+v %v", ns, err)
	}
	if more, _ := e.Inbox.List(ctx, testenv.Alice, false, ns[1].ID, 10); len(more) != 1 || more[0].EventID != "e1" {
		t.Fatalf("next page: %+v", more)
	}
	if v := inbox.Render(ns[0], "en"); v.Title != "Issue reported" || v.Body != "An issue was reported: e3" {
		t.Fatalf("render: %+v", v)
	}
	if err := e.Inbox.MarkRead(ctx, testenv.Alice, ns[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := e.Inbox.MarkRead(ctx, testenv.Alice, ns[0].ID); err != nil {
		t.Fatal("idempotent read")
	}
	if err := e.Inbox.MarkRead(ctx, testenv.Bob, ns[0].ID); problem.From(err).Status != http.StatusNotFound {
		t.Fatalf("another user's notification: %v", err)
	}
	if n, _ := e.Inbox.UnreadCount(ctx, testenv.Alice); n != 2 {
		t.Fatalf("unread: %d", n)
	}
	if u, _ := e.Inbox.List(ctx, testenv.Alice, true, "", 10); len(u) != 2 {
		t.Fatalf("unread list: %d", len(u))
	}
	if n, err := e.Inbox.MarkAllRead(ctx, testenv.Alice); err != nil || n != 2 {
		t.Fatalf("read all: %d %v", n, err)
	}
	if n, _ := e.Inbox.UnreadCount(ctx, testenv.Alice); n != 0 {
		t.Fatal("all read")
	}
	if len(e.Audits(t, "notifications.notification.read")) != 1 || len(e.Audits(t, "notifications.notification.read_all")) != 1 {
		t.Fatal("audits")
	}

	_ = e.Prefs.Set(ctx, testenv.Alice, map[string][]catalog.Channel{catalog.BorrowingOverdue: {catalog.Email}})
	_, _ = e.Webhooks.Create(ctx, webhooks.Input{Scope: model.ScopeUser, Kind: model.KindWebhook, Name: "W", URL: "https://x.test"}, testenv.Alice)
	_ = e.Store.SetCreator(context.Background(), "F1", testenv.Alice)
	_, _ = e.Dispatcher.Dispatch(testenv.Service(), dispatch.Request{Message: model.Message{EventID: "e9", Type: catalog.BorrowingOverdue},
		Users: []string{testenv.Alice}})
	f := &forgetter{}
	er := &inbox.Eraser{Store: e.Store, Webhooks: e.Webhooks, Cache: f}
	if err := er.Erase(testenv.Service(), testenv.Alice); err != nil {
		t.Fatal(err)
	}
	mine := bson.D{{Key: "user_id", Value: testenv.Alice}}
	if testenv.Count(t, e.Store.Notifications, mine)+testenv.Count(t, e.Store.Preferences, mine)+
		testenv.Count(t, e.Store.Deliveries, mine)+testenv.Count(t, e.Store.Webhooks, bson.D{})+testenv.Count(t, e.Store.Creators, mine) != 0 {
		t.Fatal("erasure left data")
	}
	if testenv.Count(t, e.Store.Notifications, bson.D{{Key: "user_id", Value: testenv.Bob}}) != 3 || f.ids[0] != testenv.Alice {
		t.Fatal("other users kept, cache forgotten")
	}
	if len(e.Audits(t, "notifications.member.erase")) != 1 {
		t.Fatal("erasure audited")
	}
}
