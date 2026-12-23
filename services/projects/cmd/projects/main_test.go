package main

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/service/servicetest"
)

func TestRun(t *testing.T) {
	servicetest.Run(t, run, "projects-provision", "projects-purge", "projects-production-import")
}

func TestRunRejectsBadSettings(t *testing.T) {
	servicetest.Rejects(t, run, map[string]map[string]string{
		"signing key":     {"PRINCIPAL_SIGNING_KEY": "bad"},
		"purge delay":     {"PROJECTS_PURGE_DELAY": "-1h"},
		"import interval": {"PROJECTS_IMPORT_INTERVAL": "0s"},
	})
}
