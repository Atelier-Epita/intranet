package main

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/service/servicetest"
)

func setS3(t *testing.T) {
	t.Helper()
	t.Setenv("S3_ENDPOINT", "http://127.0.0.1:1")
	t.Setenv("S3_ACCESS_KEY", "k")
	t.Setenv("S3_SECRET_KEY", "s")
}

func TestRun(t *testing.T) {
	setS3(t)
	servicetest.Run(t, run, "files-purge")
}

func TestRunRejectsBadSettings(t *testing.T) {
	setS3(t)
	servicetest.Rejects(t, run, map[string]map[string]string{
		"max bytes":  {"FILES_MAX_BYTES": "0"},
		"public key": {"PRINCIPAL_PUBLIC_KEY": "bad"},
	})
}
