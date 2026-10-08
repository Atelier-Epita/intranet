package index

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/search/internal/model"
	"github.com/Atelier-Epita/intranet/services/search/internal/testenv"
)

func all(types ...string) []any {
	var out []any
	for _, t := range types {
		out = append(out, term("type", t))
	}
	return out
}

func ids(p Page) []string {
	var out []string
	for _, r := range p.Items {
		out = append(out, r.Type+":"+r.ID)
	}
	return out
}

func TestIntegration(t *testing.T) {
	url := testenv.OpenSearch(t)
	ctx := context.Background()
	x, err := New([]string{url}, "search-test")
	if err != nil {
		t.Fatal(err)
	}
	if err := x.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if created, err := x.Ensure(ctx); err != nil || !created {
		t.Fatalf("ensure: %v %v", created, err)
	}
	if created, err := x.Ensure(ctx); err != nil || created {
		t.Fatalf("ensure again: %v %v", created, err)
	}
	docs := []model.Document{
		{Type: model.TypeItem, ID: "I1", Title: "Perceuse à percussion", Subtitle: "A-7K3QZ0MD · Outillage", Keywords: []string{"A-7K3QZ0MD", "Bosch"}, SiteID: "paris", URL: "/app/inventory/I1"},
		{Type: model.TypeItem, ID: "I2", Title: "Scie sauteuse", Keywords: []string{"Makita"}, SiteID: "strasbourg", URL: "/app/inventory/I2"},
		{Type: model.TypeEvent, ID: "E1", Title: "Événement portes ouvertes", URL: "/app/events/E1",
			ACL: model.ACL{Visibility: "private", CreatorID: "u1", InviteeIDs: []string{"u2"}, MemberIDs: []string{"u2"}}},
		{Type: model.TypeMember, ID: "u2", Title: "Zoé Martin", URL: "/app/members/u2"},
		{Type: model.TypeInvoice, ID: "F1", Title: "F-PAR-2026-0001", Keywords: []string{"F-PAR-2026-0001"}, SiteID: "paris", URL: "/app/finance/invoices/F1"},
	}
	for _, d := range docs {
		if err := x.Upsert(ctx, d, 1000); err != nil {
			t.Fatal(err)
		}
	}
	// An older version never overwrites a newer one.
	stale := docs[1]
	stale.Title = "Ancien titre"
	if err := x.Upsert(ctx, stale, 999); err != nil {
		t.Fatal(err)
	}
	if err := x.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	everything := all(model.Types...)
	cases := map[string][]string{
		"perceuse":        {"item:I1"},
		"perceuze":        {"item:I1"},  // typo
		"perc":            {"item:I1"},  // prefix
		"evenement porte": {"event:E1"}, // accents folded, prefix on the last token
		"zoe":             {"member:u2"},
		"a-7k3qz0md":      {"item:I1"}, // exact code
		"F-PAR-2026-0001": {"invoice:F1"},
		"sauteuse":        {"item:I2"},
		"ancien":          nil,
	}
	for q, want := range cases {
		p, err := x.Search(ctx, Query{Text: q, Filters: everything, Limit: 10})
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		if got := ids(p); len(want) > 0 && (len(got) == 0 || got[0] != want[0]) || len(want) == 0 && len(got) > 0 {
			t.Errorf("%q: got %v, want %v first", q, got, want)
		}
	}
	// Filters restrict the visible documents.
	p, _ := x.Search(ctx, Query{Text: "perceuse", Filters: all(model.TypeEvent), Limit: 10})
	if len(p.Items) != 0 {
		t.Fatalf("filtered type visible: %v", ids(p))
	}
	if p, _ := x.Search(ctx, Query{Text: "perceuse", Limit: 10}); len(p.Items) != 0 {
		t.Fatal("no filter must return nothing")
	}
	// Pagination with a cursor.
	pa, _ := x.Search(ctx, Query{Text: "outillage makita perceuse sauteuse", Filters: all(model.TypeItem), Limit: 1})
	if len(pa.Items) != 1 || pa.Next == nil {
		t.Fatalf("first page: %v %v", ids(pa), pa.Next)
	}
	pb, _ := x.Search(ctx, Query{Text: "outillage makita perceuse sauteuse", Filters: all(model.TypeItem), Limit: 1, After: pa.Next})
	if len(pb.Items) != 1 || pb.Items[0].ID == pa.Items[0].ID {
		t.Fatalf("second page: %v", ids(pb))
	}

	// Erasure removes the member document and the ACL references.
	if err := x.EraseMember(ctx, "u2"); err != nil {
		t.Fatal(err)
	}
	q := map[string]any{"bool": map[string]any{"filter": []any{term("type", model.TypeEvent), term("acl.invitee_ids", "u2")}}}
	if p, _ := x.Search(ctx, Query{Text: "evenement", Filters: []any{q}, Limit: 10}); len(p.Items) != 0 {
		t.Fatalf("erased member still invited: %v", ids(p))
	}
	if p, _ := x.Search(ctx, Query{Text: "zoe", Filters: everything, Limit: 10}); len(p.Items) != 0 {
		t.Fatal("erased member still indexed")
	}
	// Events after erasure still update the document (update_by_query bumped the version).
	ev := docs[2]
	ev.Title = "Atelier couture"
	if err := x.Upsert(ctx, ev, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	// Deletes are versioned too; stale purge removes what a backfill did not write.
	if err := x.Delete(ctx, model.TypeItem, "I2", 2000); err != nil {
		t.Fatal(err)
	}
	if err := x.Delete(ctx, model.TypeItem, "missing", 2000); err != nil {
		t.Fatal(err)
	}
	if err := x.PurgeStale(ctx, model.TypeInvoice, time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	_ = x.Refresh(ctx)
	p, _ = x.Search(ctx, Query{Text: "sauteuse couture F-PAR-2026-0001", Filters: everything, Limit: 10})
	if got := ids(p); !slices.Equal(got, []string{"event:E1"}) {
		t.Fatalf("after delete and purge: %v", got)
	}
}
