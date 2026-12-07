package model

import (
	"testing"
	"time"
)

func TestSubjectKindValid(t *testing.T) {
	for k, want := range map[SubjectKind]bool{SubjectUser: true, SubjectAPIKey: true, "group": false, "": false} {
		if got := k.Valid(); got != want {
			t.Errorf("%q.Valid() = %v, want %v", k, got, want)
		}
	}
}

func TestARNs(t *testing.T) {
	for _, tc := range []struct{ got, want string }{
		{Role{ID: "r1"}.ARN().String(), "atl:authz:*:role/r1"},
		{AssignmentARN("a1").String(), "atl:authz:*:assignment/a1"},
		{FactorARN("f1").String(), "atl:authz:*:mfa/f1"},
		{APIKeyARN("k1").String(), "atl:authz:*:apikey/k1"},
		{SiteARN("s1").String(), "atl:settings:s1:site/s1"},
		{ProjectARN("*", "p1").String(), "atl:projects:*:project/p1"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q, want %q", tc.got, tc.want)
		}
	}
}

func TestAPIKeyUsable(t *testing.T) {
	now := time.Now()
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	for name, tc := range map[string]struct {
		key  APIKey
		want bool
	}{
		"active":      {APIKey{}, true},
		"not expired": {APIKey{ExpiresAt: &future}, true},
		"expired":     {APIKey{ExpiresAt: &past}, false},
		"revoked":     {APIKey{RevokedAt: &past}, false},
		"expires now": {APIKey{ExpiresAt: &now}, false},
	} {
		if got := tc.key.Usable(now); got != tc.want {
			t.Errorf("%s: Usable = %v, want %v", name, got, tc.want)
		}
	}
}
