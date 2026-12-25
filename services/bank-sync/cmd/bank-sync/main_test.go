package main

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/service/servicetest"
)

func TestRun(t *testing.T) {
	servicetest.Run(t, run, "bank-sync-consents", "bank-sync-rewrap", "bank-sync-run")
}

func TestRunRejectsBadSettings(t *testing.T) {
	servicetest.Rejects(t, run, map[string]map[string]string{
		"kek":      {"CRYPTO_KEK": "bad"},
		"provider": {"BANK_PROVIDERS": "enablebanking", "ENABLEBANKING_APP_ID": "app", "ENABLEBANKING_PRIVATE_KEY": "bad"},
	})
}
