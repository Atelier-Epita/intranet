package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/token"
)

const (
	alice = "0b7c6d1e-1111-4a2b-9c3d-000000000001"
	role  = "01JABCDEFGHJKMNPQRSTVWXYZ1"
	prole = "01JABCDEFGHJKMNPQRSTVWXYZ2"
)

// invitations creates, as u1, an invitation-only private event and a closed one shown as busy.
func (x *harness) invitations() (event.Event, event.Event) {
	x.authz.Grant("u1", PermCreate, authzclient.Scope{Sites: []string{"paris"}})
	inv := x.create("u1", event.Details{Title: "Comité", Description: "Ordre du jour", StartsAt: at(8, 18),
		EndsAt: at(8, 20), SiteID: "paris", Location: "Salle 1",
		Invitees: event.Invitees{UserIDs: []string{alice}, RoleIDs: []string{role}, ProjectRoleIDs: []string{prole}}})
	busy := x.create("u1", event.Details{Title: "Réparation laser", Description: "Secret", StartsAt: at(9, 9),
		EndsAt: at(9, 12), SiteID: "paris", Location: "Fablab", ItemIDs: []string{"01JABCDEFGHJKMNPQRSTVWXYZ3"},
		ShowAsBusy: true})
	return inv, busy
}

func TestInvitationsGet(t *testing.T) {
	x := newHarness(t)
	inv, busy := x.invitations()
	if inv.InviteReadPrivateHolders == nil || *inv.InviteReadPrivateHolders || inv.Invitees.UserIDs[0] != alice ||
		busy.Invitees.UserIDs == nil || !busy.ShowAsBusy {
		t.Fatalf("created %+v", inv)
	}
	x.authz.roles["r1"] = authzclient.Roles{Global: []string{role}}
	x.authz.roles["r2"] = authzclient.Roles{Project: []string{prole}}
	x.authz.Grant("rp", PermReadPrivate, authzclient.Scope{All: true})
	x.authz.Grant("mgr", PermUpdate, authzclient.Scope{Sites: []string{"paris"}})
	path := "/v1/events/" + inv.ID
	for user, want := range map[string]int{"u1": 200, alice: 200, "r1": 200, "r2": 200, "mgr": 200, "rp": 404, "u9": 404} {
		if w := x.Call(http.MethodGet, path, user, nil); w.Code != want {
			t.Errorf("%s: %d, want %d", user, w.Code, want)
		}
	}
	// Opening the event to read_private holders.
	x.Expect(x.Call(http.MethodPatch, path, "u1", map[string]any{"invite_read_private_holders": true}), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodGet, path, "rp", nil), http.StatusOK, nil)

	// Busy events are redacted for uninvited readers, who cannot change them.
	var v event.Event
	x.Expect(x.Call(http.MethodGet, "/v1/events/"+busy.ID, "u9", nil), http.StatusOK, &v)
	if !v.Busy || v.Title != event.BusyTitle || v.Description != "" || v.CreatedBy != "" || v.Location != "Fablab" ||
		len(v.ItemIDs) != 1 || len(v.Invitees.UserIDs) != 0 {
		t.Fatalf("busy view %+v", v)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/events/"+busy.ID, "u1", nil), http.StatusOK, &v)
	if v.Busy || v.Title != "Réparation laser" {
		t.Fatalf("creator view %+v", v)
	}
	x.Expect(x.Call(http.MethodPatch, "/v1/events/"+busy.ID, "u9", map[string]any{"title": "x"}), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodDelete, "/v1/events/"+busy.ID, "u9", nil), http.StatusForbidden, nil)

	// Validation of invitees.
	bad := map[string]any{"invitees": map[string]any{"user_ids": []string{"not-a-uuid"}, "role_ids": []string{"x"}}}
	x.Expect(x.Call(http.MethodPatch, path, "u1", bad), http.StatusUnprocessableEntity, nil)
}

