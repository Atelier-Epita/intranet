package history_test

import (
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

func TestSources(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As("admin")
	res, _ := e.Members.Create(ctx, member.Input{FirstName: "Hist", LastName: "Oire"})
	id := res.Member.ID
	sites := []string{"paris"}
	_, _ = e.Members.Update(ctx, id, member.Patch{SiteIDs: &sites, Poles: &[]string{"tech"}})
	_, _ = e.Membership.CreateMandate(ctx, id, membership.MandateInput{Position: "Secrétaire", StartsOn: "2026-09-01"})
	tt, _ := e.Trainings.CreateType(ctx, training.TypeInput{Name: "Laser"})
	v, _ := e.Trainings.Validate(ctx, id, tt.ID, time.Time{})
	_ = e.Trainings.Revoke(ctx, id, v.ID)
	_, _ = e.Members.Delete(ctx, id)
	_, _ = e.Members.Restore(ctx, id)
	_, _ = e.Members.Erase(ctx, id, true)
	es, err := e.History.History(ctx, id, nil, 100)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, x := range es {
		kinds[x.Kind] = true
	}
	for _, k := range []string{"member_created", "profile_updated", "mandate", "training_validated", "training_revoked",
		"member_deleted", "member_restored", "member_erased", "membership_term"} {
		if !kinds[k] {
			t.Fatalf("missing %s in %v", k, kinds)
		}
	}
}
