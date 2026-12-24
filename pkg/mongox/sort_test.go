package mongox_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
)

func TestPageBy(t *testing.T) {
	client, db := mongotest.Start(t)
	ctx := context.Background()
	c := db.Collection("sorted")
	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	if _, err := c.InsertMany(ctx, []bson.M{
		{"_id": "A", "name": "élodie", "on": "2026-01-02", "at": day(2), "n": 3, "nested": bson.M{"v": 1.5}, "ok": true},
		{"_id": "B", "name": "Zoé", "on": "2024-05-01", "at": day(1), "n": 1, "nested": bson.M{"v": 0.5}, "ok": false},
		{"_id": "C", "name": "Eric", "at": day(2), "n": 2},
		{"_id": "D", "name": "ELODIE", "on": "", "at": day(3), "n": 3},
		{"_id": "X", "name": "hidden", "hidden": true},
	}); err != nil {
		t.Fatal(err)
	}
	by := pagination.Sortable{
		"name": {Key: "name", Text: true}, "on": {Key: "on", Missing: "9999-12-31"}, "raw": {Key: "on"},
		"at": {Key: "at"}, "n": {Key: "n"}, "v": {Key: "nested.v"}, "ok": {Key: "ok"},
	}
	filter := bson.D{{Key: "hidden", Value: nil}}
	for sort, want := range map[string]string{
		"name": "ADCB", "-name": "BCDA",
		"on": "BACD", "-on": "DCAB", // without a date: the most recent
		"raw": "CDBA", "-raw": "ABDC", // without a date: the lowest
		"at": "BACD", "-at": "DCAB",
		"n": "BCAD", "-n": "DACB",
		"v": "CDBA", "-v": "ABDC",
		"ok": "CDBA", "-ok": "ABDC",
		"": "ABCD",
	} {
		for _, size := range []int{1, 2, 3, 4} {
			got, after, id := "", (*pagination.Cursor)(nil), ""
			for range 5 {
				o, err := by.Parse(sort, after)
				if err != nil {
					t.Fatal(err)
				}
				page, err := mongox.PageBy[struct {
					ID string `bson:"_id"`
				}](ctx, c, slices.Clone(filter), o, id, size+1)
				if err != nil {
					t.Fatal(err)
				}
				for _, d := range page[:min(size, len(page))] {
					got += d.ID
					id = d.ID
				}
				if o != nil {
					after = o.Next
				}
				if len(page) <= size {
					if after != nil {
						t.Errorf("%q by %d: a cursor on the last page", sort, size)
					}
					break
				}
			}
			if got != want {
				t.Errorf("%q by %d: %s, want %s", sort, size, got, want)
			}
		}
	}
	o, _ := by.Parse("n", nil)
	if _, err := mongox.PageBy[struct {
		N string `bson:"n"`
	}](ctx, c, filter, o, "", 5); err == nil {
		t.Error("undecodable documents accepted")
	}
	_ = client.Disconnect(ctx)
	if _, err := mongox.PageBy[doc](ctx, c, filter, o, "", 5); err == nil {
		t.Error("query on a closed client")
	}
}
