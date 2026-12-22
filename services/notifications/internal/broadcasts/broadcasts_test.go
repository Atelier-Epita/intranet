package broadcasts_test

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/broadcasts"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
)

func TestBroadcasts(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Alice)
	for _, in := range []broadcasts.Input{{Title: "", Body: "b"}, {Title: "t", Body: ""}, {Title: "t", Body: "b", Link: "//evil.test"},
		{Title: "t", Body: "b", Link: "https://evil.test"}, {Title: "t", Body: "b", Link: "/a b"}} {
		if _, err := e.Broadcasts.Create(ctx, in, testenv.Alice); problem.From(err).Status != http.StatusUnprocessableEntity {
			t.Fatalf("invalid %+v: %v", in, err)
		}
	}
	b, err := e.Broadcasts.Create(ctx, broadcasts.Input{Title: " Fermeture ", Body: "Atelier fermé lundi", Link: "/app/events"}, testenv.Alice)
	if err != nil || b.Title != "Fermeture" || b.SenderID != testenv.Alice {
		t.Fatalf("create: %+v %v", b, err)
	}
	if evs := e.Published(t, "notifications.broadcast.v1", broadcasts.EventCreated); len(evs) != 1 || evs[0].Subject != b.ID {
		t.Fatalf("published: %+v", evs)
	}
	if bs, err := e.Broadcasts.List(ctx, "", 10); err != nil || len(bs) != 1 {
		t.Fatalf("list: %v %v", bs, err)
	}
}
