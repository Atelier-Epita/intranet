package api

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

func TestSortedDevices(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(manager, PermRead, all)
	x.env.Register(t, model.KindPrinter3D, "paris")
	x.env.Online(t, model.KindPrinter3D, "lyon")
	x.env.Online(t, model.KindPrinter3D, "paris")
	testkit.CheckSorts(t, x.API, manager, "/v1/devices", device.Sorts)
}
