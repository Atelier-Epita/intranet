package delivery_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/dispatch"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
)

type fakeSender struct {
	errs  []error
	calls int
}

func (f *fakeSender) Send(context.Context, model.Delivery) error {
	f.calls++
	if len(f.errs) == 0 {
		return nil
	}
	err := f.errs[0]
	f.errs = f.errs[1:]
	return err
}

func TestReason(t *testing.T) {
	if delivery.Reason(delivery.Permanent("http_404")) != "http_404" || delivery.Reason(delivery.Transient("x")) != "x" ||
		delivery.Reason(errors.New("boom")) != "error" {
		t.Fatal("reasons")
	}
	if delivery.Permanent("a").Error() == "" || delivery.Transient("a").Error() == "" {
		t.Fatal("messages")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if delivery.Sleep(ctx, time.Hour) == nil || delivery.Sleep(context.Background(), time.Millisecond) != nil {
		t.Fatal("sleep")
	}
}

func load(t *testing.T, e *testenv.Env, key string) model.Delivery {
	t.Helper()
	ds, err := store.Find[model.Delivery](context.Background(), e.Store.Deliveries, bson.D{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ds {
		if d.Key == key {
			return d
		}
	}
	t.Fatalf("delivery %s not found", key)
	return model.Delivery{}
}

func TestWorker(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	mail := &fakeSender{errs: []error{delivery.Transient("smtp_421"), nil}}
	hook := &fakeSender{errs: []error{delivery.Permanent("http_404")}}
	var slept time.Duration
	w := &delivery.Worker{Store: e.Store, Senders: map[catalog.Channel]delivery.Sender{catalog.Email: mail, catalog.Webhook: hook},
		MaxAttempts: 3, Backoff: time.Minute, MaxBackoff: 90 * time.Second, Lease: time.Minute, Batch: 10,
		Spacing: map[catalog.Channel]time.Duration{catalog.Email: time.Second}, Now: e.Clock.Now,
		Sleep: func(_ context.Context, d time.Duration) error { slept += d; return nil }, Log: testenv.Logger()}
	alice := testenv.As(testenv.Alice)
	_ = e.Prefs.Set(alice, testenv.Alice, map[string][]catalog.Channel{catalog.BorrowingOverdue: {catalog.Email, catalog.Webhook}})
	// Alice: e-mail + a webhook delivery that never matches a sender (discord channel disabled).
	_, _ = e.Store.Webhooks.InsertOne(ctx, model.Webhook{ID: "w1", Scope: model.ScopeUser, OwnerID: testenv.Alice, Kind: model.KindWebhook,
		Active: true, Types: []string{}})
	_, _ = e.Store.Webhooks.InsertOne(ctx, model.Webhook{ID: "w2", Scope: model.ScopeOrganization, Kind: model.KindDiscord,
		Active: true, Types: []string{}})
	m := model.Message{EventID: "e1", Type: catalog.BorrowingOverdue}
	if _, err := e.Dispatcher.Dispatch(ctx, dispatch.Request{Message: m, Users: []string{testenv.Alice}, AlertList: true}); err != nil {
		t.Fatal(err)
	}
	m.Type = catalog.InventoryIssue
	m.EventID = "e2"
	_, _ = e.Dispatcher.Dispatch(ctx, dispatch.Request{Message: m})
	n, err := w.Run(ctx)
	if err != nil || n != 4 {
		t.Fatalf("first run: %d %v", n, err)
	}
	mailD := load(t, e, model.DeliveryKey("e1", testenv.Alice, catalog.Email))
	if mailD.Status != model.StatusPending || mailD.LastError != "smtp_421" || !mailD.NextAttemptAt.Equal(e.Clock.Now().Add(time.Minute)) {
		t.Fatalf("retry scheduled: %+v", mailD)
	}
	if d := load(t, e, model.DeliveryKey("e1", "w1", catalog.Webhook)); d.Status != model.StatusFailed || d.LastError != "http_404" {
		t.Fatalf("permanent: %+v", d)
	}
	if d := load(t, e, model.DeliveryKey("e2", "w2", catalog.Discord)); d.Status != model.StatusFailed || d.LastError != "channel_disabled" {
		t.Fatalf("disabled channel: %+v", d)
	}
	if slept != time.Second {
		t.Fatalf("e-mails are spaced: %v", slept)
	}
	if n, _ := w.Run(ctx); n != 0 {
		t.Fatal("nothing is due before the backoff")
	}
	e.Clock.Advance(2 * time.Minute)
	if n, err := w.Run(ctx); n != 1 || err != nil {
		t.Fatalf("retry run: %d %v", n, err)
	}
	if d := load(t, e, mailD.Key); d.Status != model.StatusSent || d.SentAt == nil || d.Attempts != 2 {
		t.Fatalf("sent: %+v", d)
	}
	if got := e.Published(t, "notifications.delivery.v1", delivery.EventFailed); len(got) != 2 {
		t.Fatalf("failed events: %d", len(got))
	}
	// Exhausted attempts.
	mail.errs = []error{errors.New("a"), errors.New("b"), errors.New("c")}
	_, _ = e.Dispatcher.Dispatch(ctx, dispatch.Request{Message: model.Message{EventID: "e3", Type: catalog.BorrowingOverdue}, Users: []string{testenv.Alice}})
	for range 3 {
		_, _ = w.Run(ctx)
		e.Clock.Advance(2 * time.Minute)
	}
	if d := load(t, e, model.DeliveryKey("e3", testenv.Alice, catalog.Email)); d.Status != model.StatusFailed || d.Attempts != 3 {
		t.Fatalf("exhausted: %+v", d)
	}
}
