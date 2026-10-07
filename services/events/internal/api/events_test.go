package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

type eventPage struct {
	Items      []event.Event `json:"items"`
	NextCursor string        `json:"next_cursor"`
}

type occPage struct {
	Items      []event.Occurrence `json:"items"`
	NextCursor string             `json:"next_cursor"`
}

func TestCreate(t *testing.T) {
	x := newHarness(t)
	d := event.Details{Title: "Atelier", StartsAt: at(8, 14), EndsAt: at(8, 16), SiteID: "paris",
		ProjectID: "01JABCDEFGHJKMNPQRSTVWXYZ0"}
	x.expect(x.call(http.MethodPost, "/v1/events", "", d), http.StatusUnauthorized, nil)
	x.expect(x.call(http.MethodPost, "/v1/events", "u1", d), http.StatusForbidden, nil)
	// The project parent is passed to authz: a project-scoped grant allows the creation.
	x.authz.Grant("u1", PermCreate, authzclient.Scope{Projects: []string{d.ProjectID}})
	e := x.create("u1", d)
	if e.CreatedBy != "u1" || e.Visibility != event.Private || e.Timezone != "Europe/Paris" || e.ItemIDs == nil ||
		e.StartsAt.Format(time.RFC3339) != "2026-10-08T14:00:00+02:00" {
		t.Fatalf("created %+v", e)
	}
	x.expect(x.call(http.MethodPost, "/v1/events", "u1", event.Details{SiteID: "paris"}), http.StatusUnprocessableEntity, nil)
	x.expect(x.call(http.MethodPost, "/v1/events", "u1", "nope"), http.StatusBadRequest, nil)
	x.authz.Fail = true
	x.expect(x.call(http.MethodPost, "/v1/events", "u1", d), http.StatusServiceUnavailable, nil)
}

func TestReadAccess(t *testing.T) {
	x := newHarness(t)
	pub, priv := x.seed()
	path := "/v1/events/" + priv.ID
	x.expect(x.call(http.MethodGet, path, "", nil), http.StatusUnauthorized, nil)
	x.expect(x.call(http.MethodGet, "/v1/events/"+pub.ID, "u2", nil), http.StatusOK, nil)
	x.expect(x.call(http.MethodGet, path, "u1", nil), http.StatusOK, nil)
	// Unreadable private events are hidden as not found.
	if w := x.call(http.MethodGet, path, "u2", nil); w.Code != http.StatusNotFound || code(w) != "event_not_found" {
		t.Fatalf("hidden: %d", w.Code)
	}
	x.authz.Grant("u2", PermReadPrivate, authzclient.Scope{IDs: []string{priv.ID}})
	x.expect(x.call(http.MethodGet, path, "u2", nil), http.StatusOK, nil)
	// manage_all only applies in admin mode.
	x.authz.Grant("u3", PermManageAll, authzclient.Scope{All: true})
	x.expect(x.call(http.MethodGet, path, "u3", nil), http.StatusNotFound, nil)
	x.expect(x.call(http.MethodGet, path, "u3!", nil), http.StatusOK, nil)
	x.authz.Fail = true
	x.expect(x.call(http.MethodGet, path, "u3", nil), http.StatusServiceUnavailable, nil)
	x.expect(x.call(http.MethodGet, "/v1/events", "u3", nil), http.StatusServiceUnavailable, nil)
	x.expect(x.call(http.MethodGet, "/v1/events/occurrences", "u3", nil), http.StatusServiceUnavailable, nil)
	x.authz.Fail = false
	x.expect(x.call(http.MethodGet, "/v1/events/missing", "u1", nil), http.StatusNotFound, nil)

	// Lists and occurrences filter private events by the read_private scope.
	var list eventPage
	x.expect(x.call(http.MethodGet, "/v1/events?limit=1", "u4", nil), http.StatusOK, &list)
	if len(list.Items) != 1 || list.Items[0].ID != pub.ID || list.NextCursor != "" {
		t.Fatalf("u4 list %+v", list)
	}
	x.expect(x.call(http.MethodGet, "/v1/events?limit=1&site=paris", "u3!", nil), http.StatusOK, &list)
	if len(list.Items) != 1 || list.NextCursor == "" {
		t.Fatalf("admin list %+v", list)
	}
	x.expect(x.call(http.MethodGet, "/v1/events?cursor="+list.NextCursor, "u3!", nil), http.StatusOK, &list)
	if len(list.Items) != 1 {
		t.Fatal("second page")
	}
	x.expect(x.call(http.MethodGet, "/v1/events?mine=true", "u1", nil), http.StatusOK, &list)
	if len(list.Items) != 2 {
		t.Fatal("mine")
	}
	x.expect(x.call(http.MethodGet, "/v1/events?mine=true", "key:K1", nil), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodGet, "/v1/events?mine=maybe", "u1", nil), http.StatusBadRequest, nil)
	x.expect(x.call(http.MethodGet, "/v1/events?limit=x", "u1", nil), http.StatusBadRequest, nil)

	var occ occPage
	x.expect(x.call(http.MethodGet, "/v1/events/occurrences?"+q(at(6, 0), at(14, 0)), "u4", nil), http.StatusOK, &occ)
	if len(occ.Items) != 2 || occ.Items[0].EventID != pub.ID {
		t.Fatalf("u4 occurrences %+v", occ.Items)
	}
	x.authz.Grant("u4", PermReadPrivate, authzclient.Scope{Sites: []string{"paris"}})
	x.expect(x.call(http.MethodGet, "/v1/events/occurrences?site=paris&"+q(at(6, 0), at(14, 0)), "u4", nil), http.StatusOK, &occ)
	if len(occ.Items) != 3 || occ.Items[1].EventID != priv.ID {
		t.Fatalf("u4 occurrences with scope %+v", occ.Items)
	}
	x.expect(x.call(http.MethodGet, "/v1/events/occurrences?project=01JABCDEFGHJKMNPQRSTVWXYZ0", "u4", nil), http.StatusOK, &occ)
	if len(occ.Items) != 0 {
		t.Fatal("project filter")
	}
	for _, bad := range []string{"from=x", "limit=0", "mine=x", "cursor=x"} {
		if w := x.call(http.MethodGet, "/v1/events/occurrences?"+bad, "u4", nil); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", bad, w.Code)
		}
	}
}

