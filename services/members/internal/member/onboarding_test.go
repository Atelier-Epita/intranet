package member_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/provision"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

func TestOnboarding(t *testing.T) {
	e := testenv.New(t)
	id := provision.NewUUID()
	ctx := testenv.As(id)
	m, err := e.Members.EnsureSelf(ctx, id)
	if err != nil || !m.OnboardingRequired {
		t.Fatalf("first login: %v %+v", err, m)
	}
	avatar := "01JAVATAR"
	in := member.Onboarding{FirstName: " Zoé ", LastName: "Roux", PersonalEmail: "zoe@x.org", Phone: "0102030405", AvatarKey: &avatar}
	for name, bad := range map[string]member.Onboarding{
		"no contact": {FirstName: "Zoé", LastName: "Roux"},
		"no name":    {PersonalEmail: in.PersonalEmail, Phone: in.Phone},
		"bad e-mail": {FirstName: "Zoé", LastName: "Roux", PersonalEmail: "nope", Phone: in.Phone},
	} {
		if _, err := e.Members.CompleteOnboarding(ctx, id, bad); code(err) != "validation_failed" {
			t.Fatalf("%s: %v", name, err)
		}
	}
	draft := in
	draft.Draft = true
	v, err := e.Members.CompleteOnboarding(ctx, id, draft)
	if err != nil || !v.OnboardingRequired || v.FirstName != "Zoé" {
		t.Fatalf("draft: %v %+v", err, v)
	}
	v, err = e.Members.CompleteOnboarding(ctx, id, in)
	if err != nil || v.OnboardingRequired || v.DisplayName != "Zoé Roux" || v.AvatarKey != avatar ||
		v.Private == nil || v.Private.Phone != in.Phone {
		t.Fatalf("complete: %v %+v", err, v)
	}
	if _, err := e.Members.CompleteOnboarding(ctx, id, in); code(err) != "onboarding_not_required" {
		t.Fatalf("twice: %v", err)
	}
	if _, err := e.Members.CompleteOnboarding(ctx, "missing", in); code(err) != "member_not_found" {
		t.Fatalf("missing: %v", err)
	}

	nick := "Zozo"
	if _, err := e.Members.Update(ctx, id, member.Patch{DisplayName: &nick}); err != nil {
		t.Fatal(err)
	}
	v, err = e.Members.RequestOnboarding(testenv.As(admin), id)
	if err != nil || !v.OnboardingRequired || v.Private != nil {
		t.Fatalf("request: %v %+v", err, v)
	}
	in.LastName = "Leroux"
	if v, err = e.Members.CompleteOnboarding(ctx, id, in); err != nil || v.LastName != "Leroux" || v.DisplayName != nick {
		t.Fatalf("again: %v %+v", err, v)
	}
}
