package job_test

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

func status(err error) int { return problem.From(err).Status }

const item = "01J00000000000000000000TEM"

func label(t *testing.T, e *testenv.Env, event, printer string) model.Job {
	t.Helper()
	j, err := e.Jobs.LabelRequested(testenv.Service(), event, job.LabelRequest{ItemID: item, SiteID: "paris",
		ShortCode: "A-XYZ", QRURL: "https://x/q/A-XYZ", Copies: 2, PrinterID: printer})
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestLabelRouting(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	queued := label(t, e, "ev-0", "")
	if queued.Payload["template"] != "medium" {
		t.Fatal("no default template")
	}
	if queued.DeviceID != "" || queued.Status != model.JobQueued || queued.Payload["label_url"] != job.LabelURL(queued.ID) {
		t.Fatalf("unrouted job %+v", queued)
	}
	label(t, e, "ev-0", "")
	if js, _ := e.Jobs.List(ctx, job.Filter{All: true}, "", 10); len(js) != 1 {
		t.Fatalf("duplicate event created %d jobs", len(js))
	}

	a := e.Online(t, model.KindLabelPrinter, "paris")
	b := e.Online(t, model.KindLabelPrinter, "paris")
	e.Online(t, model.KindLabelPrinter, "lyon")
	got := map[string]int{}
	for i := range 4 {
		got[label(t, e, "ev-"+string(rune('a'+i)), "").DeviceID]++
	}
	if got[a.ID] != 2 || got[b.ID] != 2 {
		t.Fatalf("round robin %v", got)
	}
	if j := label(t, e, "ev-x", b.ID); j.DeviceID != b.ID {
		t.Fatalf("requested printer ignored: %s", j.DeviceID)
	}
	if j := label(t, e, "ev-y", "01J00000000000000000000BAD"); j.DeviceID == "" {
		t.Fatal("unknown printer not routed")
	}

	// a claims the unassigned job while polling.
	js, err := e.Jobs.Poll(ctx, a, 0, 10)
	if err != nil || len(js) != 4 || js[0].Status != model.JobDelivered || js[0].Attempts != 1 {
		t.Fatalf("poll: %d %+v %v", len(js), js, err)
	}
	if len(e.Published(t, "devices.job.v1", model.EventJobQueued)) != 7 || len(e.Audits(t, "devices.job.create")) != 7 {
		t.Fatal("events or audits missing")
	}

	// b goes offline: its queued jobs are released.
	e.Clock.Advance(3 * time.Minute)
	if _, err := e.Devices.MarkOffline(ctx); err != nil {
		t.Fatal(err)
	}
	if n, err := e.Jobs.Unroute(ctx); err != nil || n != 3 {
		t.Fatalf("unroute: %d %v", n, err)
	}
	if j := label(t, e, "ev-z", ""); j.DeviceID != "" {
		t.Fatal("routed to an offline printer")
	}
}

func TestLongPoll(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	d := e.Online(t, model.KindRaspberryPi, "paris")
	start := time.Now()
	if js, err := e.Jobs.Poll(ctx, d, 50*time.Millisecond, 5); err != nil || len(js) != 0 || time.Since(start) < 40*time.Millisecond {
		t.Fatalf("empty poll: %v %v", js, err)
	}
	done := make(chan []model.Job, 1)
	go func() {
		js, _ := e.Jobs.Poll(ctx, d, 10*time.Second, 5)
		done <- js
	}()
	time.Sleep(100 * time.Millisecond)
	if _, err := e.Jobs.Submit(testkit.As(testenv.Member), d, job.SubmitInput{Payload: map[string]any{"cmd": "reboot"}}); err != nil {
		t.Fatal(err)
	}
	select {
	case js := <-done:
		if len(js) != 1 || js[0].Payload["cmd"] != "reboot" {
			t.Fatalf("woken poll: %+v", js)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("long poll not woken")
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if js, err := e.Jobs.Poll(cctx, d, time.Second, 5); err != nil || len(js) != 0 {
		t.Fatalf("cancelled poll: %v %v", js, err)
	}
}

func TestAgentLifecycle(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	d := e.Online(t, model.KindRaspberryPi, "paris")
	other := e.Online(t, model.KindRaspberryPi, "paris")
	j, err := e.Jobs.Submit(testkit.As(testenv.Member), d, job.SubmitInput{Payload: map[string]any{"n": 1}})
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []job.SubmitInput{{}, {Payload: map[string]any{}, ProjectID: "bad"}, {Payload: map[string]any{"x": string(make([]byte, 20000))}}} {
		if _, err := e.Jobs.Submit(testkit.As(testenv.Member), d, in); status(err) != 422 {
			t.Fatalf("invalid job accepted: %v", err)
		}
	}
	if _, err := e.Jobs.Ack(ctx, j); status(err) != 409 {
		t.Fatalf("ack before delivery: %v", err)
	}
	if _, err := e.Jobs.Poll(ctx, d, 0, 5); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Jobs.Own(ctx, other, j.ID); status(err) != 404 {
		t.Fatalf("foreign job: %v", err)
	}
	j, _ = e.Jobs.Own(ctx, d, j.ID)
	if j, err = e.Jobs.Ack(ctx, j); err != nil || j.Status != model.JobRunning || j.StartedAt == nil {
		t.Fatalf("ack: %+v %v", j, err)
	}
	big := map[string]any{"x": string(make([]byte, 20000))}
	if _, err := e.Jobs.Done(ctx, j, big); status(err) != 422 {
		t.Fatalf("big result: %v", err)
	}
	if j, err = e.Jobs.Done(ctx, j, map[string]any{"ok": true}); err != nil || j.Status != model.JobDone || j.Result["ok"] != true {
		t.Fatalf("done: %+v %v", j, err)
	}
	if _, err := e.Jobs.Fail(ctx, j, "late"); status(err) != 409 {
		t.Fatalf("fail after done: %v", err)
	}
	if len(e.Published(t, "devices.job.v1", model.EventJobDone)) != 1 || len(e.Audits(t, "devices.job.start")) != 1 {
		t.Fatal("done event or audit missing")
	}

	f, _ := e.Jobs.Submit(testkit.As(testenv.Member), d, job.SubmitInput{Payload: map[string]any{"n": 2}})
	_, _ = e.Jobs.Poll(ctx, d, 0, 5)
	if _, err := e.Jobs.Fail(ctx, e.Job(t, f.ID), string(make([]byte, 600))); status(err) != 422 {
		t.Fatalf("long error: %v", err)
	}
	if f, err = e.Jobs.Fail(ctx, e.Job(t, f.ID), ""); err != nil || f.Status != model.JobFailed || f.Error != "agent_error" {
		t.Fatalf("fail: %+v %v", f, err)
	}
	if f, err = e.Jobs.Retry(ctx, f); err != nil || f.Status != model.JobQueued || f.Attempts != 0 {
		t.Fatalf("retry: %+v %v", f, err)
	}
	if f, err = e.Jobs.Cancel(ctx, f); err != nil || f.Status != model.JobCancelled {
		t.Fatalf("cancel: %+v %v", f, err)
	}
	if _, err := e.Jobs.Cancel(ctx, f); status(err) != 409 {
		t.Fatalf("cancel twice: %v", err)
	}
	if _, err := e.Jobs.Get(ctx, "bad"); status(err) != 404 {
		t.Fatal("bad id")
	}
}

func TestMaintenance(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	d := e.Online(t, model.KindRaspberryPi, "paris")
	j, _ := e.Jobs.Submit(testkit.As(testenv.Member), d, job.SubmitInput{Payload: map[string]any{}})
	r, _ := e.Jobs.Submit(testkit.As(testenv.Member), d, job.SubmitInput{Payload: map[string]any{}})
	_, _ = e.Jobs.Poll(ctx, d, 0, 5)
	_, _ = e.Jobs.Ack(ctx, e.Job(t, r.ID))
	e.Clock.Advance(2 * time.Minute)
	if n, err := e.Jobs.Redeliver(ctx); err != nil || n != 1 || e.Job(t, j.ID).Status != model.JobQueued {
		t.Fatalf("redeliver: %d %v", n, err)
	}
	_, _ = e.Jobs.Poll(ctx, d, 0, 5)
	e.Clock.Advance(2 * time.Hour)
	if n, err := e.Jobs.Redeliver(ctx); err != nil || n != 2 {
		t.Fatalf("redeliver: %d %v", n, err)
	}
	if got := e.Job(t, j.ID); got.Status != model.JobFailed || got.Error != "not_acknowledged" {
		t.Fatalf("max attempts: %+v", got)
	}
	if got := e.Job(t, r.ID); got.Status != model.JobFailed || got.Error != "timeout" {
		t.Fatalf("run timeout: %+v", got)
	}

	q, _ := e.Jobs.Submit(testkit.As(testenv.Member), d, job.SubmitInput{Payload: map[string]any{}})
	if err := e.Jobs.CancelDevice(ctx, d.ID); err != nil || e.Job(t, q.ID).Status != model.JobCancelled {
		t.Fatalf("cancel device: %v", err)
	}
	if _, err := e.Devices.Update(testkit.As(testenv.Manager), e.Reload(t, d.ID), device.Patch{Disabled: new(true)}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Jobs.Submit(testkit.As(testenv.Member), e.Reload(t, d.ID), job.SubmitInput{Payload: map[string]any{}}); status(err) != 409 {
		t.Fatalf("disabled device: %v", err)
	}
}

func TestListFilters(t *testing.T) {
	e := testenv.New(t)
	ctx := context.Background()
	d := e.Online(t, model.KindRaspberryPi, "paris")
	j, _ := e.Jobs.Submit(testkit.As(testenv.Member), d, job.SubmitInput{Payload: map[string]any{}})
	label(t, e, "ev-1", "")
	for _, c := range []struct {
		f    job.Filter
		want int
	}{
		{job.Filter{All: true}, 2},
		{job.Filter{}, 0},
		{job.Filter{Sites: []string{"paris"}, Type: model.JobLabel}, 1},
		{job.Filter{DeviceIDs: []string{d.ID}}, 1},
		{job.Filter{All: true, Device: d.ID, Statuses: []string{model.JobQueued}}, 1},
		{job.Filter{All: true, Site: "lyon"}, 0},
	} {
		if js, err := e.Jobs.List(ctx, c.f, "", 10); err != nil || len(js) != c.want {
			t.Fatalf("%+v: %d %v", c.f, len(js), err)
		}
	}
	if js, _ := e.Jobs.List(ctx, job.Filter{All: true}, j.ID, 10); len(js) != 0 {
		t.Fatal("cursor (newest first)")
	}
}

// A retried label goes to a printer that is online now, not to the one that failed it.
func TestRetriedLabelIsRoutedAgain(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	first := e.Online(t, model.KindLabelPrinter, "paris")
	j := label(t, e, "ev-1", "")
	if _, err := e.Jobs.Poll(ctx, first, 0, 5); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Jobs.Fail(ctx, j, "paper out"); err != nil {
		t.Fatal(err)
	}
	e.Clock.Advance(3 * time.Minute)
	second := e.Online(t, model.KindLabelPrinter, "paris")
	got, err := e.Jobs.Retry(ctx, e.Job(t, j.ID))
	if err != nil || got.DeviceID != second.ID || got.Error != "" || got.FinishedAt != nil {
		t.Fatalf("retried %+v %v", got, err)
	}
}

func TestStoreOutage(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Service()
	printer := e.Online(t, model.KindLabelPrinter, "paris")
	pi, cutter := e.Online(t, model.KindRaspberryPi, "paris"), e.Register(t, model.KindCutter, "paris")
	j := label(t, e, "ev-1", "")
	manual, err := e.Jobs.LogManual(ctx, cutter, job.LogInput{})
	if err != nil {
		t.Fatal(err)
	}
	e.Down(t)
	for name, call := range map[string]func() error{
		"get":   func() error { _, err := e.Jobs.Get(ctx, j.ID); return err },
		"list":  func() error { _, err := e.Jobs.List(ctx, job.Filter{All: true}, "", 10); return err },
		"poll":  func() error { _, err := e.Jobs.Poll(ctx, pi, 0, 5); return err },
		"claim": func() error { _, err := e.Jobs.Poll(ctx, printer, 0, 5); return err },
		"label": func() error {
			_, err := e.Jobs.LabelRequested(ctx, "ev-2", job.LabelRequest{SiteID: "paris"})
			return err
		},
		"submit":    func() error { _, err := e.Jobs.Submit(ctx, pi, job.SubmitInput{Payload: map[string]any{}}); return err },
		"log":       func() error { _, err := e.Jobs.LogManual(ctx, cutter, job.LogInput{}); return err },
		"consume":   func() error { _, err := e.Jobs.Consume(ctx, manual, ""); return err },
		"retry":     func() error { _, err := e.Jobs.Retry(ctx, j); return err },
		"cancel":    func() error { _, err := e.Jobs.Cancel(ctx, j); return err },
		"deleted":   func() error { return e.Jobs.CancelDevice(ctx, pi.ID) },
		"unroute":   func() error { _, err := e.Jobs.Unroute(ctx); return err },
		"redeliver": func() error { _, err := e.Jobs.Redeliver(ctx); return err },
		"stock":     func() error { _, err := e.Jobs.RetryStock(ctx); return err },
	} {
		if err := call(); status(err) != 503 {
			t.Errorf("%s: %v", name, err)
		}
	}
}
