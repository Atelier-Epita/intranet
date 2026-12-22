package membership_test

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

func code(err error) string {
	if err == nil {
		return ""
	}
	return problem.From(err).Code
}

func TestSchoolYear(t *testing.T) {
	y, start, end := membership.SchoolYear(time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC), time.September)
	if y != 2025 || start.Month() != time.September || end.Year() != 2026 {
		t.Fatal(y, start, end)
	}
	if y, _, _ := membership.SchoolYear(time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC), time.September); y != 2026 {
		t.Fatal(y)
	}
	if y, _, _ := membership.SchoolYear(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.January); y != 2026 {
		t.Fatal(y)
	}
}

func TestStatuses(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As("admin")
	ms := e.Membership
	if err := ms.Seed(context.Background()); err != nil {
		t.Fatalf("seed twice: %v", err)
	}
	list, err := ms.ListStatuses(ctx, "", 50)
	if err != nil || len(list) != len(membership.Seeds) {
		t.Fatalf("seeded: %v %d", err, len(list))
	}
	st, err := ms.CreateStatus(ctx, membership.StatusInput{Key: "invite", Label: "Invité"})
	if err != nil || st.ID == "" {
		t.Fatal(err)
	}
	if _, err := ms.CreateStatus(ctx, membership.StatusInput{Key: "invite", Label: "x"}); code(err) != "status_exists" {
		t.Fatalf("dup: %v", err)
	}
	if _, err := ms.CreateStatus(ctx, membership.StatusInput{Key: "Bad Key", Label: "x"}); code(err) != "validation_failed" {
		t.Fatalf("key: %v", err)
	}
	label, renew, pos, en := "Invité·e", true, 9, "Guest"
	up, err := ms.UpdateStatus(ctx, st.ID, membership.StatusPatch{Label: &label, AutoRenew: &renew, Position: &pos, LabelEn: &en})
	if err != nil || up.Label != label || !up.AutoRenew || up.Position != 9 || up.LabelEn != en {
		t.Fatalf("update: %v %+v", err, up)
	}
	if _, err := ms.UpdateStatus(ctx, "nope", membership.StatusPatch{}); code(err) != "status_not_found" {
		t.Fatalf("missing: %v", err)
	}
	if _, err := e.Members.Create(ctx, member.Input{FirstName: "a", LastName: "b", Status: "invite"}); err != nil {
		t.Fatal(err)
	}
	if err := ms.DeleteStatus(ctx, st.ID); code(err) != "status_in_use" {
		t.Fatalf("in use: %v", err)
	}
	other, _ := ms.CreateStatus(ctx, membership.StatusInput{Key: "temp", Label: "Temp"})
	if err := ms.DeleteStatus(ctx, other.ID); err != nil {
		t.Fatal(err)
	}
	if err := ms.DeleteStatus(ctx, other.ID); code(err) != "status_not_found" {
		t.Fatalf("deleted: %v", err)
	}
}

func TestRenewal(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As("admin")
	active, _ := e.Members.Create(ctx, member.Input{FirstName: "a", LastName: "b"})
	alumni, _ := e.Members.Create(ctx, member.Input{FirstName: "c", LastName: "d", Status: "alumni"})
	gone, _ := e.Members.Create(ctx, member.Input{FirstName: "e", LastName: "f"})
	_, _ = e.Members.Delete(ctx, gone.Member.ID)
	if n, err := e.Membership.Renew(context.Background()); n != 0 || err != nil {
		t.Fatalf("same year: %d %v", n, err)
	}
	e.Clock.Set(e.Clock.Now().AddDate(1, 0, 0))
	if n, err := e.Membership.Renew(context.Background()); n != 1 || err != nil {
		t.Fatalf("renew: %d %v", n, err)
	}
	if n, _ := e.Membership.Renew(context.Background()); n != 0 {
		t.Fatal("renewal must be idempotent")
	}
	terms, _ := e.Membership.ListTerms(ctx, active.Member.ID, "", 10)
	if len(terms) != 2 || terms[1].Year != 2027 || terms[1].Source != "renewal" {
		t.Fatalf("terms: %+v", terms)
	}
	if terms, _ := e.Membership.ListTerms(ctx, alumni.Member.ID, "", 10); len(terms) != 1 {
		t.Fatal("alumni renewed")
	}
	if err := e.Membership.EnsureCurrentTerm(ctx, active.Member.ID, "active"); err != nil {
		t.Fatal(err)
	}
}

func TestMandates(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As("admin")
	ms := e.Membership
	m, err := ms.CreateMandate(ctx, "m1", membership.MandateInput{Position: "Président", StartsOn: "2025-09-01"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ms.CreateMandate(ctx, "m1", membership.MandateInput{Position: "x", StartsOn: "2025-09-01", EndsOn: "2025-01-01"}); code(err) != "validation_failed" {
		t.Fatalf("dates: %v", err)
	}
	up, err := ms.UpdateMandate(ctx, "m1", m.ID, membership.MandateInput{Position: "Trésorier", StartsOn: "2025-09-01", EndsOn: "2026-08-31"})
	if err != nil || up.Position != "Trésorier" || up.EndsOn != "2026-08-31" {
		t.Fatalf("update: %v", err)
	}
	if _, err := ms.UpdateMandate(ctx, "m2", m.ID, membership.MandateInput{Position: "x", StartsOn: "2025-09-01"}); code(err) != "mandate_not_found" {
		t.Fatalf("other member: %v", err)
	}
	if _, err := ms.UpdateMandate(ctx, "m1", m.ID, membership.MandateInput{Position: "x", StartsOn: "2025-09-01", EndsOn: "2000-01-01"}); code(err) != "validation_failed" {
		t.Fatalf("update dates: %v", err)
	}
	if list, _ := ms.ListMandates(ctx, "m1", "", 10); len(list) != 1 {
		t.Fatal("list")
	}
	if err := ms.DeleteMandate(ctx, "m1", m.ID); err != nil {
		t.Fatal(err)
	}
	if err := ms.DeleteMandate(ctx, "m1", m.ID); code(err) != "mandate_not_found" {
		t.Fatalf("deleted: %v", err)
	}
}
