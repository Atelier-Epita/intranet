package erasure_test

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/events/internal/erasure"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
)

func TestHandler(t *testing.T) {
	const member = "0b9c1f3e-1111-4a5b-8c9d-000000000001"
	env := testenv.New(t)
	ctx := context.Background()
	handle := func(typ, subject string, data any) error {
		t.Helper()
		ev, err := cloudevent.New(ctx, "members", typ, subject, data)
		if err != nil {
			t.Fatal(err)
		}
		return erasure.Handler(env.Tokens, env.Events, testkit.Logger())(ctx, ev)
	}
	if outbox.TopicOf(erasure.EventErased) != erasure.Topic {
		t.Fatal("erasures are not consumed")
	}
	payload := map[string]any{"erased_at": time.Now(), "forced": true}
	for _, tc := range []struct {
		name, typ, subject string
		data               any
		erased             bool
	}{
		{"other event", "members.member.updated", member, payload, false},
		{"invalid member", erasure.EventErased, "not-a-member", payload, false},
		{"no member", erasure.EventErased, "", payload, false},
		{"subject", erasure.EventErased, member, payload, true},
		{"upper case subject", erasure.EventErased, "0B9C1F3E-1111-4A5B-8C9D-000000000001", payload, true},
		{"data", erasure.EventErased, "", map[string]any{"id": member}, true},
	} {
		tok, err := env.Tokens.Issue(ctx, member)
		if err != nil {
			t.Fatal(err)
		}
		start := env.Clock.Now()
		e := env.Create(t, "u1", event.Details{Title: "Bureau", StartsAt: start, EndsAt: start.Add(time.Hour), SiteID: "paris",
			Invitees: event.Invitees{UserIDs: []string{member}}})
		for range 2 { // events may be delivered twice
			if err := handle(tc.typ, tc.subject, tc.data); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
		}
		_, terr := env.Tokens.Resolve(ctx, tok.Token)
		if e, err = env.Events.Load(ctx, e.ID); err != nil {
			t.Fatal(err)
		}
		if invited := len(e.Invitees.UserIDs) > 0; invited == tc.erased || (terr == nil) == tc.erased {
			t.Errorf("%s: invited %v, token %v", tc.name, invited, terr)
		}
	}
	_ = env.Store.Client.Disconnect(ctx)
	if err := handle(erasure.EventErased, member, payload); problem.From(err).Status != 503 {
		t.Fatalf("outage swallowed: %v", err)
	}
}

// TestDeletedMember: the calendar token of a member stops with their deletion and works again after
// their restoration.
func TestDeletedMember(t *testing.T) {
	const member = "0b9c1f3e-1111-4a5b-8c9d-000000000001"
	env := testenv.New(t)
	ctx := context.Background()
	tok, err := env.Tokens.Issue(ctx, member)
	if err != nil {
		t.Fatal(err)
	}
	start := env.Clock.Now()
	e := env.Create(t, "u1", event.Details{Title: "Bureau", StartsAt: start, EndsAt: start.Add(time.Hour), SiteID: "paris",
		Invitees: event.Invitees{UserIDs: []string{member}}})
	for _, step := range []struct {
		typ   string
		works bool
	}{{erasure.EventDeleted, false}, {erasure.EventRestored, true}, {erasure.EventDeleted, false}} {
		ev, err := cloudevent.New(ctx, "members", step.typ, member, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := erasure.Handler(env.Tokens, env.Events, testkit.Logger())(ctx, ev); err != nil {
			t.Fatal(err)
		}
		if _, err := env.Tokens.Resolve(ctx, tok.Token); (err == nil) != step.works {
			t.Errorf("after %s: %v", step.typ, err)
		}
	}
	if e, err = env.Events.Load(ctx, e.ID); err != nil || len(e.Invitees.UserIDs) != 1 {
		t.Fatalf("invitation lost by a deletion that can be reverted: %v", err)
	}
}
