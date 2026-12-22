package job_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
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
	ctx := testkit.As(testenv.Member)
	e.Inventory.Add(clients.Item{ID: vinyl, Kind: "consumable", Unit: "m"})
	e.Inventory.Add(clients.Item{ID: machine, Kind: "machine"})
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
	moves := e.Inventory.Moves
	if len(moves) != 1 || moves[0].Token != "" || moves[0].Movement.Reference != "devices:job:"+j.ID+":0" || moves[0].Movement.ProjectID != project {
		t.Fatalf("moves %+v", moves)
	}
	if got := e.Job(t, j.ID); got.Consumables[0].Status != model.StockDone {
		t.Fatalf("line %+v", got.Consumables)
	}
	if n, _ := e.Jobs.RetryStock(testenv.Service()); n != 0 {
		t.Fatal("done line retried")
	}

	// A forbidden movement fails; Consume retries it with the caller and checks the reference first.
	e.Inventory.MoveErr = svcclient.ErrForbidden
	f, err := e.Jobs.LogManual(ctx, cricut, job.LogInput{Consumables: []job.Consumable{{ItemID: vinyl, Quantity: 2}}})
	if err != nil || f.Consumables[0].Status != model.StockFailed || f.Consumables[0].Error != "forbidden" {
		t.Fatalf("forbidden: %+v %v", f, err)
	}
	e.Inventory.MoveErr = nil
	if f, err = e.Jobs.Consume(ctx, e.Job(t, f.ID), cricut.Name); err != nil || f.Consumables[0].Status != model.StockDone {
		t.Fatalf("consume: %+v %v", f, err)
	}
	if moves := e.Inventory.Moves; moves[1].Token != "token-"+testenv.Member {
		t.Fatalf("consume not as the caller: %+v", moves[1])
	}
	for _, c := range []struct {
		err  error
		code string
	}{{clients.ErrRejected, "rejected"}, {svcclient.ErrNotFound, "not_found"}} {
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
	ctx := testkit.As(testenv.Member)
	e.Inventory.Add(clients.Item{ID: vinyl, Kind: "consumable", Unit: "sheet"})
	cricut := e.Register(t, model.KindEmbroidery, "paris")
	e.Inventory.MoveErr = problem.Unavailable("down")
	j, _ := e.Jobs.LogManual(ctx, cricut, job.LogInput{Consumables: []job.Consumable{{ItemID: vinyl, Quantity: 1}}})
	// The movement reached inventory but the answer was lost: the retry must not post it again.
	e.Inventory.MoveErr = nil
	_ = e.Inventory.Move(ctx, vinyl, clients.Movement{Reference: j.Consumables[0].Reference})
	e.Inventory.HasErr = problem.Unavailable("down")
	if _, err := e.Jobs.RetryStock(testenv.Service()); err != nil || e.Job(t, j.ID).Consumables[0].Status != model.StockPending {
		t.Fatalf("retry with inventory down: %v", err)
	}
	e.Inventory.HasErr = nil
	if _, err := e.Jobs.RetryStock(testenv.Service()); err != nil || len(e.Inventory.Moves) != 1 || e.Job(t, j.ID).Consumables[0].Status != model.StockDone {
		t.Fatalf("idempotent retry: %v %d", err, len(e.Inventory.Moves))
	}
}

// Whatever runs while the movement of a line is being posted must not post it again.
func TestStockLinesArePostedOnce(t *testing.T) {
	e := testenv.New(t)
	ctx := testkit.As(testenv.Member)
	e.Inventory.Add(clients.Item{ID: vinyl, Kind: "consumable", Unit: "m"})
	cricut := e.Register(t, model.KindCutter, "paris")
	in := job.LogInput{Consumables: []job.Consumable{{ItemID: vinyl, Quantity: 1}}}

	e.Inventory.MoveErr = svcclient.ErrForbidden
	j, err := e.Jobs.LogManual(ctx, cricut, in)
	if err != nil {
		t.Fatal(err)
	}
	e.Inventory.MoveErr = nil
	e.Inventory.During = func() {
		if got, err := e.Jobs.Consume(ctx, j, ""); err != nil || got.Consumables[0].Status != model.StockFailed {
			t.Errorf("concurrent consume: %+v %v", got.Consumables, err)
		}
	}
	if j, err = e.Jobs.Consume(ctx, j, ""); err != nil || j.Consumables[0].Status != model.StockDone || len(e.Inventory.Moves) != 1 {
		t.Fatalf("consume: %+v %v, %d movements", j.Consumables, err, len(e.Inventory.Moves))
	}

	e.Inventory.MoveErr = problem.Unavailable("down")
	stale, _ := e.Jobs.LogManual(ctx, cricut, in)
	e.Inventory.MoveErr = nil
	for range 2 {
		if _, err := e.Jobs.Consume(ctx, stale, ""); err != nil {
			t.Fatal(err)
		}
	}
	if len(e.Inventory.Moves) != 2 {
		t.Fatalf("a call holding an old copy of the job posted again: %d movements", len(e.Inventory.Moves))
	}

	e.Inventory.During = func() { // LogManual reads the item first, then posts.
		e.Inventory.During = func() {
			if _, err := e.Jobs.RetryStock(testenv.Service()); err != nil {
				t.Error(err)
			}
		}
	}
	if j, err = e.Jobs.LogManual(ctx, cricut, in); err != nil || j.Consumables[0].Status != model.StockDone || len(e.Inventory.Moves) != 3 {
		t.Fatalf("log during the retry job: %+v %v, %d movements", j.Consumables, err, len(e.Inventory.Moves))
	}
}
