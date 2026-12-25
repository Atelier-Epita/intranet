package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/moonraker"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

const (
	projectID = "01J0000000000000000000PRJ1"
	vinylID   = "01J0000000000000000000VNYZ"
)

func TestJobRoutes(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(member, PermRead, all)
	x.authz.Grant(member, PermSubmit, authzclient.Scope{Projects: []string{projectID}})
	x.authz.Grant(manager, PermRead, all)
	x.authz.Grant(manager, PermSubmit, all)
	x.env.Inventory.Add(clients.Item{ID: vinylID, Kind: "consumable", Unit: "m"})
	pi := x.env.Register(t, model.KindRaspberryPi, "paris")
	cut := x.env.Register(t, model.KindCutter, "paris")

	x.Expect(x.Call(http.MethodPost, "/v1/devices/"+pi.ID+"/jobs", member, map[string]any{"payload": map[string]any{"a": 1}}), http.StatusForbidden, nil)
	var j model.Job
	x.Expect(x.Call(http.MethodPost, "/v1/devices/"+pi.ID+"/jobs", member, map[string]any{"payload": map[string]any{"a": 1}, "project_id": projectID}), http.StatusCreated, &j)
	if j.Status != model.JobQueued || j.CreatedBy != member {
		t.Fatalf("job %+v", j)
	}
	x.Expect(x.Call(http.MethodPost, "/v1/devices/"+pi.ID+"/jobs", manager, map[string]any{}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/devices/"+cut.ID+"/logs", member, map[string]any{"notes": "x"}), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/devices/"+cut.ID+"/logs", manager, map[string]any{"consumables": []map[string]any{{"item_id": vinylID, "quantity": 1}}}), http.StatusCreated, &j)
	if j.Consumables[0].Status != model.StockDone {
		t.Fatalf("log %+v", j)
	}
	x.Expect(x.Call(http.MethodPost, "/v1/devices/jobs/"+j.ID+"/consume", manager, nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/devices/jobs/"+j.ID+"/consume", stranger, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/devices/jobs/bad", manager, nil), http.StatusNotFound, nil)
	var page listPage[model.Job]
	x.Expect(x.Call(http.MethodGet, "/v1/devices/jobs?device="+pi.ID+"&type=generic", member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("jobs %+v", page)
	}
}

func TestPrintRoutes(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(member, PermRead, all)
	x.authz.Grant(member, PermSubmit, all)
	x.authz.Grant(manager, PermRead, all)
	x.authz.Grant(manager, PermSubmit, all)
	x.authz.Grant(manager, PermUpdate, all)
	m := testenv.NewMoonraker(t)
	x.env.Inventory.Add(clients.Item{ID: vinylID, Kind: "consumable", Unit: "m"})
	d, err := x.env.Devices.SetMoonraker(testkit.As(manager), x.env.Register(t, model.KindPrinter3D, "paris"),
		device.MoonrakerInput{URL: m.URL, Enabled: true, FilamentItemID: vinylID})
	if err != nil {
		t.Fatal(err)
	}
	end := 1.70001e9
	m.Set("standby", moonraker.Job{JobID: "1", Filename: "a.gcode", Status: "completed", StartTime: 1.7e9, EndTime: &end, FilamentUsed: 2000})
	x.Expect(x.Call(http.MethodPost, "/v1/devices/"+d.ID+"/sync", manager, nil), http.StatusOK, nil)

	var page listPage[model.Print]
	x.Expect(x.Call(http.MethodGet, "/v1/devices/"+d.ID+"/prints?unattributed=true", member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("prints %+v", page)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/devices/"+d.ID+"/prints?status=lost", member, nil), http.StatusUnprocessableEntity, nil)
	id := page.Items[0].ID
	x.Expect(x.Call(http.MethodGet, "/v1/devices/prints/"+id, stranger, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/devices/prints/"+id, member, nil), http.StatusOK, nil)
	path := "/v1/devices/prints/" + id + "/attribution"
	x.Expect(x.Call(http.MethodPut, path, member, map[string]any{"user_id": "bad"}), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPut, path, member, map[string]any{"user_id": manager}), http.StatusForbidden, nil)
	var p model.Print
	x.Expect(x.Call(http.MethodPut, path, member, map[string]any{"user_id": member, "project_id": projectID, "consume_filament": true}), http.StatusOK, &p)
	if p.Stock == nil || p.Stock.Quantity != 2 || p.Stock.Status != model.StockDone {
		t.Fatalf("attributed %+v", p)
	}
	// Clearing or taking over the attribution of somebody else needs devices.device.update.
	x.authz.Grant(stranger, PermRead, all)
	x.authz.Grant(stranger, PermSubmit, all)
	for _, body := range []map[string]any{{}, {"user_id": stranger}, {"project_id": projectID}} {
		x.Expect(x.Call(http.MethodPut, path, stranger, body), http.StatusForbidden, nil)
	}
	x.Expect(x.Call(http.MethodPut, path, member, map[string]any{"project_id": projectID}), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodPut, path, stranger, map[string]any{"user_id": stranger}), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPut, path, member, map[string]any{}), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodPut, path, stranger, map[string]any{"user_id": stranger}), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodPut, path, manager, map[string]any{"user_id": member}), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/devices/prints/"+id+"/consume", member, nil), http.StatusConflict, nil)
}

func TestAttachmentDelegate(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(member, PermRead, all)
	x.authz.Grant(member, PermFileManage, authzclient.Scope{Projects: []string{projectID}})
	d := x.env.Register(t, model.KindEmbroidery, "paris")
	owner := model.DeviceARN("paris", d.ID).String()
	path := "/internal/v1/attachments/authorize"
	for _, body := range []map[string]any{
		{"owner": "atl:projects:paris:project/" + projectID, "action": "read"},
		{"owner": model.DeviceARN("lyon", d.ID).String(), "action": "read"},
		{"owner": model.FileARN("paris", d.ID).String(), "action": "read"},
	} {
		x.Expect(x.Call(http.MethodPost, path, member, body), http.StatusNotFound, nil)
	}
	x.Expect(x.Call(http.MethodPost, path, member, map[string]any{"owner": owner, "action": "read"}), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodPost, path, stranger, map[string]any{"owner": owner, "action": "read"}), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, path, member, map[string]any{"owner": owner, "action": "write"}), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, path, member, map[string]any{"owner": owner, "action": "write",
		"parents": []string{"atl:settings:paris:site/paris", "atl:projects:paris:project/" + projectID}}), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodPost, path, member, map[string]any{"owner": owner, "action": "delete"}), http.StatusUnprocessableEntity, nil)
}

// A label job waiting for a printer belongs to its site.
func TestUnassignedLabelJobIsCheckedOnItsSite(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(member, PermRead, authzclient.Scope{Sites: []string{"paris"}})
	x.authz.Grant(stranger, PermRead, authzclient.Scope{Sites: []string{"lyon"}})
	j, err := x.env.Jobs.LabelRequested(testenv.Service(), "ev-1", job.LabelRequest{ItemID: vinylID, SiteID: "paris"})
	if err != nil || j.DeviceID != "" {
		t.Fatalf("label job %+v %v", j, err)
	}
	for user, want := range map[string]int{member: http.StatusOK, stranger: http.StatusNotFound} {
		x.Expect(x.Call(http.MethodGet, "/v1/devices/jobs/"+j.ID, user, nil), want, nil)
		var page listPage[model.Job]
		x.Expect(x.Call(http.MethodGet, "/v1/devices/jobs", user, nil), http.StatusOK, &page)
		if visible := len(page.Items) == 1; visible != (want == http.StatusOK) {
			t.Fatalf("%s lists %+v", user, page)
		}
	}
}