func TestUpdateDelete(t *testing.T) {
	x := newHarness(t)
	pub, priv := x.seed()
	path := "/v1/events/" + pub.ID
	title := map[string]any{"title": "Soirée makers (hebdo)"}
	// Creator may update; others need update or manage_all (admin mode).
	var e event.Event
	x.expect(x.call(http.MethodPatch, path, "u1", title), http.StatusOK, &e)
	if e.Title != "Soirée makers (hebdo)" || e.Version != 2 {
		t.Fatalf("updated %+v", e)
	}
	x.expect(x.call(http.MethodPatch, path, "u2", title), http.StatusForbidden, nil)
	x.authz.Grant("u3", PermManageAll, authzclient.Scope{All: true})
	if w := x.call(http.MethodPatch, path, "u3", title); code(w) != "admin_mode_required" {
		t.Fatalf("manage_all without admin mode: %d %s", w.Code, w.Body)
	}
	x.expect(x.call(http.MethodPatch, path, "u3!", map[string]any{"location": "Salle 2"}), http.StatusOK, &e)
	x.authz.Grant("u2", PermUpdate, authzclient.Scope{Sites: []string{"paris"}})
	x.expect(x.call(http.MethodPatch, path, "u2", map[string]any{"description": "Ouvert à tous"}), http.StatusOK, nil)
	x.expect(x.call(http.MethodPatch, path, "u2", map[string]any{}), http.StatusOK, nil)
	x.expect(x.call(http.MethodPatch, path, "u2", map[string]any{"title": ""}), http.StatusUnprocessableEntity, nil)
	x.expect(x.call(http.MethodPatch, path, "u2", "x"), http.StatusBadRequest, nil)
	// Moving to another site requires create there.
	move := map[string]any{"site_id": "lyon"}
	x.expect(x.call(http.MethodPatch, path, "u1", move), http.StatusForbidden, nil)
	x.authz.Grant("u1", PermCreate, authzclient.Scope{Sites: []string{"paris", "lyon"}})
	x.expect(x.call(http.MethodPatch, path, "u1", move), http.StatusOK, &e)
	if e.SiteID != "lyon" {
		t.Fatal("not moved")
	}
	// Private events stay hidden from users who cannot read them, even with update elsewhere.
	x.expect(x.call(http.MethodPatch, "/v1/events/"+priv.ID, "u5", title), http.StatusNotFound, nil)

	x.expect(x.call(http.MethodDelete, path, "u2", nil), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodDelete, "/v1/events/"+priv.ID, "u1", nil), http.StatusNoContent, nil)
	x.expect(x.call(http.MethodDelete, path, "u3!", nil), http.StatusNoContent, nil)
	x.expect(x.call(http.MethodGet, path, "u1", nil), http.StatusNotFound, nil)
	x.expect(x.call(http.MethodDelete, path, "u1", nil), http.StatusNotFound, nil)
}

func TestWriteConflictsAndOutage(t *testing.T) {
	x := newHarness(t)
	pub, _ := x.seed()
	path := "/v1/events/" + pub.ID
	_ = x.env.Store.Client.Disconnect(t.Context())
	x.expect(x.call(http.MethodPatch, path, "u1", map[string]any{"title": "x"}), http.StatusServiceUnavailable, nil)
	x.expect(x.call(http.MethodDelete, path, "u1", nil), http.StatusServiceUnavailable, nil)
	x.expect(x.call(http.MethodPost, "/v1/events", "u1", event.Details{Title: "x", StartsAt: at(8, 1),
		EndsAt: at(8, 2), SiteID: "paris"}), http.StatusServiceUnavailable, nil)
}
