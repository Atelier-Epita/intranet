package mongox_test

import (
	"context"
	"slices"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
)

type doc struct {
	ID string `bson:"_id"`
	N  int    `bson:"n"`
}

func TestQueries(t *testing.T) {
	client, db := mongotest.Start(t)
	ctx := context.Background()
	c := db.Collection("docs")
	if got, err := mongox.Find[doc](ctx, c, bson.D{}); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("empty find %v %v", got, err)
	}
	if _, err := c.InsertMany(ctx, []doc{{"A", 1}, {"B", 2}, {"C", 2}}); err != nil {
		t.Fatal(err)
	}
	type pager func(context.Context, *mongo.Collection, bson.D, string, int) ([]doc, error)
	for _, tc := range []struct {
		name   string
		page   pager
		filter bson.D
		cursor string
		limit  int
		want   []string
	}{
		{"first", mongox.Page[doc], bson.D{}, "", 2, []string{"A", "B"}},
		{"next", mongox.Page[doc], bson.D{}, "B", 2, []string{"C"}},
		{"filtered", mongox.Page[doc], bson.D{{Key: "n", Value: 2}}, "", 9, []string{"B", "C"}},
		{"newest first", mongox.PageDesc[doc], bson.D{}, "", 2, []string{"C", "B"}},
		{"older", mongox.PageDesc[doc], bson.D{}, "B", 2, []string{"A"}},
	} {
		got, err := tc.page(ctx, c, tc.filter, tc.cursor, tc.limit)
		var ids []string
		for _, d := range got {
			ids = append(ids, d.ID)
		}
		if err != nil || !slices.Equal(ids, tc.want) {
			t.Errorf("%s: %v %v, want %v", tc.name, ids, err, tc.want)
		}
	}
	if d, found, err := mongox.Get[doc](ctx, c, mongox.ByID("C")); err != nil || !found || d.N != 2 {
		t.Fatalf("get %+v %v %v", d, found, err)
	}
	if _, found, err := mongox.Get[doc](ctx, c, mongox.ByID("Z")); err != nil || found {
		t.Fatalf("missing document: %v %v", found, err)
	}
	if _, err := mongox.Find[struct {
		N []string `bson:"n"`
	}](ctx, c, bson.D{}); err == nil {
		t.Fatal("undecodable documents accepted")
	}

	_ = client.Disconnect(ctx)
	if _, err := mongox.Find[doc](ctx, c, bson.D{}); err == nil {
		t.Fatal("find error lost")
	}
	if _, _, err := mongox.Get[doc](ctx, c, bson.D{}); err == nil {
		t.Fatal("get error reported as missing")
	}
	if err := (mongox.Indexes{c: {mongox.Index("n")}}).Ensure(ctx); err == nil {
		t.Fatal("index error lost")
	}
}

func TestIndexes(t *testing.T) {
	_, db := mongotest.Start(t)
	ctx := context.Background()
	c := db.Collection("docs")
	x := mongox.Indexes{c: {mongox.Index("a", "_id"), mongox.Unique("u"), mongox.WhenSet("p")}}
	for range 2 { // services create their indexes at every start
		if err := x.Ensure(ctx); err != nil {
			t.Fatal(err)
		}
	}
	specs, err := c.Indexes().ListSpecifications(ctx)
	if err != nil {
		t.Fatal(err)
	}
	unique := map[string]bool{}
	for _, s := range specs {
		unique[s.Name] = s.Unique != nil && *s.Unique
	}
	if len(unique) != 4 || unique["a_1__id_1"] || !unique["u_1"] || unique["p_1"] {
		t.Fatalf("indexes %v", unique)
	}
	cur, err := c.Indexes().List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var raw []bson.M
	if err := cur.All(ctx, &raw); err != nil {
		t.Fatal(err)
	}
	for _, m := range raw {
		if _, partial := m["partialFilterExpression"]; partial != (m["name"] == "p_1") {
			t.Fatalf("partial index %v", m)
		}
	}
}
