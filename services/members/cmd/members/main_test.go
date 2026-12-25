package main

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/service/servicetest"
)

func TestRun(t *testing.T) {
	servicetest.Run(t, run, "members-purge", "members-renewal", "members-provisioning-expiry", "members-event-scrub", "members-rewrap")
}

// TestRunRejectsBadSettings: a broken account provider must stop the start, not fall back on the fake one.
func TestRunRejectsBadSettings(t *testing.T) {
	servicetest.Rejects(t, run, map[string]map[string]string{
		"kek":              {"CRYPTO_KEK": "bad"},
		"term month":       {"MEMBERSHIP_TERM_START_MONTH": "13"},
		"provisioning TTL": {"MEMBER_PROVISIONING_TTL": "0s"},
		"google key":       {"GOOGLE_SA_JSON_FILE": "missing.json", "GOOGLE_ADMIN_SUBJECT": "admin@test.example"},
	})
}
