package device_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

func status(err error) int { return problem.From(err).Status }

func ptr[T any](v T) *T { return &v }

func TestRegister(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Manager)
	for _, in := range []device.Input{
		{Kind: "robot", Name: "x", SiteID: "paris"},
		{Kind: model.KindCutter, Name: " ", SiteID: "paris"},
		{Kind: model.KindCutter, Name: "x", SiteID: "Paris!"},
		{Kind: model.KindCutter, Name: "x", SiteID: "paris", LocationID: "nope"},
		{Kind: model.KindCutter, Name: "x", SiteID: "paris", Model: strings.Repeat("m", 101)},
	} {
		if _, _, err := e.Devices.Register(ctx, in); status(err) != 422 {
			t.Fatalf("%+v accepted: %v", in, err)
		}
	}
	d, key, err := e.Devices.Register(ctx, device.Input{Kind: model.KindLabelPrinter, Name: " Brother ", SiteID: "paris", Model: "QL-820"})
	if err != nil || key == "" || d.Name != "Brother" || d.Status != model.StatusOffline || d.KeyPrefix == "" || d.Version != 1 {
		t.Fatalf("register: %+v %q %v", d, key, err)
	}
	if e.Keys.Active(d.ID) != 1 || len(e.Published(t, "devices.device.v1", model.EventDeviceRegistered)) != 1 ||
		len(e.Audits(t, "devices.device.create")) != 1 {
		t.Fatal("key, event or audit missing")
	}
	e.Keys.Err = errors.New("authz down")
	if _, _, err := e.Devices.Register(ctx, device.Input{Kind: model.KindCutter, Name: "x", SiteID: "paris"}); err == nil {
		t.Fatal("registered without a key")
	}
}

func TestUpdateRotateDelete(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Manager)
	d := e.Register(t, model.KindCutter, "paris")
	if _, err := e.Devices.Update(ctx, d, device.Patch{Version: ptr(int64(9))}); status(err) != 409 {
		t.Fatalf("stale version: %v", err)
	}
	if _, err := e.Devices.Update(ctx, d, device.Patch{Name: ptr("")}); status(err) != 422 {
		t.Fatalf("empty name: %v", err)
	}
	loc := "01J0000000000000000000000A"
	d, err := e.Devices.Update(ctx, d, device.Patch{Name: ptr("Cricut Maker"), Model: ptr("Maker 3"), LocationID: &loc, Version: ptr(int64(1))})
	if err != nil || d.Name != "Cricut Maker" || d.LocationID != loc || d.Version != 2 {
		t.Fatalf("update: %+v %v", d, err)
	}
	d, err = e.Devices.Update(ctx, d, device.Patch{Disabled: ptr(true)})
	if err != nil || d.Status != model.StatusDisabled {
		t.Fatalf("disable: %+v %v", d, err)
	}
	if _, err := e.Devices.Heartbeat(ctx, d, device.Heartbeat{}); status(err) != 403 {
		t.Fatalf("disabled heartbeat: %v", err)
	}
	if d, err = e.Devices.Update(ctx, d, device.Patch{Disabled: ptr(false)}); err != nil || d.Status != model.StatusOffline {
		t.Fatalf("enable: %+v %v", d, err)
	}
	if len(e.Published(t, "devices.device.v1", model.EventDeviceStatusChanged)) != 2 {
		t.Fatal("status events")
	}

	prefix := d.KeyPrefix
	d, key, err := e.Devices.Rotate(ctx, d)
	if err != nil || key == "" || d.KeyPrefix == prefix {
		t.Fatalf("rotate: %+v %v", d, err)
	}
	_ = e.Keys.RevokeAll(ctx, d.ID)
	if d, key, err = e.Devices.Rotate(ctx, d); err != nil || key == "" || e.Keys.Active(d.ID) != 1 {
		t.Fatalf("rotate a revoked key: %v", err)
	}
	e.Keys.RotateErr = problem.Unavailable("down")
	if _, _, err := e.Devices.Rotate(ctx, d); status(err) != 503 {
		t.Fatalf("rotate failure: %v", err)
	}
	e.Keys.RotateErr = clients.ErrRejected
	if _, _, err := e.Devices.Rotate(ctx, d); err != nil {
		t.Fatalf("rotate an inactive key: %v", err)
	}

	d = e.Reload(t, d.ID)
	if err := e.Devices.Delete(ctx, d); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Devices.Load(ctx, d.ID); status(err) != 404 || e.Keys.Active(d.ID) != 0 {
		t.Fatalf("deleted device still loaded: %v", err)
	}
	if _, err := e.Devices.Load(ctx, "bad"); status(err) != 404 {
		t.Fatal("bad id")
	}
	other := e.Register(t, model.KindOther, "paris")
	e.Keys.Err = errors.New("down")
	if err := e.Devices.Delete(ctx, other); err == nil {
		t.Fatal("deleted without revoking")
	}
}

