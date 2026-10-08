package job_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

const (
	vinyl   = "01J0000000000000000000VNYZ"
	machine = "01J0000000000000000000MACH"
	project = "01J0000000000000000000PRJ1"
)

func TestManualLog(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Member)
	e.Inventory.Add(clients.Item{ID: vinyl, Kind: "consumable", Unit: "m", SiteID: "paris"})
	e.Inventory.Add(clients.Item{ID: machine, Kind: "machine", SiteID: "paris"})
	cricut := e.Register(t, model.KindCutter, "paris")
	if _, err := e.Jobs.LogManual(ctx, e.Register(t, model.KindPrinter3D, "paris"), job.LogInput{}); status(err) != 409 {
		t.Fatalf("3D printer: %v", err)
	}
	if _, err := e.Jobs.Submit(ctx, cricut, job.SubmitInput{Payload: map[string]any{}}); status(err) != 409 {
		t.Fatalf("generic job on a cutter: %v", err)
	}
	start, end := time.Now(), time.Now().Add(-time.Hour)
	for _, in := range []job.LogInput{
		{ProjectID: "bad"}, {StartedAt: &start, EndedAt: &end},
		{Consumables: []job.Consumable{{ItemID: vinyl, Quantity: 0}}},
		{Consumables: []job.Consumable{{ItemID: machine, Quantity: 1}}},
		{Consumables: []job.Consumable{{ItemID: "01J0000000000000000000NNNE", Quantity: 1}}},
		{Consumables: make([]job.Consumable, 21)},
	} {
		if _, err := e.Jobs.LogManual(ctx, cricut, in); status(err) != 422 {
			t.Fatalf("%+v accepted: %v", in, err)
		}
	}
	e.Inventory.MoveErr = problem.Unavailable("inventory down")
	j, err := e.Jobs.LogManual(ctx, cricut, job.LogInput{ProjectID: project, Notes: " sticker ", Consumables: []job.Consumable{{ItemID: vinyl, Quantity: 1.5}}})
	if err != nil || j.Status != model.JobDone || j.Notes != "sticker" || j.FinishedAt == nil || j.Consumables[0].Status != model.StockPending {
		t.Fatalf("log: %+v %v", j, err)
	}
	if len(e.Published(t, "devices.job.v1", model.EventJobDone)) != 1 {
		t.Fatal("done event missing")
	}
	e.Inventory.MoveErr = nil
	if n, err := e.Jobs.RetryStock(testenv.Service()); err != nil || n != 1 {
		t.Fatalf("retry stock: %d %v", n, err)
	}
	moves := e.Inventory.Moved()
	if len(moves) != 1 || !moves[0].AsService || moves[0].Movement.Reference != "devices:job:"+j.ID+":0" || moves[0].Movement.ProjectID != project {
		t.Fatalf("moves %+v", moves)
	}
	if got := e.Job(t, j.ID); got.Consumables[0].Status != model.StockDone {
		t.Fatalf("line %+v", got.Consumables)
	}
	if n, _ := e.Jobs.RetryStock(testenv.Service()); n != 0 {
		t.Fatal("done line retried")
	}

	// A forbidden movement fails; Consume retries it with the caller and checks the reference first.
	e.Inventory.MoveErr = clients.ErrForbidden
	f, err := e.Jobs.LogManual(ctx, cricut, job.LogInput{Consumables: []job.Consumable{{ItemID: vinyl, Quantity: 2}}})
	if err != nil || f.Consumables[0].Status != model.StockFailed || f.Consumables[0].Error != "forbidden" {
		t.Fatalf("forbidden: %+v %v", f, err)
	}
	e.Inventory.MoveErr = nil
	if f, err = e.Jobs.Consume(ctx, e.Job(t, f.ID), cricut.Name); err != nil || f.Consumables[0].Status != model.StockDone {
		t.Fatalf("consume: %+v %v", f, err)
	}
	if moves := e.Inventory.Moved(); moves[1].AsService || moves[1].Token != "token-"+testenv.Member {
		t.Fatalf("consume not as the caller: %+v", moves[1])
	}
	for _, c := range []struct {
		err  error
		code string
	}{{clients.ErrRejected, "rejected"}, {clients.ErrNotFound, "not_found"}} {
		e.Inventory.MoveErr = c.err
		g, _ := e.Jobs.LogManual(ctx, cricut, job.LogInput{Consumables: []job.Consumable{{ItemID: vinyl, Quantity: 1}}})
		if g.Consumables[0].Error != c.code {
			t.Fatalf("%v: %+v", c.err, g.Consumables)
		}
	}
	e.Inventory.MoveErr = nil
	e.Inventory.ItemErr = errors.New("down")
	if _, err := e.Jobs.LogManual(ctx, cricut, job.LogInput{Consumables: []job.Consumable{{ItemID: vinyl, Quantity: 1}}}); err == nil {
		t.Fatal("inventory failure ignored")
	}
	label := e.Job(t, f.ID)
	label.Type = model.JobLabel
	if _, err := e.Jobs.Consume(ctx, label, ""); status(err) != 409 {
		t.Fatalf("consume a label job: %v", err)
	}
	if _, err := e.Jobs.Retry(ctx, e.Job(t, f.ID)); status(err) != 409 {
		t.Fatalf("retry a manual job: %v", err)
	}
}

func TestRetryStockChecksReference(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Member)
	e.Inventory.Add(clients.Item{ID: vinyl, Kind: "consumable", Unit: "sheet"})
	cricut := e.Register(t, model.KindEmbroidery, "paris")
	e.Inventory.MoveErr = problem.Unavailable("down")
	j, _ := e.Jobs.LogManual(ctx, cricut, job.LogInput{Consumables: []job.Consumable{{ItemID: vinyl, Quantity: 1}}})
	// The movement reached inventory but the answer was lost: the retry must not post it again.
	e.Inventory.MoveErr = nil
	_ = e.Inventory.Move(ctx, vinyl, clients.Movement{Reference: j.Consumables[0].Reference}, false)
	e.Inventory.HasErr = problem.Unavailable("down")
	if _, err := e.Jobs.RetryStock(testenv.Service()); err != nil || e.Job(t, j.ID).Consumables[0].Status != model.StockPending {
		t.Fatalf("retry with inventory down: %v", err)
	}
	e.Inventory.HasErr = nil
	if _, err := e.Jobs.RetryStock(testenv.Service()); err != nil || len(e.Inventory.Moved()) != 1 || e.Job(t, j.ID).Consumables[0].Status != model.StockDone {
		t.Fatalf("idempotent retry: %v %d", err, len(e.Inventory.Moved()))
	}
}
