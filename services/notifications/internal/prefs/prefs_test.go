package prefs_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
)

func TestPreferences(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Alice)
	p, err := e.Prefs.Get(ctx, testenv.Alice)
	if err != nil || len(p.Types) != len(catalog.All()) {
		t.Fatalf("defaults: %v %v", p, err)
	}
	err = e.Prefs.Set(ctx, testenv.Alice, map[string][]catalog.Channel{
		catalog.BorrowingDueSoon:    {catalog.Webhook, catalog.InApp, catalog.InApp},
		catalog.EventsPublicCreated: {catalog.Email},
	})
	if err != nil {
		t.Fatal(err)
	}
	p, _ = e.Prefs.Get(ctx, testenv.Alice)
	for _, en := range p.Types {
		if en.Type == catalog.BorrowingDueSoon && (!en.Customised || !slices.Equal(en.Channels, []catalog.Channel{catalog.InApp, catalog.Webhook})) {
			t.Fatalf("customised: %+v", en)
		}
	}
	chans, err := e.Prefs.Channels(ctx, []string{testenv.Alice, testenv.Bob}, catalog.BorrowingDueSoon)
	if err != nil || len(chans[testenv.Alice]) != 2 || len(chans[testenv.Bob]) != 2 || chans[testenv.Bob][1] != catalog.Email {
		t.Fatalf("channels: %v %v", chans, err)
	}
	if c, _ := e.Prefs.Channels(ctx, nil, catalog.BorrowingDueSoon); len(c) != 0 {
		t.Fatal("no users")
	}
	users, err := e.Prefs.OptedIn(ctx, catalog.EventsPublicCreated)
	if err != nil || len(users) != 1 || users[0] != testenv.Alice {
		t.Fatalf("opted in: %v %v", users, err)
	}
	if err := e.Prefs.Set(ctx, testenv.Alice, map[string][]catalog.Channel{catalog.EventsPublicCreated: nil}); err != nil {
		t.Fatal(err)
	}
	if users, _ := e.Prefs.OptedIn(ctx, catalog.EventsPublicCreated); len(users) != 0 {
		t.Fatalf("reset: %v", users)
	}
	err = e.Prefs.Set(ctx, testenv.Alice, map[string][]catalog.Channel{"nope": {}, catalog.BorrowingOverdue: {"sms"}})
	if p := problem.From(err); p.Status != http.StatusUnprocessableEntity && p.Status != http.StatusBadRequest {
		t.Fatalf("validation: %v", err)
	}
	if n := len(e.Audits(t, "notifications.preference.update")); n != 2 {
		t.Fatalf("audits: %d", n)
	}
}
