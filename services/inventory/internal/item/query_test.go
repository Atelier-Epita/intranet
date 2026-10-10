package item_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func names(its []item.Item) string {
	out := make([]string, len(its))
	for i, it := range its {
		out[i] = it.Name
	}
	return strings.Join(out, ",")
}

func TestList(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	room := mustLocation(t, e, "", "Salle")
	shelf := mustLocation(t, e, room.ID, "Étagère")
	a := tool("Perceuse Électrique")
	a.LocationID, a.Tags, a.Category, a.Brand = shelf.ID, []string{"bois"}, "electro", "Bosch"
	mustCreate(t, e, a)
	b := consumable("Fil PLA", 1)
	b.LocationID, b.ProjectID, b.LowStockThreshold = room.ID, "p1", ptr(2.0)
	mustCreate(t, e, b)
	c := tool("Scie")
	c.SiteID, c.Status = "strasbourg", item.StatusBroken
	mustCreate(t, e, c)
	m := tool("Laser")
	m.Kind = item.KindMachine
	del := mustCreate(t, e, m)
	if _, err := e.Items.Delete(ctx, del.ID); err != nil {
		t.Fatal(err)
	}
	all := authzclient.Scope{All: true}
	cases := []struct {
		f    item.Filter
		want string
	}{
		{item.Filter{}, "Perceuse Électrique,Fil PLA,Scie"},
		{item.Filter{IncludeDeleted: true}, "Perceuse Électrique,Fil PLA,Scie,Laser"},
		{item.Filter{Query: "perc elec"}, "Perceuse Électrique"},
		{item.Filter{Query: "BOSCH"}, "Perceuse Électrique"},
		{item.Filter{Query: "?!"}, "Perceuse Électrique,Fil PLA,Scie"},
		{item.Filter{Site: "strasbourg"}, "Scie"},
		{item.Filter{Location: room.ID}, "Perceuse Électrique,Fil PLA"},
		{item.Filter{Location: shelf.ID}, "Perceuse Électrique"},
		{item.Filter{Kinds: []string{item.KindConsumable}}, "Fil PLA"},
		{item.Filter{Kinds: []string{item.KindTool, item.KindMachine}}, "Perceuse Électrique,Scie"},
		{item.Filter{Status: item.StatusBroken}, "Scie"},
		{item.Filter{Category: "electro"}, "Perceuse Électrique"},
		{item.Filter{Tag: "Bois"}, "Perceuse Électrique"},
		{item.Filter{Project: "p1"}, "Fil PLA"},
		{item.Filter{LowStock: true}, "Fil PLA"},
	}
	for i, tc := range cases {
		if tc.f.Scope.Empty() {
			tc.f.Scope = all
		}
		got, err := e.Items.List(ctx, tc.f, "", 10)
		if err != nil || names(got) != tc.want {
			t.Errorf("case %d: got %q (%v), want %q", i, names(got), err, tc.want)
		}
	}
	scoped := []struct {
		s    authzclient.Scope
		want string
	}{
		{authzclient.Scope{Sites: []string{"strasbourg"}}, "Scie"},
		{authzclient.Scope{Projects: []string{"p1"}}, "Fil PLA"},
		{authzclient.Scope{IDs: []string{"none"}}, ""},
	}
	for i, tc := range scoped {
		got, err := e.Items.List(ctx, item.Filter{Scope: tc.s}, "", 10)
		if err != nil || names(got) != tc.want {
			t.Errorf("scope %d: got %q (%v), want %q", i, names(got), err, tc.want)
		}
	}
	first, _ := e.Items.List(ctx, item.Filter{Scope: all}, "", 1)
	next, _ := e.Items.List(ctx, item.Filter{Scope: all}, first[0].ID, 10)
	if len(next) != 2 {
		t.Fatalf("cursor page %d", len(next))
	}
	if _, err := e.Items.List(ctx, item.Filter{Location: "missing", Scope: all}, "", 10); err == nil {
		t.Fatal("unknown location accepted")
	}
	n := 0
	err := e.Items.Each(ctx, item.Filter{Scope: all}, func(item.Item) error { n++; return nil })
	if err != nil || n != 3 {
		t.Fatalf("each %d %v", n, err)
	}
	stop := fmt.Errorf("stop")
	if err := e.Items.Each(ctx, item.Filter{Scope: all}, func(item.Item) error { return stop }); !errors.Is(err, stop) {
		t.Fatal(err)
	}
}

// TestListIndexes asserts that the main list queries are served by an index (no COLLSCAN).
func TestListIndexes(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	room := mustLocation(t, e, "", "Salle")
	docs := make([]any, 0, 300)
	for i := range 300 {
		docs = append(docs, item.Item{ID: fmt.Sprintf("%026d", i), Fields: item.Fields{Kind: item.KindTool,
			Name: fmt.Sprint("outil ", i), SiteID: "paris", Tags: []string{}, Photos: []string{},
			RequiredTrainingTypeIDs: []string{}}, Status: item.StatusAvailable, ShortCode: fmt.Sprintf("A-%08d", i),
			SearchTerms: []string{"outil", fmt.Sprint(i)}})
	}
	if _, err := e.Store.Items.InsertMany(ctx, docs); err != nil {
		t.Fatal(err)
	}
	all := authzclient.Scope{All: true}
	filters := []item.Filter{
		{Sort: item.RecentUsage, Scope: all},
		{Sort: item.RecentUsage, Site: "paris", Status: item.StatusAvailable, Scope: all},
		{Scope: all}, {Site: "paris", Scope: all}, {Query: "per", Scope: all}, {Location: room.ID, Scope: all},
		{Kinds: []string{item.KindConsumable}, Scope: all}, {Status: item.StatusLost, Scope: all},
		{Category: "x", Scope: all}, {Tag: "bois", Scope: all}, {Project: "p1", Scope: all},
		{LowStock: true, Scope: all}, {Scope: authzclient.Scope{Sites: []string{"paris"}, Projects: []string{"p1"}}},
		{Query: "outil 12", Site: "paris", Scope: authzclient.Scope{Sites: []string{"paris"}}},
	}
	for i, f := range filters {
		d, err := e.Items.Bson(ctx, f)
		if err != nil {
			t.Fatal(err)
		}
		var res bson.Raw
		sort := bson.D{{Key: "_id", Value: 1}}
		if f.Sort == item.RecentUsage {
			sort = bson.D{{Key: "last_used_at", Value: -1}, {Key: "_id", Value: -1}}
		}
		cmd := bson.D{{Key: "explain", Value: bson.D{{Key: "find", Value: "items"}, {Key: "filter", Value: d},
			{Key: "sort", Value: sort}, {Key: "limit", Value: 26}}}}
		if err := e.Store.DB.RunCommand(context.Background(), cmd).Decode(&res); err != nil {
			t.Fatal(err)
		}
		plan := res.Lookup("queryPlanner", "winningPlan").String()
		if strings.Contains(plan, "COLLSCAN") || !strings.Contains(plan, "IXSCAN") {
			t.Errorf("filter %d: %v uses %s", i, d, plan)
		}
	}
}
