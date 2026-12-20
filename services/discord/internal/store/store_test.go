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
		model.MappingID("100", "R1"):           "100:R1",
		model.ManagedID("100", "500", "120"):   "100:500:120",
		model.SyncedID("100", "E1"):            "100:E1",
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
