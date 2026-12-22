package docstore_test

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
)

func TestStore(t *testing.T) {
	client, db := mongotest.Start(t)
	s, out := docstore.New(client, db, "things"), testkit.Outbox{DB: db}
	ctx := testkit.As("u1")
	things := db.Collection("things")
	insert := func(id string) func(context.Context) error {
		return func(ctx context.Context) error {
			_, err := things.InsertOne(ctx, bson.D{{Key: "_id", Value: id}})
			return err
		}
	}
	count := func() int64 {
		n, _ := things.CountDocuments(ctx, bson.D{})
		return n
	}

	rec := s.Record(ctx, "things.thing.create", "atl:things:paris:thing/A")
	if err := s.Tx(ctx, []audit.Record{rec}, insert("A")); err != nil {
		t.Fatal(err)
	}
	recs := out.Audits(t, "things.thing.create")
	if count() != 1 || len(recs) != 1 || recs[0].Service != "things" || recs[0].ActorID != "u1" || recs[0].Outcome != audit.Success {
		t.Fatalf("audit %+v", recs)
	}

	eff := docstore.Effects{Events: []docstore.Event{{Type: "things.thing.created", Subject: "B", Site: "paris", Data: map[string]int{"n": 1}}}}
	eff.Add(docstore.Effects{Audit: []audit.Record{rec}})
	if err := s.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) { return eff, insert("B")(ctx) }); err != nil {
		t.Fatal(err)
	}
	evs := out.Published(t, "things.thing.v1", "things.thing.created")
	if len(evs) != 1 || evs[0].Source != "things" || evs[0].Subject != "B" || evs[0].Site != "paris" || evs[0].ActorID != "u1" ||
		len(out.Audits(t, "things.thing.create")) != 2 {
		t.Fatalf("event %+v", evs)
	}

	// Neither the data nor the effects of a failed write are kept.
	boom := errors.New("boom")
	err := s.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error { return errors.Join(insert("C")(ctx), boom) })
	if !errors.Is(err, boom) {
		t.Fatalf("error %v", err)
	}
	bad := docstore.Effects{Events: []docstore.Event{{Type: "things.thing.created", Data: make(chan int)}}}
	if s.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) { return bad, insert("D")(ctx) }) == nil {
		t.Fatal("unencodable event accepted")
	}
	if count() != 2 || len(out.Raw(t, "")) != 3 {
		t.Fatalf("rolled back write kept: %d documents, %d messages", count(), len(out.Raw(t, "")))
	}
}
