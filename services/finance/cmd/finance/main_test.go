package main

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/service/servicetest"
)

func TestRun(t *testing.T) {
	servicetest.Run(t, run, "finance-archive", "finance-einvoicing", "finance-quotes", "finance-rewrap")
}

func TestRunRejectsBadSettings(t *testing.T) {
	servicetest.Rejects(t, run, map[string]map[string]string{
		"kek":         {"CRYPTO_KEK": "bad"},
		"signing key": {"PRINCIPAL_SIGNING_KEY": "bad"},
	})
}
