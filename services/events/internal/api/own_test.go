package api

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

// TestMyInvitations: members read the events they are invited to by name, without the other guests.
func TestMyInvitations(t *testing.T) {
	const guest, friend, host = "00000000-0000-4000-8000-0000000000b2", "00000000-0000-4000-8000-0000000000c3", "00000000-0000-4000-8000-0000000000a1"
	x := newHarness(t)
	add := func(title string, users ...string) event.Event {
		return x.env.Create(t, host, event.Details{Title: title, Description: "SECRET", SiteID: "paris", StartsAt: at(6, 14), EndsAt: at(6, 15),
			Visibility: event.Private, Invitees: event.Invitees{UserIDs: users}})
	}
	add("Bureau", guest, friend)
	add("Entretien", guest)
	add("Ailleurs", friend)
	if err := x.env.Events.Delete(t.Context(), add("Annulé", guest)); err != nil {
		t.Fatal(err)
	}
	got := x.Own("/v1/events/me/invitations", guest)
	if len(got) != 2 || !strings.Contains(string(got[0]), "Bureau") || !strings.Contains(string(got[1]), "Entretien") {
		t.Fatalf("invitations %s", got)
	}
	for _, e := range got {
		for _, hidden := range []string{friend, host, "SECRET", "invitees", "created_by"} {
			if strings.Contains(string(e), hidden) {
				t.Errorf("%s in %s", hidden, e)
			}
		}
	}
	if got := x.Own("/v1/events/me/invitations", host); len(got) != 0 {
		t.Errorf("the host reads %s", got)
	}
}
