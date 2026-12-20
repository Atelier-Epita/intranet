package eventsync_test

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	. "github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

func TestPage(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	if _, err := e.Guilds.SetEventSync(ctx, G, true); err != nil {
		t.Fatal(err)
	}
	now := e.Clock.Now()
	for _, id := range []string{"E1", "E2", "E3"} {
		e.Source.Put(eventsync.PublicEvent{ID: id, Title: id, Next: slot(now.Add(time.Hour), time.Hour)})
	}
	if err := e.Events.SyncAll(ctx); err != nil {
		t.Fatal(err)
	}
	var seen []string
	p := pagination.Params{Limit: 2}
	for {
		page, err := e.Events.Page(ctx, G, p)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range page.Items {
			seen = append(seen, s.IntranetEventID)
		}
		if page.NextCursor == "" {
			break
		}
		if p.After, err = pagination.Decode(page.NextCursor); err != nil {
			t.Fatal(err)
		}
	}
	if len(seen) != 3 || seen[0] != "E1" || seen[2] != "E3" {
		t.Fatalf("synced %v", seen)
	}
	if page, err := e.Events.Page(ctx, "999", pagination.Params{Limit: 2}); err != nil || len(page.Items) != 0 {
		t.Fatalf("other guild %+v %v", page, err)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := e.Events.Page(cancelled, G, pagination.Params{Limit: 2}); err == nil {
		t.Fatal("store failure must surface")
	}
}
