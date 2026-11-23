package testenv

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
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

func TestJobReturnsStoredJob(t *testing.T) {
	e := New(t)
	d := e.Online(t, model.KindRaspberryPi, "paris")
	j, err := e.Jobs.Submit(As(Manager), d, job.SubmitInput{Payload: map[string]any{"cmd": "x"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := e.Job(t, j.ID); got.ID != j.ID || got.DeviceID != d.ID {
		t.Fatalf("Job() = %+v", got)
	}
}

func TestKeysTrackActiveKeys(t *testing.T) {
	ctx := context.Background()
	k := NewKeys()
	key, _ := k.Create(ctx, "d", "x")
	_, _ = k.Create(ctx, "other", "x")
	rotated, err := k.Rotate(ctx, "d", key.ID)
	if err != nil || rotated.ID != key.ID || rotated.Secret == key.Secret {
		t.Fatalf("rotate: %+v %v", rotated, err)
	}
	k.RotateErr = errors.New("rotate down")
	if _, err := k.Rotate(ctx, "d", key.ID); !errors.Is(err, k.RotateErr) {
		t.Fatalf("rotate error: %v", err)
	}
	if err := k.RevokeAll(ctx, "d"); err != nil || k.Active("d") != 0 || k.Active("other") != 1 {
		t.Fatalf("revoke: %v active %d/%d", err, k.Active("d"), k.Active("other"))
	}
}

func TestInventoryItemsAndMovements(t *testing.T) {
	ctx := As(Member)
	inv := NewInventory()
	inv.Add(clients.Item{ID: "i1"})
	if it, err := inv.Item(ctx, "i1"); err != nil || it.ID != "i1" {
		t.Fatalf("item: %+v %v", it, err)
	}
	if _, err := inv.Item(ctx, "i2"); !errors.Is(err, clients.ErrNotFound) {
		t.Fatalf("missing item: %v", err)
	}
	if svg, err := inv.LabelSVG(ctx, "i1", "small"); err != nil || string(svg) != `<svg data-template="small">i1</svg>` {
		t.Fatalf("label: %s %v", svg, err)
	}
	if err := inv.Move(ctx, "i1", clients.Movement{Reference: "job-1"}, true); err != nil {
		t.Fatal(err)
	}
	if moved := inv.Moved(); len(moved) != 1 || !moved[0].AsService || moved[0].Token != "token-"+Member {
		t.Fatalf("moved: %+v", moved)
	}
	for ref, want := range map[string]bool{"job-1": true, "job-2": false} {
		if has, err := inv.HasMovement(ctx, "i1", ref); err != nil || has != want {
			t.Fatalf("has %s: %v %v", ref, has, err)
		}
	}
	inv.ItemErr, inv.HasErr = errors.New("down"), errors.New("down")
	if _, err := inv.Item(ctx, "i1"); err == nil {
		t.Fatal("item error")
	}
	if _, err := inv.HasMovement(ctx, "i1", "job-1"); err == nil {
		t.Fatal("has movement error")
	}
}

func TestAuthzScopes(t *testing.T) {
	a := NewAuthz()
	a.Grant(Manager, "p", authzclient.Scope{Sites: []string{"paris"}})
	a.Grant(Member, "p", authzclient.Scope{Projects: []string{"pr1"}})
	device := arn.New("devices", "paris", "device", "d")
	project := arn.New("projects", "paris", "project", "pr1")
	tests := []struct {
		name    string
		user    string
		parents []arn.ARN
		allowed bool
	}{
		{"site scope", Manager, nil, true},
		{"project parent", Member, []arn.ARN{project}, true},
		{"no matching parent", Member, []arn.ARN{arn.New("projects", "paris", "project", "pr2")}, false},
		{"no grant", Stranger, []arn.ARN{project}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := a.Check(As(tt.user), "p", device, tt.parents...); (err == nil) != tt.allowed {
				t.Fatalf("Check() = %v, allowed %v", err, tt.allowed)
			}
		})
	}
	if s, err := a.Lookup(As(Manager), "p"); err != nil || len(s.Sites) != 1 {
		t.Fatalf("lookup: %+v %v", s, err)
	}
}

func TestMoonrakerServer(t *testing.T) {
	m := NewMoonraker(t)
	m.Key = "secret"
	m.Set("printing", moonraker.Job{JobID: "1"}, moonraker.Job{JobID: "2"})
	m.Listed = 1
	get := func(path, key string) (int, string) {
		t.Helper()
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, m.URL+path, nil)
		req.Header.Set("X-Api-Key", key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		body, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(body)
	}
	tests := []struct {
		path, key string
		status    int
		contains  string
	}{
		{"/printer/objects/query", "wrong", http.StatusUnauthorized, ""},
		{"/printer/objects/query", "secret", http.StatusOK, `"state":"printing"`},
		{"/server/history/list", "secret", http.StatusOK, `"count":1`},
		{"/server/history/job?uid=2", "secret", http.StatusOK, `"job_id":"2"`},
	}
	for _, tt := range tests {
		if status, body := get(tt.path, tt.key); status != tt.status || !strings.Contains(body, tt.contains) {
			t.Fatalf("%s: %d %s", tt.path, status, body)
		}
	}
	m.Fail = http.StatusBadGateway
	if status, _ := get("/printer/objects/query", "secret"); status != http.StatusBadGateway {
		t.Fatalf("fail status %d", status)
	}
}
