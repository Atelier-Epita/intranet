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
		"suspended":   {APIKey{Suspended: true}, false},
		"expires now": {APIKey{ExpiresAt: &now}, false},
	} {
		if got := tc.key.Usable(now); got != tc.want {
			t.Errorf("%s: Usable = %v, want %v", name, got, tc.want)
		}
	}
}
