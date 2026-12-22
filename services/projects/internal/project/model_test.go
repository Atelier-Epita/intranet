package project

import (
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

func TestTransitions(t *testing.T) {
	for _, c := range []struct {
		from, to string
		ok       bool
	}{
		{StatusDraft, StatusQuote, true}, {StatusDraft, StatusOngoing, true}, {StatusQuote, StatusDraft, true},
		{StatusOngoing, StatusDelivered, true}, {StatusDelivered, StatusClosed, true}, {StatusInvoiced, StatusClosed, true},
		{StatusInvoiced, StatusCancelled, true}, {StatusDraft, StatusClosed, false}, {StatusClosed, StatusCancelled, false},
		{StatusCancelled, StatusDraft, false}, {StatusOngoing, StatusDraft, false},
	} {
		if CanTransition(c.from, c.to) != c.ok {
			t.Errorf("%s → %s: want %v", c.from, c.to, c.ok)
		}
	}
	for _, s := range []string{StatusDraft, StatusClosed, StatusCancelled} {
		if !ValidStatus(s) {
			t.Errorf("%s invalid", s)
		}
	}
	if ValidStatus("termine") {
		t.Error("unknown status accepted")
	}
}

func TestValidate(t *testing.T) {
	p := Project{Name: "  Robe de soirée ", SiteID: "paris", Tags: []string{" Couture", "couture", "Mode"}}
	if err := validate(&p); err != nil {
		t.Fatal(err)
	}
	if p.Name != "Robe de soirée" || !slices.Equal(p.Tags, []string{"couture", "mode"}) || !slices.Contains(p.SearchTerms, "soiree") {
		t.Fatalf("normalised %+v", p)
	}
	bad := Project{Name: " ", SiteID: "Paris!", CustomerID: "x", Description: strings.Repeat("a", MaxDescription+1),
		Tags: []string{strings.Repeat("t", MaxTag+1)}}
	err := validate(&bad)
	if f := problem.From(err).Fields; len(f) != 5 {
		t.Fatalf("fields %v", f)
	}
	many := Project{Name: "x", SiteID: "paris"}
	for i := range MaxTags + 1 {
		many.Tags = append(many.Tags, strings.Repeat("a", i+1))
	}
	if validate(&many) == nil {
		t.Fatal("too many tags accepted")
	}
}

func TestHelpers(t *testing.T) {
	p := Project{ID: "01JAAAAAAAAAAAAAAAAAAAAAAA", SiteID: "paris", OwnerID: "u1", MemberIDs: []string{"u1", "u2"}}
	if p.ARN().String() != "atl:projects:paris:project/01JAAAAAAAAAAAAAAAAAAAAAAA" ||
		p.GrantPattern() != p.ARN().String()+"/*" ||
		p.SubARN("need", "N1").String() != p.ARN().String()+"/need/N1" ||
		p.Parents()[0].String() != "atl:settings:paris:site/paris" {
		t.Fatal("arns")
	}
	if !p.IsOwner("u1") || p.IsOwner("") || !p.IsMember("u2") || p.IsMember("u3") {
		t.Fatal("membership helpers")
	}
	p.OwnerErased = true
	if p.IsOwner("u1") {
		t.Fatal("erased owner")
	}
	if backoff(1) != retryBase || backoff(2) != 2*retryBase || backoff(50) != retryMax {
		t.Fatal("backoff")
	}
	for want, err := range map[string]error{
		"authz_forbidden": svcclient.ErrForbidden, "authz_not_found": svcclient.ErrNotFound, "unavailable": problem.Unavailable("down"),
	} {
		if got := failure(err); got != want {
			t.Errorf("failure %q, want %q", got, want)
		}
	}
	if len(ManagerPermissions()) < len(ParticipantPermissions) || !slices.Contains(ManagerPermissions(), "projects.project.manage_roles") {
		t.Fatal("manager permissions")
	}
}