func TestMoonrakerSettings(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Manager)
	if _, err := e.Devices.SetMoonraker(ctx, e.Register(t, model.KindCutter, "paris"), device.MoonrakerInput{URL: "http://x"}); status(err) != 409 {
		t.Fatalf("cutter: %v", err)
	}
	d := e.Register(t, model.KindPrinter3D, "paris")
	for _, in := range []device.MoonrakerInput{
		{URL: "ftp://x"}, {URL: "http://user:pw@x"}, {URL: "http://x", GramsPerMeter: -1},
		{URL: "http://x", FilamentItemID: "nope"}, {URL: "http://x", APIKey: ptr(strings.Repeat("k", 201))},
	} {
		if _, err := e.Devices.SetMoonraker(ctx, d, in); status(err) != 422 {
			t.Fatalf("%+v accepted: %v", in, err)
		}
	}
	d, err := e.Devices.SetMoonraker(ctx, d, device.MoonrakerInput{URL: " http://voron.local:7125/ ", Enabled: true, APIKey: ptr("secret")})
	if err != nil || d.Moonraker.URL != "http://voron.local:7125" || !strings.HasPrefix(d.Moonraker.APIKey, "v1:") || !d.View().Moonraker.HasAPIKey {
		t.Fatalf("set: %+v %v", d.Moonraker, err)
	}
	if k, err := e.Devices.MoonrakerKey(ctx, d); err != nil || k != "secret" {
		t.Fatalf("key %q %v", k, err)
	}
	d, _ = e.Devices.SetMoonraker(ctx, d, device.MoonrakerInput{URL: "http://voron.local", Enabled: true})
	if k, _ := e.Devices.MoonrakerKey(ctx, d); k != "secret" {
		t.Fatal("key not kept")
	}
	d, _ = e.Devices.SetMoonraker(ctx, d, device.MoonrakerInput{URL: "http://voron.local", Enabled: true, APIKey: ptr("")})
	if k, _ := e.Devices.MoonrakerKey(ctx, d); k != "" || d.View().Moonraker.HasAPIKey {
		t.Fatal("key not cleared")
	}
	if ms, err := e.Devices.Moonrakers(ctx); err != nil || len(ms) != 1 {
		t.Fatalf("moonrakers: %d %v", len(ms), err)
	}
}

func TestPresence(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	d := e.Register(t, model.KindRaspberryPi, "paris")
	for _, h := range []device.Heartbeat{{Status: "sleeping"}, {Metadata: map[string]string{"Bad Key": "x"}}} {
		if _, err := e.Devices.Heartbeat(ctx, d, h); status(err) != 422 {
			t.Fatalf("%+v accepted: %v", h, err)
		}
	}
	d, err := e.Devices.Heartbeat(ctx, d, device.Heartbeat{Metadata: map[string]string{"agent_version": "1.0"}})
	if err != nil || d.Status != model.StatusOnline || d.LastSeenAt == nil {
		t.Fatalf("heartbeat: %+v %v", d, err)
	}
	if d, err = e.Devices.Heartbeat(ctx, d, device.Heartbeat{}); err != nil {
		t.Fatal(err)
	}
	if got := e.Reload(t, d.ID); got.Metadata["agent_version"] != "1.0" || got.Status != model.StatusOnline {
		t.Fatalf("stored %+v", got)
	}
	if n := len(e.Published(t, "devices.device.v1", model.EventDeviceStatusChanged)); n != 1 {
		t.Fatalf("status events: %d", n)
	}
	if n, err := e.Devices.MarkOffline(ctx); n != 0 || err != nil {
		t.Fatalf("fresh device marked offline: %d %v", n, err)
	}
	e.Clock.Advance(3 * time.Minute)
	if n, err := e.Devices.MarkOffline(ctx); n != 1 || err != nil || e.Reload(t, d.ID).Status != model.StatusOffline {
		t.Fatalf("offline: %d %v", n, err)
	}

	p := e.Register(t, model.KindPrinter3D, "paris")
	if err := e.Devices.Polled(ctx, p, nil, "unreachable"); err != nil || e.Reload(t, p.ID).Moonraker == nil {
		t.Fatalf("poll failure: %v", err)
	}
	if err := e.Devices.Polled(ctx, p, &model.PrinterState{State: "error"}, ""); err != nil {
		t.Fatal(err)
	}
	if got := e.Reload(t, p.ID); got.Status != model.StatusError || got.Printer.State != "error" || got.Moonraker.LastError != "" {
		t.Fatalf("polled %+v", got)
	}
}

func TestList(t *testing.T) {
	e := testenv.New(t)
	ctx := context.Background()
	a := e.Register(t, model.KindCutter, "paris")
	b := e.Register(t, model.KindPrinter3D, "lyon")
	e.Register(t, model.KindCutter, "lyon")
	for _, c := range []struct {
		f    device.Filter
		want int
	}{
		{device.Filter{All: true}, 3},
		{device.Filter{Sites: []string{"paris"}}, 1},
		{device.Filter{IDs: []string{b.ID}}, 1},
		{device.Filter{}, 0},
		{device.Filter{All: true, Kind: model.KindCutter}, 2},
		{device.Filter{All: true, Site: "lyon", Status: model.StatusOffline}, 2},
	} {
		ds, err := e.Devices.List(ctx, c.f, "", 10)
		if err != nil || len(ds) != c.want {
			t.Fatalf("%+v: %d %v", c.f, len(ds), err)
		}
	}
	if ds, _ := e.Devices.List(ctx, device.Filter{All: true}, a.ID, 10); len(ds) != 2 {
		t.Fatal("cursor")
	}
}
