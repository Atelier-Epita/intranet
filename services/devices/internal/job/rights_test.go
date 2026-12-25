package job_test

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/stock"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

// The maintenance job posts pending lines as the service, which may do everything: a caller who may not adjust the
// stock never leaves one behind, even when inventory does not answer.
func TestRetryNeverExceedsTheRightsOfTheCaller(t *testing.T) {
	e := testenv.New(t)
	member, manager := testkit.As(testenv.Member), testkit.As(testenv.Manager)
	e.Authz.Grant("*", stock.PermAdjust, authzclient.Scope{})
	e.Authz.Grant(testenv.Manager, stock.PermAdjust, authzclient.Scope{All: true})
	e.Inventory.Add(clients.Item{ID: vinyl, Kind: "consumable", Unit: "m"})
	cricut := e.Register(t, model.KindCutter, "paris")
	in := job.LogInput{Consumables: []job.Consumable{{ItemID: vinyl, Quantity: 1}}}
	forbidden := func(step string, j model.Job, err error) {
		t.Helper()
		if err != nil || j.Consumables[0].Status != model.StockFailed || j.Consumables[0].Error != stock.ErrCodeForbidden {
			t.Fatalf("%s: %+v %v", step, j.Consumables, err)
		}
		if n, err := e.Jobs.RetryStock(testenv.Service()); err != nil || n != 0 || len(e.Inventory.Moves) != 0 {
			t.Fatalf("%s: %d retried, %d movements, %v", step, n, len(e.Inventory.Moves), err)
		}
	}
	e.Inventory.MoveErr = problem.Unavailable("the caller is gone")
	j, err := e.Jobs.LogManual(member, cricut, in)
	forbidden("log", j, err)
	j, err = e.Jobs.Consume(member, j, "")
	forbidden("consume", j, err)

	e.Authz.Fail = true
	if _, err := e.Jobs.LogManual(member, cricut, in); status(err) != http.StatusServiceUnavailable {
		t.Fatalf("log without authz: %v", err)
	}
	j, err = e.Jobs.Consume(member, j, "")
	forbidden("consume without authz", j, err)
	e.Authz.Fail = false

	// An authorised line stays pending, whoever tries to retry it, and is completed by the maintenance job.
	if j, err = e.Jobs.Consume(manager, j, ""); err != nil || j.Consumables[0].Status != model.StockPending {
		t.Fatalf("authorised consume: %+v %v", j.Consumables, err)
	}
	if j, err = e.Jobs.Consume(member, j, ""); err != nil || j.Consumables[0].Status != model.StockPending {
		t.Fatalf("consume of the line of another: %+v %v", j.Consumables, err)
	}
	e.Inventory.MoveErr = nil
	if _, err := e.Jobs.RetryStock(testenv.Service()); err != nil || len(e.Inventory.Moves) != 1 {
		t.Fatalf("retry: %v, %d movements", err, len(e.Inventory.Moves))
	}

	// Charging another project needs the permission there; the consumable must be of the site of the machine.
	e.Authz.Grant(testenv.Member, stock.PermAdjust, authzclient.Scope{Projects: []string{project}})
	e.Inventory.Add(clients.Item{ID: vinyl, Kind: "consumable", Unit: "m", ProjectID: project})
	in.ProjectID = "01J0000000000000000000PRJ2"
	if j, err = e.Jobs.LogManual(member, cricut, in); err != nil || j.Consumables[0].Status != model.StockFailed {
		t.Fatalf("cost given to another project: %+v %v", j.Consumables, err)
	}
	in.ProjectID = project
	if j, err = e.Jobs.LogManual(member, cricut, in); err != nil || j.Consumables[0].Status != model.StockDone {
		t.Fatalf("own project: %+v %v", j.Consumables, err)
	}
	e.Inventory.Add(clients.Item{ID: vinyl, Kind: "consumable", Unit: "m", SiteID: "lyon"})
	if _, err = e.Jobs.LogManual(manager, cricut, in); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("consumable of another site: %v", err)
	}
}
