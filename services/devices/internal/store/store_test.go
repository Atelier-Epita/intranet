package store

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

type doc struct {
	ID string `bson:"_id"`
	N  int    `bson:"n"`
}

func TestStore(t *testing.T) {
	client, db := mongotest.Start(t)
	s := New(client, db)
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: Service, Kind: principal.KindService})
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	err := s.Tx(ctx, nil, func(ctx context.Context) error {
		for _, id := range []string{"a", "b", "c"} {
			if _, err := s.Jobs.InsertOne(ctx, doc{ID: id}); err != nil {
				return err
			}
		}
		return s.Publish(ctx, "devices.job.queued", "a", "paris", map[string]string{"x": "y"})
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Audit(ctx, Record(ctx, "devices.job.create", "atl:devices:paris:job/a")); err != nil {
		t.Fatal(err)
	}
	if asc, _ := Page[doc](ctx, s.Jobs, bson.D{}, "a", 10); len(asc) != 2 || asc[0].ID != "b" {
		t.Fatalf("page %+v", asc)
	}
	if desc, _ := PageDesc[doc](ctx, s.Jobs, bson.D{}, "c", 1); len(desc) != 1 || desc[0].ID != "b" {
		t.Fatalf("page desc %+v", desc)
	}
	if _, found, err := Get[doc](ctx, s.Jobs, ByID("z")); found || err != nil {
		t.Fatal("missing doc found")
	}
	if n, _ := s.Next(ctx, "c"); n != 1 {
		t.Fatal("counter")
	}
	if n, _ := s.Next(ctx, "c"); n != 2 {
		t.Fatal("counter increment")
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := Find[doc](cctx, s.Jobs, bson.D{}); err == nil {
		t.Fatal("cancelled find")
	}
	if _, _, err := Get[doc](cctx, s.Jobs, ByID("a")); err == nil {
		t.Fatal("cancelled get")
	}
	if _, err := s.Next(cctx, "c"); err == nil {
		t.Fatal("cancelled counter")
	}
}
