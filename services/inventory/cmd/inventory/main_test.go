package main

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/service/servicetest"
)

func TestRun(t *testing.T) {
	servicetest.Run(t, run, "inventory-purge", "inventory-maintenance")
}
