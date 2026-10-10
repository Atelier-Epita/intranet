package testenv

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/moonraker"
)

func TestEnv(t *testing.T) {
	e := New(t)
	d := e.Online(t, model.KindRaspberryPi, "paris")
	if e.Reload(t, d.ID).Status != model.StatusOnline || len(e.Published(t, "devices.device.v1", model.EventDeviceRegistered)) != 1 ||
		len(e.Audits(t, "devices.device.create")) != 1 {
		t.Fatal("env")
	}
	e.Clock.Advance(time.Hour)
	if !e.Clock.Now().After(time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC)) {
		t.Fatal("clock")
	}
}

func TestFakes(t *testing.T) {
	ctx := context.Background()
	k := NewKeys()
	key, _ := k.Create(ctx, "d", "x")
	if _, err := k.Rotate(ctx, "other", key.ID); !errors.Is(err, clients.ErrNotFound) {
		t.Fatal("rotate foreign")
	}
	k.Err = errors.New("down")
	if _, err := k.Create(ctx, "d", "x"); err == nil {
		t.Fatal("create err")
	}
	if _, err := k.Rotate(ctx, "d", key.ID); err == nil {
		t.Fatal("rotate err")
	}
	if err := k.RevokeAll(ctx, "d"); err == nil {
		t.Fatal("revoke err")
	}

	inv := NewInventory()
	inv.MoveErr, inv.Once = errors.New("once"), true
	if inv.Move(ctx, "i", clients.Movement{}, false) == nil || inv.Move(ctx, "i", clients.Movement{}, false) != nil {
		t.Fatal("once")
	}
	if _, err := inv.LabelSVG(ctx, "i", ""); err == nil {
		t.Fatal("label of a missing item")
	}

	a := NewAuthz()
	target := arn.New("devices", "paris", "device", "d")
	if err := a.Check(As(Member), "p", target); err == nil {
		t.Fatal("no grant")
	}
	if err := a.Check(context.Background(), "p", target); err == nil {
		t.Fatal("anonymous")
	}
	a.Grant("*", "p", authzclient.Scope{IDs: []string{"d"}})
	if err := a.Check(As(Member), "p", target); err != nil {
		t.Fatal(err)
	}
	a.Fail = true
	if _, err := a.Lookup(As(Member), "p"); err == nil || a.Check(As(Member), "p", target) == nil {
		t.Fatal("fail")
	}

	m := NewMoonraker(t)
	m.Set("standby", moonraker.Job{JobID: "1"})
	for path, want := range map[string]int{"/nope": 404, "/server/history/job?uid=2": 404} {
		res, err := http.Get(m.URL + path)
		if err != nil || res.StatusCode != want {
			t.Fatalf("%s: %v", path, err)
		}
		_ = res.Body.Close()
	}
	if m.Count("/nope") != 1 {
		t.Fatal("count")
	}
}
