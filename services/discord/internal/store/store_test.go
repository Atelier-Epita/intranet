package store_test

import (
	"context"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
	"github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

func TestARNs(t *testing.T) {
	cases := map[string]string{
		store.GuildARN("100").String():         "atl:discord:*:guild/100",
		store.GuildARN("*").String():           "atl:discord:*:guild/*",
		store.MappingARN("100", "R1").String(): "atl:discord:*:guild/100/role-mapping/R1",
		store.LinkARN(testenv.User1).String():  "atl:discord:*:link/" + testenv.User1,
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("%s, want %s", got, want)
		}
	}
	if p := principal.FromContext(store.ServiceContext(context.Background())); p.ID != "discord" || p.Kind != principal.KindService {
		t.Fatal(p)
	}
}

// TestAudit checks that writes enqueue audit records holding ARNs and IDs only.
func TestAudit(t *testing.T) {
	e := testenv.New(t)
	e.Authorized(t, testenv.G)
	var msgs []outbox.Message
	cur, err := e.Store.DB.Collection(outbox.Collection).Find(context.Background(), bson.D{})
	if err != nil || cur.All(context.Background(), &msgs) != nil {
		t.Fatal(err)
	}
	if len(msgs) != 2 {
		t.Fatalf("join + authorize expected, got %d", len(msgs))
	}
	for _, m := range msgs {
		if s := string(m.Value); !strings.Contains(s, `"resource":"atl:discord:*:guild/100"`) || strings.Contains(s, "Guild 100") {
			t.Fatalf("audit record %s", s)
		}
	}
	if _, found, err := store.Get[model.Guild](context.Background(), e.Store.Guilds, store.ByID(testenv.G)); !found || err != nil {
		t.Fatal("guild", err)
	}
	if gs, err := store.Find[model.Guild](context.Background(), e.Store.Guilds, bson.D{}); err != nil || len(gs) != 1 {
		t.Fatal(gs, err)
	}
}

func TestPage(t *testing.T) {
	e := testenv.New(t)
	ctx := context.Background()
	for _, id := range []string{"300", "100", "200"} {
		if _, err := e.Store.Guilds.InsertOne(ctx, model.Guild{ID: id, Status: model.StatusPending}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.Store.Guilds.InsertOne(ctx, model.Guild{ID: "400", Status: model.StatusAuthorized}); err != nil {
		t.Fatal(err)
	}
	pending := store.Eq("status", model.StatusPending)
	gs, err := store.Page[model.Guild](ctx, e.Store.Guilds, pending, "", 2)
	if err != nil || len(gs) != 2 || gs[0].ID != "100" || gs[1].ID != "200" {
		t.Fatalf("first page %v %v", gs, err)
	}
	gs, err = store.Page[model.Guild](ctx, e.Store.Guilds, pending, gs[1].ID, 2)
	if err != nil || len(gs) != 1 || gs[0].ID != "300" {
		t.Fatalf("second page %v %v", gs, err)
	}
	if _, found, err := store.Get[model.Guild](ctx, e.Store.Guilds, store.ByID("999")); found || err != nil {
		t.Fatal("missing guild", found, err)
	}
}

func TestReadErrors(t *testing.T) {
	e := testenv.New(t)
	ctx := context.Background()
	if _, err := e.Store.Guilds.InsertOne(ctx, model.Guild{ID: "100"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Find[int](ctx, e.Store.Guilds, bson.D{}); err == nil || !strings.Contains(err.Error(), "decode") {
		t.Fatalf("decode error expected, got %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := store.Find[model.Guild](cancelled, e.Store.Guilds, bson.D{}); err == nil || !strings.Contains(err.Error(), "find") {
		t.Fatalf("find error expected, got %v", err)
	}
	if _, found, err := store.Get[model.Guild](cancelled, e.Store.Guilds, store.ByID("100")); found || err == nil {
		t.Fatalf("get error expected, got %v %v", found, err)
	}
}
