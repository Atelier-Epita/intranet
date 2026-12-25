package apikeys_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

func status(err error) int { return problem.From(err).Status }

// keyEvents returns the API key events enqueued in the outbox.
func keyEvents(t *testing.T, e *testenv.Env) []cloudevent.Event {
	t.Helper()
	cur, err := e.Store.DB.Collection(outbox.Collection).Find(context.Background(), bson.D{{Key: "topic", Value: "authz.apikey.v1"}})
	if err != nil {
		t.Fatal(err)
	}
	var msgs []outbox.Message
	_ = cur.All(context.Background(), &msgs)
	out := make([]cloudevent.Event, len(msgs))
	for i, m := range msgs {
		_ = json.Unmarshal(m.Value, &out[i])
	}
	return out
}

func TestKeys(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	future := time.Now().Add(time.Hour)
	k, raw, err := e.Keys.Create(ctx, principal.OwnerUser, "u1", apikeys.Input{
		Name: " imprimante ", AllowedCIDRs: []string{"10.1.2.3/8"}, ExpiresAt: &future,
		Grants: []model.Grant{{Permission: "inventory.item.read", Resource: "atl:inventory:paris:item/*"}},
	})
	if err != nil || k.Name != "imprimante" || k.AllowedCIDRs[0] != "10.0.0.0/8" || !strings.HasPrefix(raw, "atl_"+k.Prefix+"_") || len(raw) < 45 {
		t.Fatalf("create: %+v %q %v", k, raw, err)
	}
	got, err := e.Keys.Authenticate(ctx, raw)
	if err != nil || got.ID != k.ID {
		t.Fatalf("authenticate: %v", err)
	}
	if stored, _, _ := e.Store.Key(ctx, k.ID); stored.LastUsedAt == nil || stored.Hash == "" || strings.Contains(stored.Hash, raw) {
		t.Fatalf("stored key: %+v", stored)
	}
	for _, bad := range []string{"", "atl_x_y", raw + "x", "atl_zzzzzzzz_" + strings.Repeat("a", 40), strings.Replace(raw, "atl_", "abc_", 1)} {
		if _, err := e.Keys.Authenticate(ctx, bad); !errors.Is(err, apikeys.ErrInvalid) {
			t.Errorf("bad key %q accepted: %v", bad, err)
		}
	}

	rot, raw2, err := e.Keys.Rotate(ctx, k.ID)
	if err != nil || rot.Prefix == k.Prefix || raw2 == raw {
		t.Fatalf("rotate: %v", err)
	}
	if _, err := e.Keys.Authenticate(ctx, raw); !errors.Is(err, apikeys.ErrInvalid) {
		t.Fatal("old secret still valid after rotation")
	}
	if _, err := e.Keys.Authenticate(ctx, raw2); err != nil {
		t.Fatal(err)
	}
	if err := e.Keys.Revoke(ctx, k.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.Keys.Revoke(ctx, k.ID); err != nil {
		t.Fatal("revoking twice is a no-op")
	}
	if _, err := e.Keys.Authenticate(ctx, raw2); !errors.Is(err, apikeys.ErrInvalid) {
		t.Fatal("revoked key accepted")
	}
	if _, _, err := e.Keys.Rotate(ctx, k.ID); status(err) != http.StatusConflict {
		t.Fatalf("rotate revoked: %v", err)
	}
	if _, err := e.Keys.Get(ctx, "missing"); status(err) != http.StatusNotFound {
		t.Fatalf("missing: %v", err)
	}
	if _, _, err := e.Keys.Rotate(ctx, "missing"); status(err) != http.StatusNotFound {
		t.Fatalf("rotate missing: %v", err)
	}

	// Gateway contract: every key event carries data.key_id and the key ID as subject.
	evs := keyEvents(t, e)
	if len(evs) != 3 {
		t.Fatalf("events: %d", len(evs))
	}
	for _, ev := range evs {
		var d struct {
			KeyID string `json:"key_id"`
			Hash  string `json:"hash"`
		}
		_ = ev.Decode(&d)
		if ev.Subject != k.ID || d.KeyID != k.ID || d.Hash != "" || !strings.HasPrefix(ev.Type, "authz.apikey.") {
			t.Errorf("event %s: subject %s data %+v", ev.Type, ev.Subject, d)
		}
	}
}

// TestSuspendedOwner covers the soft-delete delay of a member.
func TestSuspendedOwner(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	grants := []model.Grant{{Permission: "inventory.item.read", Resource: "atl:inventory:*:item/*"}}
	role, err := e.Roles.Create(ctx, roles.Input{Name: "Lab", Grants: grants}, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Roles.Assign(ctx, role.ID, []roles.Subject{{Kind: model.SubjectUser, ID: "u1"}}, model.SourceManual); err != nil {
		t.Fatal(err)
	}
	k, raw, _ := e.Keys.Create(ctx, principal.OwnerUser, "u1", apikeys.Input{Name: "mine", Grants: grants})
	revoked, rawRevoked, _ := e.Keys.Create(ctx, principal.OwnerUser, "u1", apikeys.Input{Name: "revoked"})
	_, rawOther, _ := e.Keys.Create(ctx, principal.OwnerUser, "u2", apikeys.Input{Name: "other"})
	_, rawProject, _ := e.Keys.Create(ctx, principal.OwnerProject, "u1", apikeys.Input{Name: "project"})
	if err := e.Keys.Revoke(ctx, revoked.ID); err != nil {
		t.Fatal(err)
	}
	works := func(raw string) bool {
		t.Helper()
		_, err := e.Keys.Authenticate(ctx, raw)
		if err != nil && !errors.Is(err, apikeys.ErrInvalid) {
			t.Fatal(err)
		}
		return err == nil
	}
	allowed := func() bool {
		t.Helper()
		// The gateway may still hold the key in its cache: decisions must refuse it too.
		r, err := e.Authz.Decide(ctx, principal.Principal{ID: k.ID, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerUser, OwnerID: "u1"},
			"inventory.item.read", "atl:inventory:paris:item/i1", nil)
		if err != nil {
			t.Fatal(err)
		}
		return r == authzv1.Reason_REASON_ALLOWED
	}
	if !works(raw) || !allowed() {
		t.Fatal("key refused before the deletion")
	}
	for range 2 { // events may be delivered twice
		if err := e.Keys.SuspendUser(ctx, "u1"); err != nil {
			t.Fatal(err)
		}
	}
	_, rawLate, err := e.Keys.Create(ctx, principal.OwnerUser, "u1", apikeys.Input{Name: "late"})
	if err != nil {
		t.Fatal(err)
	}
	if works(raw) || allowed() || works(rawLate) {
		t.Fatal("key of a deleted member accepted")
	}
	if !works(rawOther) || !works(rawProject) {
		t.Fatal("suspension reached the key of another owner")
	}
	if err := e.Keys.ResumeUser(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	if !works(raw) || !allowed() {
		t.Fatal("key refused after the restoration")
	}
	if works(rawRevoked) {
		t.Fatal("restoration revived a revoked key")
	}
}

func TestValidation(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	past := time.Now().Add(-time.Hour)
	for _, c := range []struct {
		kind principal.OwnerKind
		id   string
		in   apikeys.Input
	}{
		{principal.OwnerUser, "u1", apikeys.Input{Name: " "}},
		{"robot", "u1", apikeys.Input{Name: "x"}},
		{principal.OwnerUser, "bad id", apikeys.Input{Name: "x"}},
		{principal.OwnerUser, "u1", apikeys.Input{Name: "x", AllowedCIDRs: []string{"nope"}}},
		{principal.OwnerUser, "u1", apikeys.Input{Name: "x", ExpiresAt: &past}},
		{principal.OwnerProject, "p1", apikeys.Input{Name: "x", Grants: []model.Grant{{Permission: "inventory.item.read", Resource: "atl:inventory:*:item/*"}}}},
	} {
		if _, _, err := e.Keys.Create(ctx, c.kind, c.id, c.in); status(err) != http.StatusUnprocessableEntity {
			t.Errorf("invalid %+v accepted: %v", c, err)
		}
	}
	ok, _, err := e.Keys.Create(ctx, principal.OwnerProject, "p1", apikeys.Input{Name: "ci",
		Grants: []model.Grant{{Permission: "inventory.item.read", Resource: "atl:projects:*:project/p1/*"}}})
	if err != nil {
		t.Fatal(err)
	}
	_, _, _ = e.Keys.Create(ctx, principal.OwnerUser, "u1", apikeys.Input{Name: "a"})
	_, _, _ = e.Keys.Create(ctx, principal.OwnerUser, "u1", apikeys.Input{Name: "b"})
	page, err := e.Keys.List(ctx, store.KeyFilter{OwnerKind: principal.OwnerUser, OwnerID: "u1"}, "", 10)
	if err != nil || len(page) != 2 {
		t.Fatalf("list: %d %v", len(page), err)
	}
	if err := e.Keys.RevokeOwner(ctx, principal.OwnerUser, "u1"); err != nil {
		t.Fatal(err)
	}
	if active, _ := e.Store.FindKeys(ctx, store.KeyFilter{Active: true}); len(active) != 1 || active[0].ID != ok.ID {
		t.Fatalf("revoke owner: %+v", active)
	}
}

// TestSuspensionEvents: the gateway caches keys, so it must hear of every key of the member.
func TestSuspensionEvents(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	key := func(owner principal.OwnerKind, id string) string {
		k, _, err := e.Keys.Create(ctx, owner, id, apikeys.Input{Name: "k"})
		if err != nil {
			t.Fatal(err)
		}
		return k.ID
	}
	a, b, gone := key(principal.OwnerUser, "u1"), key(principal.OwnerUser, "u1"), key(principal.OwnerUser, "u1")
	key(principal.OwnerUser, "u2")
	key(principal.OwnerProject, "u1")
	if err := e.Keys.Revoke(ctx, gone); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(e.Keys.SuspendUser(ctx, "u1"), e.Keys.ResumeUser(ctx, "u1")); err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, ev := range keyEvents(t, e) {
		var d struct {
			KeyID string `json:"key_id"`
		}
		_ = json.Unmarshal(ev.Data, &d)
		if d.KeyID != ev.Subject {
			t.Errorf("event %+v", ev)
		}
		got[ev.Type] = append(got[ev.Type], ev.Subject)
	}
	for _, typ := range []string{"authz.apikey.suspended", "authz.apikey.resumed"} {
		if ids := got[typ]; len(ids) != 2 || !slices.Contains(ids, a) || !slices.Contains(ids, b) {
			t.Errorf("%s: %v", typ, ids)
		}
	}
}
