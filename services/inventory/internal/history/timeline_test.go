package history_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/services/inventory/internal/history"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/issue"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestItemTimeline(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	it, err := e.Items.Create(ctx, item.Input{Fields: item.Fields{Kind: item.KindTool, Name: "Perceuse", SiteID: "paris"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Items.ChangeStatus(ctx, it.ID, item.StatusBroken, "moteur"); err != nil {
		t.Fatal(err)
	}
	is, err := e.Issues.Prepare(ctx, issue.Input{ItemID: it.ID, Title: "Moteur"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Issues.Report(ctx, is); err != nil {
		t.Fatal(err)
	}
	all, err := e.History.Item(ctx, it.ID, "", 10)
	if err != nil || len(all) != 3 {
		t.Fatalf("timeline %+v %v", all, err)
	}
	if all[0].Kind != history.KindIssue || all[1].Kind != history.KindStatus || all[2].Kind != history.KindLifecycle ||
		all[2].ActorID != testenv.User || all[1].Data["reason"] != "moteur" {
		t.Fatalf("kinds %+v", all)
	}
	older, err := e.History.Item(ctx, it.ID, all[0].ID, 1)
	if err != nil || len(older) != 1 || older[0].ID != all[1].ID {
		t.Fatalf("page %+v %v", older, err)
	}
	if none, err := e.History.Item(ctx, "missing", "", 10); err != nil || len(none) != 0 {
		t.Fatalf("missing %+v %v", none, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := e.History.Item(cancelled, it.ID, "", 10); err == nil {
		t.Fatal("history read on a closed client")
	}
}
