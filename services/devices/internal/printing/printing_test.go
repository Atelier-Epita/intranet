package printing_test

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/moonraker"
	"github.com/Atelier-Epita/intranet/services/devices/internal/printing"
	"github.com/Atelier-Epita/intranet/services/devices/internal/stock"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

const (
	pla     = "01J0000000000000000000FMNT"
	project = "01J0000000000000000000PRJ1"
)

func status(err error) int { return problem.From(err).Status }

func end(v float64) *float64 { return &v }

// printer registers a 3D printer connected to a fake Moonraker.
func printer(t *testing.T, e *testenv.Env, m *testenv.Moonraker, item string) model.Device {
	t.Helper()
	key := "mr-key"
	m.Key = key
	d, err := e.Devices.SetMoonraker(testkit.As(testenv.Manager), e.Register(t, model.KindPrinter3D, "paris"),
		device.MoonrakerInput{URL: m.URL, Enabled: true, APIKey: &key, FilamentItemID: item})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSync(t *testing.T) {
	e := testenv.New(t)
	m := testenv.NewMoonraker(t)
	d := printer(t, e, m, "")
	m.Set("printing",
		moonraker.Job{JobID: "0002", Filename: "cube.gcode", Status: "in_progress", StartTime: 1.7e9, FilamentUsed: 100},
		moonraker.Job{JobID: "0001", Filename: "benchy.gcode", Status: "completed", StartTime: 1.69e9, EndTime: end(1.6901e9), PrintDuration: 3600, FilamentUsed: 4200.5},
		moonraker.Job{JobID: "0000", Filename: "old.gcode", Status: "klippy_shutdown", StartTime: 1.6e9},
		moonraker.Job{Filename: "no id"},
	)
	n, err := e.Prints.SyncDue(testenv.Service())
	if err != nil || n != 3 {
		t.Fatalf("sync: %d %v", n, err)
	}
	got := e.Reload(t, d.ID)
	if got.Status != model.StatusOnline || got.Printer.State != "printing" || got.Printer.ExtruderTemp != 210.2 || got.Moonraker.LastSyncAt == nil {
		t.Fatalf("printer state %+v %+v", got, got.Printer)
	}
	ps, err := e.Prints.List(testenv.Service(), printing.Filter{DeviceID: d.ID}, "", 10)
	if err != nil || len(ps) != 3 {
		t.Fatalf("prints %d %v", len(ps), err)
	}
	if n, _ := e.Prints.Sync(testenv.Service(), got); n != 0 {
		t.Fatalf("idempotent sync changed %d prints", n)
	}
	// The in-progress print left the listed page: it is refreshed through history/job.
	m.Set("standby", moonraker.Job{JobID: "0002", Filename: "cube.gcode", Status: "completed", StartTime: 1.7e9, EndTime: end(1.7001e9), FilamentUsed: 900},
		moonraker.Job{JobID: "0001", Filename: "benchy.gcode", Status: "completed", StartTime: 1.69e9, EndTime: end(1.6901e9), PrintDuration: 3600, FilamentUsed: 4200.5})
	m.Listed = 0
	if n, err := e.Prints.Sync(testenv.Service(), got); err != nil || n != 1 || m.Count("/server/history/job") != 1 {
		t.Fatalf("refresh: %d %v", n, err)
	}
	if ps, _ := e.Prints.List(testenv.Service(), printing.Filter{DeviceID: d.ID, Status: model.PrintCompleted}, "", 10); len(ps) != 2 {
		t.Fatalf("completed prints: %d", len(ps))
	}
	if evs := e.Published(t, "devices.print.v1", model.EventPrintRecorded); len(evs) != 3 {
		t.Fatalf("recorded events: %d", len(evs))
	}

	m.Key = "other"
	if _, err := e.Prints.Sync(testenv.Service(), got); status(err) != http.StatusBadGateway || problem.From(err).Code != "moonraker_unauthorized" {
		t.Fatalf("unauthorized: %v", err)
	}
	if e.Reload(t, d.ID).Moonraker.LastError != "unauthorized" {
		t.Fatal("error code not stored")
	}
	m.Fail = http.StatusServiceUnavailable
	if _, err := e.Prints.SyncDue(testenv.Service()); err != nil {
		t.Fatalf("per-device failures are not job failures: %v", err)
	}
	if _, err := e.Prints.Sync(testenv.Service(), e.Register(t, model.KindPrinter3D, "paris")); status(err) != 409 {
		t.Fatalf("no settings: %v", err)
	}
}

func TestAttribution(t *testing.T) {
	e := testenv.New(t)
	m := testenv.NewMoonraker(t)
	e.Inventory.Add(clients.Item{ID: pla, Kind: "consumable", Unit: "g"})
	d := printer(t, e, m, pla)
	m.Set("standby",
		moonraker.Job{JobID: "a", Filename: "benchy.gcode", Status: "completed", StartTime: 1.69e9, EndTime: end(1.6901e9), FilamentUsed: 1000},
		moonraker.Job{JobID: "b", Filename: "cube.gcode", Status: "in_progress", StartTime: 1.7e9, FilamentUsed: 10})
	if _, err := e.Prints.Sync(testenv.Service(), d); err != nil {
		t.Fatal(err)
	}
	ps, _ := e.Prints.List(testenv.Service(), printing.Filter{DeviceID: d.ID, Unattributed: true}, "", 10)
	running, done := ps[0], ps[1]
	ctx := testkit.As(testenv.Member)
	for _, a := range []printing.Attribution{{UserID: "nope"}, {ProjectID: "nope"}} {
		if _, err := e.Prints.Attribute(ctx, d, done, a); status(err) != 422 {
			t.Fatalf("%+v accepted: %v", a, err)
		}
	}
	if _, err := e.Prints.Attribute(ctx, d, running, printing.Attribution{ConsumeFilament: true}); status(err) != 409 {
		t.Fatalf("running print consumed: %v", err)
	}
	p, err := e.Prints.Attribute(ctx, d, done, printing.Attribution{UserID: testenv.Member, ProjectID: project, ConsumeFilament: true})
	if err != nil || p.UserID != testenv.Member || p.AttributedBy != testenv.Member || p.Stock == nil || p.Stock.Status != model.StockDone {
		t.Fatalf("attribute: %+v %v", p, err)
	}
	moves := e.Inventory.Moves
	if len(moves) != 1 || moves[0].Movement.Quantity != 2.98 || moves[0].Movement.ProjectID != project ||
		moves[0].Movement.Reference != "devices:print:"+p.ID || moves[0].Token != "token-"+testenv.Member {
		t.Fatalf("moves %+v", moves)
	}
	if n, err := e.Prints.EraseUser(testenv.Service(), testenv.Member); err != nil || n != 1 {
		t.Fatalf("erase: %d %v", n, err)
	}
	if got, _ := e.Prints.Get(ctx, p.ID); got.UserID != "" || got.ProjectID != project {
		t.Fatalf("erased member still attributed: %+v", got)
	}
	// Re-attributing never posts the filament twice; clearing fields unsets them.
	if p, err = e.Prints.Attribute(ctx, d, p, printing.Attribution{ConsumeFilament: true}); err != nil || p.UserID != "" || len(e.Inventory.Moves) != 1 {
		t.Fatalf("re-attribute: %+v %v", p, err)
	}
	if p, _ = e.Prints.Get(ctx, p.ID); p.ProjectID != "" || p.UserID != "" {
		t.Fatalf("not cleared: %+v", p)
	}
	if _, err := e.Prints.Consume(ctx, p); status(err) != 409 {
		t.Fatalf("consume a done line: %v", err)
	}
	if len(e.Published(t, "devices.print.v1", model.EventPrintAttributed)) != 2 || len(e.Audits(t, "devices.print.attribute")) != 2 {
		t.Fatal("attribution events or audits")
	}
	if _, err := e.Prints.Get(ctx, "bad"); status(err) != 404 {
		t.Fatal("bad id")
	}
}

func TestFilamentFailures(t *testing.T) {
	e := testenv.New(t)
	m := testenv.NewMoonraker(t)
	e.Inventory.Add(clients.Item{ID: pla, Kind: "consumable", Unit: "piece"})
	ctx := testkit.As(testenv.Member)
	unmapped := printer(t, e, m, "")
	d := printer(t, e, m, pla)
	m.Set("standby", moonraker.Job{JobID: "a", Status: "cancelled", StartTime: 1.69e9, FilamentUsed: 500},
		moonraker.Job{JobID: "z", Status: "completed", StartTime: 1.69e9})
	_, _ = e.Prints.Sync(testenv.Service(), d)
	ps, _ := e.Prints.List(ctx, printing.Filter{DeviceID: d.ID}, "", 10)
	if ps[0].MoonrakerJobID != "a" {
		ps[0], ps[1] = ps[1], ps[0]
	}
	if _, err := e.Prints.Attribute(ctx, unmapped, ps[0], printing.Attribution{ConsumeFilament: true}); status(err) != 409 {
		t.Fatalf("no mapping: %v", err)
	}
	if _, err := e.Prints.Attribute(ctx, d, ps[1], printing.Attribution{ConsumeFilament: true}); status(err) != 409 {
		t.Fatalf("no filament: %v", err)
	}
	if _, err := e.Prints.Attribute(ctx, d, ps[0], printing.Attribution{ConsumeFilament: true}); status(err) != 409 {
		t.Fatalf("pieces: %v", err)
	}
	e.Inventory.Add(clients.Item{ID: pla, Kind: "consumable", Unit: "kg"})
	e.Inventory.MoveErr = svcclient.ErrForbidden
	p, err := e.Prints.Attribute(ctx, d, ps[0], printing.Attribution{ConsumeFilament: true})
	if err != nil || p.Stock.Status != model.StockFailed || p.Stock.Error != "forbidden" {
		t.Fatalf("forbidden: %+v %v", p.Stock, err)
	}
	e.Inventory.MoveErr = problem.Unavailable("down")
	if p, err = e.Prints.Consume(ctx, p); err != nil || p.Stock.Status != model.StockPending {
		t.Fatalf("consume while down: %+v %v", p.Stock, err)
	}
	e.Inventory.MoveErr = nil
	if n, err := e.Prints.RetryStock(testenv.Service()); err != nil || n != 1 {
		t.Fatalf("retry: %d %v", n, err)
	}
	if p, _ = e.Prints.Get(ctx, p.ID); p.Stock.Status != model.StockDone || p.Stock.Quantity != 0.00149 {
		t.Fatalf("retried line %+v", p.Stock)
	}
}

// A member who may not adjust the stock leaves no pending line for the maintenance job.
func TestFilamentNeedsTheRightOfTheCaller(t *testing.T) {
	e := testenv.New(t)
	m := testenv.NewMoonraker(t)
	e.Authz.Grant("*", stock.PermAdjust, authzclient.Scope{})
	e.Inventory.Add(clients.Item{ID: pla, Kind: "consumable", Unit: "g"})
	e.Inventory.MoveErr = problem.Unavailable("the caller is gone")
	d := printer(t, e, m, pla)
	m.Set("standby", moonraker.Job{JobID: "a", Status: "completed", StartTime: 1.69e9, FilamentUsed: 1000})
	if _, err := e.Prints.Sync(testenv.Service(), d); err != nil {
		t.Fatal(err)
	}
	ctx := testkit.As(testenv.Member)
	ps, _ := e.Prints.List(ctx, printing.Filter{DeviceID: d.ID}, "", 10)
	p, err := e.Prints.Attribute(ctx, d, ps[0], printing.Attribution{ConsumeFilament: true})
	if err != nil || p.Stock.Status != model.StockFailed || p.Stock.Error != stock.ErrCodeForbidden {
		t.Fatalf("attribute: %+v %v", p.Stock, err)
	}
	if p, err = e.Prints.Consume(ctx, p); err != nil || p.Stock.Status != model.StockFailed {
		t.Fatalf("consume: %+v %v", p.Stock, err)
	}
	e.Inventory.MoveErr = nil
	if n, err := e.Prints.RetryStock(testenv.Service()); err != nil || n != 0 || len(e.Inventory.Moves) != 0 {
		t.Fatalf("retry: %d %v, %d movements", n, err, len(e.Inventory.Moves))
	}
}

// Concurrent attributions and retries of a print deduct its filament once.
func TestFilamentIsPostedOnce(t *testing.T) {
	e := testenv.New(t)
	m := testenv.NewMoonraker(t)
	e.Inventory.Add(clients.Item{ID: pla, Kind: "consumable", Unit: "g"})
	d := printer(t, e, m, pla)
	m.Set("standby", moonraker.Job{JobID: "a", Status: "completed", StartTime: 1.69e9, FilamentUsed: 1000},
		moonraker.Job{JobID: "b", Status: "completed", StartTime: 1.7e9, FilamentUsed: 1000})
	if _, err := e.Prints.Sync(testenv.Service(), d); err != nil {
		t.Fatal(err)
	}
	ctx := testkit.As(testenv.Member)
	ps, _ := e.Prints.List(ctx, printing.Filter{DeviceID: d.ID}, "", 10)
	consume := printing.Attribution{ConsumeFilament: true}

	e.Inventory.During = func() { // While the filament item is read, before the line is stored.
		if _, err := e.Prints.Attribute(ctx, d, ps[0], printing.Attribution{UserID: testenv.Manager, ConsumeFilament: true}); err != nil {
			t.Error(err)
		}
	}
	p, err := e.Prints.Attribute(ctx, d, ps[0], consume)
	if err != nil || p.UserID != "" || p.Stock == nil || p.Stock.Status != model.StockDone || len(e.Inventory.Moves) != 1 {
		t.Fatalf("concurrent attributions: %+v %v, %d movements", p, err, len(e.Inventory.Moves))
	}
	if n := len(e.Audits(t, "devices.print.attribute")); n != 2 {
		t.Fatalf("%d attributions audited", n)
	}

	e.Inventory.MoveErr = svcclient.ErrForbidden
	if p, err = e.Prints.Attribute(ctx, d, ps[1], consume); err != nil || p.Stock.Status != model.StockFailed {
		t.Fatalf("attribute: %+v %v", p.Stock, err)
	}
	e.Inventory.MoveErr = nil
	e.Inventory.During = func() {
		if _, err := e.Prints.Consume(ctx, p); err != nil {
			t.Error(err)
		}
	}
	if p, err = e.Prints.Consume(ctx, p); err != nil || p.Stock.Status != model.StockDone || len(e.Inventory.Moves) != 2 {
		t.Fatalf("concurrent retries: %+v %v, %d movements", p.Stock, err, len(e.Inventory.Moves))
	}
}

func TestStoreOutage(t *testing.T) {
	e := testenv.New(t)
	m := testenv.NewMoonraker(t)
	ctx := testenv.Service()
	e.Inventory.Add(clients.Item{ID: pla, Kind: "consumable", Unit: "g"})
	d := printer(t, e, m, pla)
	m.Set("standby", moonraker.Job{JobID: "a", Status: "completed", StartTime: 1.69e9, FilamentUsed: 1000})
	if _, err := e.Prints.Sync(ctx, d); err != nil {
		t.Fatal(err)
	}
	ps, _ := e.Prints.List(ctx, printing.Filter{DeviceID: d.ID}, "", 10)
	e.Down(t)
	for name, call := range map[string]func() error{
		"get":       func() error { _, err := e.Prints.Get(ctx, ps[0].ID); return err },
		"list":      func() error { _, err := e.Prints.List(ctx, printing.Filter{}, "", 10); return err },
		"attribute": func() error { _, err := e.Prints.Attribute(ctx, d, ps[0], printing.Attribution{}); return err },
		"stock":     func() error { _, err := e.Prints.RetryStock(ctx); return err },
		"erase":     func() error { _, err := e.Prints.EraseUser(ctx, testenv.Member); return err },
		"sync":      func() error { _, err := e.Prints.Sync(ctx, d); return err },
		"sync all":  func() error { _, err := e.Prints.SyncDue(ctx); return err },
	} {
		if err := call(); status(err) != 503 {
			t.Errorf("%s: %v", name, err)
		}
	}
}
