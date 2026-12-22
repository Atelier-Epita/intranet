package authorizer

import (
	"context"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// TestLookupForgedKeySite: a key granted on project p9 (strasbourg) as if it were in paris gains nothing
// from the rights of its owner on paris.
func TestLookupForgedKeySite(t *testing.T) {
	d, _, a := fixture()
	key := principal.Principal{ID: "k1", Kind: principal.KindAPIKey}
	d.assign["k1"] = nil
	lookup := func(project string) (bool, error) {
		d.keys["k1"] = model.APIKey{ID: "k1", OwnerKind: principal.OwnerUser, OwnerID: "u1",
			Grants: []model.Grant{grant("inventory.item.update", "atl:projects:paris:project/"+project+"/*")}}
		s, err := a.Lookup(context.Background(), key, "inventory.item.update")
		_, ok := s.Projects[project]
		return ok, err
	}
	for project, want := range map[string]bool{"p1": true, "p9": false, "unknown": false} {
		if got, err := lookup(project); err != nil || got != want {
			t.Errorf("%s: %v %v, want %v", project, got, err, want)
		}
	}
	d.serr = errors.New("down")
	if _, err := lookup("p1"); err == nil {
		t.Fatal("site error ignored")
	}
}

// TestProjectSiteOutage: a decision that depends on an unreadable site is an error, not a refusal.
func TestProjectSiteOutage(t *testing.T) {
	d, _, a := fixture()
	d.serr = errors.New("down")
	ctx, user := context.Background(), principal.Principal{ID: "u1", Kind: principal.KindUser}
	parents := []string{"atl:projects:paris:project/p1"}
	if _, err := a.Decide(ctx, user, "inventory.item.update", "atl:inventory:paris:item/i1", parents); err == nil {
		t.Error("decide")
	}
	if _, err := a.Decide(ctx, user, "inventory.item.update", "atl:inventory:paris:item/i1", nil); err != nil {
		t.Errorf("without project: %v", err)
	}
	if _, err := a.Subjects(ctx, "inventory.issue.handle", "atl:inventory:paris:issue/i1", parents); err == nil {
		t.Error("subjects")
	}
}