func TestInvitationsLists(t *testing.T) {
	x := newHarness(t)
	inv, busy := x.invitations()
	x.authz.roles["r1"] = authzclient.Roles{Global: []string{role}}
	var occ pagination.Page[event.Occurrence]
	before := x.authz.roleCalls
	x.Expect(x.Call(http.MethodGet, "/v1/events/occurrences?"+q(at(6, 0), at(14, 0)), "r1", nil), http.StatusOK, &occ)
	if x.authz.roleCalls != before+1 {
		t.Fatalf("roles fetched %d times", x.authz.roleCalls-before)
	}
	if len(occ.Items) != 2 || occ.Items[0].EventID != inv.ID || occ.Items[0].Busy || !occ.Items[1].Busy ||
		occ.Items[1].Title != event.BusyTitle || occ.Items[1].Description != "" || occ.Items[1].CreatedBy != "" {
		t.Fatalf("occurrences %+v", occ.Items)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/events/occurrences?"+q(at(6, 0), at(14, 0)), "u9", nil), http.StatusOK, &occ)
	if len(occ.Items) != 1 || occ.Items[0].EventID != busy.ID || !occ.Items[0].Busy {
		t.Fatalf("uninvited occurrences %+v", occ.Items)
	}
	var list pagination.Page[event.Event]
	x.Expect(x.Call(http.MethodGet, "/v1/events", "u9", nil), http.StatusOK, &list)
	if len(list.Items) != 1 || !list.Items[0].Busy || list.Items[0].Title != event.BusyTitle {
		t.Fatalf("uninvited list %+v", list.Items)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/events", "u1", nil), http.StatusOK, &list)
	if len(list.Items) != 2 || list.Items[0].Busy || list.Items[1].Busy {
		t.Fatalf("creator list %+v", list.Items)
	}
}

func TestInvitationsPublicFeeds(t *testing.T) {
	x := newHarness(t)
	inv, busy := x.invitations()
	var page struct{ Items []PublicEvent }
	x.Expect(x.Call(http.MethodGet, "/v1/public/events?"+q(at(6, 0), at(14, 0)), "", nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].ID != busy.ID || !page.Items[0].Busy || page.Items[0].Title != event.BusyTitle ||
		page.Items[0].Description != "" || page.Items[0].Location != "Fablab" {
		t.Fatalf("public %+v", page.Items)
	}
	w := x.Call(http.MethodGet, "/v1/public/calendar.ics", "", nil)
	x.Expect(w, http.StatusOK, nil)
	body := w.Body.String()
	if !strings.Contains(body, "SUMMARY:Réservé") || !strings.Contains(body, "CLASS:CONFIDENTIAL") ||
		strings.Contains(body, "Secret") || strings.Contains(body, "laser") || strings.Contains(body, "DESCRIPTION") ||
		strings.Contains(body, inv.ID) {
		t.Fatalf("public feed %s", body)
	}

	// Personal feeds use the owner's roles: invited through a role, the owner sees the details.
	var issued token.Issued
	x.Expect(x.Call(http.MethodPost, "/v1/events/me/calendar-token", "r1", nil), http.StatusCreated, &issued)
	feed := "/v1/public/calendar/" + issued.Token + ".ics"
	body = x.Call(http.MethodGet, feed, "", nil).Body.String()
	if strings.Contains(body, "Comité") || !strings.Contains(body, "SUMMARY:Réservé") {
		t.Fatalf("uninvited token feed %s", body)
	}
	x.authz.roles["r1"] = authzclient.Roles{Global: []string{role}}
	body = x.Call(http.MethodGet, feed, "", nil).Body.String()
	if !strings.Contains(body, "SUMMARY:Comité") || !strings.Contains(body, "DESCRIPTION:Ordre du jour") ||
		!strings.Contains(body, "CLASS:PRIVATE") || !strings.Contains(body, "CLASS:CONFIDENTIAL") {
		t.Fatalf("invited token feed %s", body)
	}
}
