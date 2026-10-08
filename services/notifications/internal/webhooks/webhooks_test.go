package webhooks_test

import (
	"net/http"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

func ptr[T any](v T) *T { return &v }

func TestWebhooks(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Alice)
	invalid := []webhooks.Input{
		{Scope: "x", Kind: model.KindWebhook, Name: "n", URL: "https://example.org"},
		{Scope: model.ScopeUser, Kind: model.KindDiscord, Name: "n", URL: "https://example.org/api/webhooks/1"},
		{Scope: model.ScopeUser, Kind: model.KindWebhook, Name: "", URL: "https://example.org"},
		{Scope: model.ScopeUser, Kind: model.KindWebhook, Name: "n", URL: "ftp://example.org"},
		{Scope: model.ScopeUser, Kind: model.KindWebhook, Name: "n", URL: "https://u:p@example.org"},
		{Scope: model.ScopeUser, Kind: model.KindWebhook, Name: "n", URL: "https://example.org", Types: []string{catalog.InventoryIssue}},
		{Scope: model.ScopeOrganization, Kind: model.KindWebhook, Name: "n", URL: "https://example.org", Types: []string{catalog.BorrowingDueSoon}},
		{Scope: model.ScopeUser, Kind: "x", Name: "n", URL: "https://example.org", Locale: "de"},
	}
	for i, in := range invalid {
		if _, err := e.Webhooks.Create(ctx, in, testenv.Alice); problem.From(err).Status != http.StatusUnprocessableEntity {
			t.Errorf("invalid %d accepted: %v", i, err)
		}
	}
	v, err := e.Webhooks.Create(ctx, webhooks.Input{Scope: model.ScopeUser, Kind: model.KindWebhook, Name: "Mine",
		URL: "https://example.org/hook?x=1"}, testenv.Alice)
	if err != nil || v.Secret == "" || v.URLHint != "https://example.org" || v.Locale != "fr" || !v.Active {
		t.Fatalf("create: %+v %v", v, err)
	}
	w, err := e.Webhooks.Get(ctx, v.ID)
	if err != nil || w.URL == "https://example.org/hook?x=1" {
		t.Fatalf("URL must be sealed: %+v %v", w, err)
	}
	url, secret, err := e.Webhooks.Open(ctx, w)
	if err != nil || url != "https://example.org/hook?x=1" || secret != v.Secret {
		t.Fatalf("open: %q %q %v", url, secret, err)
	}
	up, err := e.Webhooks.Update(ctx, w, webhooks.Patch{Name: ptr("Renamed"), URL: ptr("https://example.com/h"), Active: ptr(true),
		Locale: ptr("en"), RotateSecret: true, Types: ptr([]string{})})
	if err != nil || up.Name != "Renamed" || up.Secret == "" || up.Secret == v.Secret || up.Version != 2 || up.URLHint != "https://example.com" {
		t.Fatalf("update: %+v %v", up, err)
	}
	if _, err := e.Webhooks.Update(ctx, w, webhooks.Patch{Name: ptr("x")}); problem.From(err).Status != http.StatusConflict {
		t.Fatalf("stale version: %v", err)
	}
	w, _ = e.Webhooks.Get(ctx, v.ID)
	bad := webhooks.Patch{Name: ptr(""), URL: ptr("x"), Types: ptr([]string{"nope"}), Locale: ptr("")}
	if _, err := e.Webhooks.Update(ctx, w, bad); problem.From(err).Status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid patch: %v", err)
	}
	if err := e.Webhooks.RecordAttempt(ctx, w.ID, "http_500", false); err != nil {
		t.Fatal(err)
	}
	_ = e.Webhooks.RecordAttempt(ctx, w.ID, "http_500", false)
	if w, _ = e.Webhooks.Get(ctx, v.ID); w.FailureCount != 2 || w.LastStatus != "http_500" {
		t.Fatalf("attempts: %+v", w)
	}
	_ = e.Webhooks.RecordAttempt(ctx, w.ID, "http_200", true)
	if w, _ = e.Webhooks.Get(ctx, v.ID); w.FailureCount != 0 {
		t.Fatalf("reset: %+v", w)
	}
	e.Clock.Advance(time.Second)
	d, _ := e.Webhooks.Create(ctx, webhooks.Input{Scope: model.ScopeUser, Kind: model.KindDiscord, Name: "D",
		URL: "https://discord.com/api/webhooks/1/x"}, testenv.Alice)
	if d.Secret != "" {
		t.Fatal("discord webhooks have no secret")
	}
	dw, _ := e.Webhooks.Get(ctx, d.ID)
	if _, err := e.Webhooks.Update(ctx, dw, webhooks.Patch{RotateSecret: true}); err == nil {
		t.Fatal("discord secret rotation accepted")
	}
	org, _ := e.Webhooks.Create(ctx, webhooks.Input{Scope: model.ScopeOrganization, Kind: model.KindWebhook, Name: "O",
		URL: "https://example.org/o", Types: []string{catalog.InventoryIssue, catalog.InventoryIssue}}, "")
	if len(org.Types) != 1 {
		t.Fatalf("types deduplicated: %v", org.Types)
	}
	if vs, err := e.Webhooks.List(ctx, model.ScopeUser, testenv.Alice, "", 10); err != nil || len(vs) != 2 || vs[0].ID != d.ID {
		t.Fatalf("list: %+v %v", vs, err)
	}
	if vs, _ := e.Webhooks.List(ctx, model.ScopeOrganization, "", "", 10); len(vs) != 1 {
		t.Fatalf("org list: %+v", vs)
	}
	ow, _ := e.Webhooks.Get(ctx, org.ID)
	if err := e.Webhooks.Delete(ctx, ow); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Webhooks.Get(ctx, org.ID); problem.From(err).Status != http.StatusNotFound {
		t.Fatalf("deleted: %v", err)
	}
	if _, _, err := e.Webhooks.Open(ctx, ow); err == nil {
		t.Fatal("shredded key must not open")
	}
	n, err := e.Webhooks.EraseOwner(ctx, testenv.Alice)
	if err != nil || n != 2 || testenv.Count(t, e.Store.Webhooks, bson.D{}) != 0 {
		t.Fatalf("erase: %d %v", n, err)
	}
	if len(e.Audits(t, "notifications.webhook.create")) != 3 || len(e.Audits(t, "notifications.webhook.delete")) != 1 {
		t.Fatal("audits")
	}
}
