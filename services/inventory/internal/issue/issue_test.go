package issue_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/history"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/issue"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

const photo = "01JAAAAAAAAAAAAAAAAAAAAAAA"

func ptr[T any](v T) *T { return &v }

func TestIssues(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	it, err := e.Items.Create(ctx, item.Input{Fields: item.Fields{Kind: item.KindTool, Name: "Scie", SiteID: "paris", ProjectID: "p1"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []issue.Input{{ItemID: it.ID}, {ItemID: it.ID, Title: "x", Photos: []string{"bad"}},
		{ItemID: it.ID, Title: "x", Description: string(make([]rune, 4001))}} {
		if _, err := e.Issues.Prepare(ctx, in); err == nil {
			t.Errorf("input %+v accepted", in)
		}
	}
	if _, err := e.Issues.Prepare(ctx, issue.Input{ItemID: "missing", Title: "x"}); problem.From(err).Fields["item_id"] != "not_found" {
		t.Fatal(err)
	}
	is, err := e.Issues.Prepare(ctx, issue.Input{ItemID: it.ID, Title: " Lame émoussée ", Photos: []string{photo}})
	if err != nil || is.ReportedBy != testenv.User || is.ProjectID != "p1" || is.Status != issue.StatusOpen {
		t.Fatalf("prepare %+v %v", is, err)
	}
	if is.ARN().String() != "atl:inventory:paris:issue/"+is.ID || len(is.Parents()) != 2 {
		t.Fatal(is.ARN(), is.Parents())
	}
	if is, err = e.Issues.Report(ctx, is); err != nil || is.Version != 1 {
		t.Fatal(err)
	}
	upd, err := e.Issues.Update(ctx, is.ID, issue.Patch{Title: ptr("Lame"), Description: ptr("d"), Photos: &[]string{}, AssigneeID: ptr("u3")})
	if err != nil || upd.Title != "Lame" || upd.AssigneeID != "u3" {
		t.Fatalf("update %+v %v", upd, err)
	}
	if _, err := e.Issues.Update(ctx, is.ID, issue.Patch{Title: ptr("")}); err == nil {
		t.Fatal("empty title accepted")
	}
	if _, err := e.Issues.SetStatus(ctx, is.ID, "ferme", ""); err == nil {
		t.Fatal("bad status accepted")
	}
	if _, err := e.Issues.SetStatus(ctx, is.ID, issue.StatusResolved, string(make([]rune, 4001))); err == nil {
		t.Fatal("long resolution accepted")
	}
	res, err := e.Issues.SetStatus(ctx, is.ID, issue.StatusResolved, "affûtée")
	if err != nil || res.ResolvedAt == nil || res.Resolution != "affûtée" {
		t.Fatalf("resolve %+v %v", res, err)
	}
	if same, err := e.Issues.SetStatus(ctx, is.ID, issue.StatusResolved, ""); err != nil || same.Version != res.Version {
		t.Fatal(err)
	}
	other, _ := e.Issues.Prepare(ctx, issue.Input{ItemID: it.ID, Title: "Poignée"})
	other, _ = e.Issues.Report(ctx, other)
	prog, err := e.Issues.SetStatus(ctx, other.ID, issue.StatusInProgress, "")
	if err != nil || prog.AssigneeID != testenv.User {
		t.Fatalf("in progress %+v %v", prog, err)
	}
	if _, err := e.Issues.Load(ctx, "missing"); problem.From(err).Code != "issue_not_found" {
		t.Fatal(err)
	}
	if _, err := e.Issues.Update(ctx, "missing", issue.Patch{}); err == nil {
		t.Fatal("missing issue updated")
	}
	all := authzclient.Scope{All: true}
	cases := []struct {
		f    issue.Filter
		want int
	}{
		{issue.Filter{Scope: all}, 2}, {issue.Filter{Status: issue.StatusOpen, Scope: all}, 0},
		{issue.Filter{ItemID: it.ID, Site: "paris", Project: "p1", Scope: all}, 2},
	}
	for _, tc := range cases {
		if got, err := e.Issues.List(ctx, tc.f, "", 10); err != nil || len(got) != tc.want {
			t.Errorf("filter %+v: %d %v", tc.f, len(got), err)
		}
	}
	if got, _ := e.Issues.List(ctx, issue.Filter{Scope: authzclient.Scope{Sites: []string{"strasbourg"}}}, "", 10); len(got) != 0 {
		t.Fatal("scope ignored")
	}

	// The item history merges edits, issues and custody.
	if err := e.Items.CheckOut(ctx, it.ID, "s1"); err != nil {
		t.Fatal(err)
	}
	hs, err := e.History.Item(ctx, it.ID, "", 50)
	if err != nil || len(hs) != 7 {
		t.Fatalf("history %d %v", len(hs), err)
	}
	kinds := map[string]int{}
	for _, h := range hs {
		kinds[h.Kind]++
	}
	if kinds[history.KindIssue] != 5 || kinds[history.KindBorrow] != 1 || kinds[history.KindLifecycle] != 1 || hs[0].Kind != history.KindBorrow {
		t.Fatalf("kinds %v", kinds)
	}
	older, err := e.History.Item(ctx, it.ID, hs[5].ID, 50)
	if err != nil || len(older) != 1 || older[0].Type != item.EventCreated {
		t.Fatalf("older %+v %v", older, err)
	}
}
