package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/job"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

const itemID = "01J0000000000000000000TEMX"

func TestAgentRoutes(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(manager, PermUpdate, all)
	x.authz.Grant(manager, PermRead, all)
	pr := x.env.Register(t, model.KindLabelPrinter, "paris")
	other := x.env.Register(t, model.KindLabelPrinter, "paris")

	x.Expect(x.Call(http.MethodPost, "/v1/devices/agent/heartbeat", manager, nil), http.StatusForbidden, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/devices/agent/heartbeat", "k@"+"01J0000000000000000000NNNN", nil), http.StatusUnauthorized, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/devices/agent/heartbeat", "stale@"+pr.ID, nil), http.StatusUnauthorized, nil)
	x.Expect(x.agent(http.MethodGet, "/v1/devices", pr, nil), http.StatusForbidden, nil)
	x.Expect(x.agent(http.MethodPost, "/v1/devices/agent/heartbeat", pr, map[string]any{"status": "asleep"}), http.StatusUnprocessableEntity, nil)
	var hb struct {
		Device   map[string]string `json:"device"`
		PollWait int               `json:"poll_wait_s"`
	}
	x.Expect(x.agent(http.MethodPost, "/v1/devices/agent/heartbeat", pr, map[string]any{"metadata": map[string]string{"agent_version": "0.1"}}), http.StatusOK, &hb)
	if hb.Device["id"] != pr.ID || hb.PollWait != 30 || x.env.Reload(t, pr.ID).Status != model.StatusOnline {
		t.Fatalf("heartbeat %+v", hb)
	}
	x.Expect(x.agent(http.MethodPost, "/v1/devices/agent/heartbeat", other, nil), http.StatusOK, nil)

	x.env.Inventory.Add(clients.Item{ID: itemID, Kind: "tool"})
	lj, err := x.env.Jobs.LabelRequested(testenv.Service(), "ev-1", job.LabelRequest{ItemID: itemID, SiteID: "paris", PrinterID: pr.ID, Template: "small"})
	if err != nil || lj.DeviceID != pr.ID {
		t.Fatalf("label job %+v %v", lj, err)
	}
	x.Expect(x.agent(http.MethodGet, "/v1/devices/agent/jobs?wait=99", pr, nil), http.StatusUnprocessableEntity, nil)
	x.Expect(x.agent(http.MethodGet, "/v1/devices/agent/jobs?limit=x", pr, nil), http.StatusUnprocessableEntity, nil)
	var jobs listPage[model.Job]
	x.Expect(x.agent(http.MethodGet, "/v1/devices/agent/jobs?wait=1&limit=5", pr, nil), http.StatusOK, &jobs)
	if len(jobs.Items) != 1 || jobs.Items[0].Payload["label_url"] != job.LabelURL(lj.ID) {
		t.Fatalf("jobs %+v", jobs)
	}
	base := "/v1/devices/agent/jobs/" + lj.ID
	x.Expect(x.agent(http.MethodGet, base+"/label.svg", other, nil), http.StatusNotFound, nil)
	if w := x.agent(http.MethodGet, base+"/label.svg", pr, nil); w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("label: %d %s", w.Code, w.Body)
	} else if !strings.Contains(w.Body.String(), `data-template="small"`) {
		t.Fatal("agent did not render the queued template")
	}
	x.env.Inventory.ItemErr = problem.Unavailable("down")
	x.Expect(x.agent(http.MethodGet, base+"/label.svg", pr, nil), http.StatusBadGateway, nil)
	x.env.Inventory.ItemErr = nil
	x.Expect(x.agent(http.MethodPost, base+"/ack", other, nil), http.StatusNotFound, nil)
	x.Expect(x.agent(http.MethodPost, base+"/ack", pr, nil), http.StatusOK, nil)
	x.Expect(x.agent(http.MethodPost, base+"/done", pr, map[string]any{"result": map[string]any{"copies": 2}}), http.StatusOK, nil)
	x.Expect(x.agent(http.MethodPost, base+"/fail", pr, map[string]any{"error": "late"}), http.StatusConflict, nil)

	// Retry from the queue view, then the agent fails it.
	x.Expect(x.Call(http.MethodPost, "/v1/devices/jobs/"+lj.ID+"/retry", manager, nil), http.StatusConflict, nil)
	j2, _ := x.env.Jobs.LabelRequested(testenv.Service(), "ev-2", job.LabelRequest{ItemID: "01J0000000000000000000GNNE", SiteID: "paris", PrinterID: pr.ID})
	x.Expect(x.agent(http.MethodGet, "/v1/devices/agent/jobs", pr, nil), http.StatusOK, nil)
	x.Expect(x.agent(http.MethodGet, "/v1/devices/agent/jobs/"+j2.ID+"/label.svg", pr, nil), http.StatusNotFound, nil)
	x.Expect(x.agent(http.MethodPost, "/v1/devices/agent/jobs/"+j2.ID+"/fail", pr, map[string]any{"error": "paper out"}), http.StatusOK, nil)
	var retried model.Job
	x.Expect(x.Call(http.MethodPost, "/v1/devices/jobs/"+j2.ID+"/retry", manager, nil), http.StatusOK, &retried)
	if retried.Status != model.JobQueued {
		t.Fatalf("retried %+v", retried)
	}
	x.Expect(x.Call(http.MethodPost, "/v1/devices/jobs/"+j2.ID+"/cancel", manager, nil), http.StatusOK, nil)

	var queue listPage[model.Job]
	x.Expect(x.Call(http.MethodGet, "/v1/devices/jobs?type=label&status=done,cancelled&site=paris", manager, nil), http.StatusOK, &queue)
	if len(queue.Items) != 2 {
		t.Fatalf("queue %+v", queue)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/devices/jobs?status=lost", manager, nil), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/devices/jobs/"+lj.ID, manager, nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/devices/jobs/"+lj.ID, stranger, nil), http.StatusNotFound, nil)
	x.authz.Grant(member, PermRead, authzclient.Scope{IDs: []string{other.ID}})
	x.Expect(x.Call(http.MethodGet, "/v1/devices/jobs/"+lj.ID, member, nil), http.StatusNotFound, nil)
	x.Expect(x.Call(http.MethodPost, "/v1/devices/jobs/"+lj.ID+"/cancel", member, nil), http.StatusNotFound, nil)

	x.Expect(x.Call(http.MethodPatch, "/v1/devices/"+pr.ID, manager, map[string]any{"disabled": true}), http.StatusOK, nil)
	x.Expect(x.agent(http.MethodPost, "/v1/devices/agent/heartbeat", pr, nil), http.StatusForbidden, nil)
}

func TestAgentRendersLabelsOfTheirSource(t *testing.T) {
	x := newHarness(t)
	pr := x.env.Register(t, model.KindLabelPrinter, "paris")
	x.Expect(x.agent(http.MethodPost, "/v1/devices/agent/heartbeat", pr, nil), http.StatusOK, nil)
	// Production items were printed by sales before projects owned them, with the same IDs.
	for source, renderer := range map[string]string{"projects": "projects", "sales": "projects", "location": "location"} {
		lj, err := x.env.Jobs.LabelRequested(testenv.Service(), "ev-"+source, job.LabelRequest{ItemID: itemID, SiteID: "paris", PrinterID: pr.ID,
			Template: "large", Source: source})
		if err != nil || lj.Payload["source"] != source {
			t.Fatalf("%s label job %+v %v", source, lj, err)
		}
		w := x.agent(http.MethodGet, "/v1/devices/agent/jobs/"+lj.ID+"/label.svg", pr, nil)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `data-source="`+renderer+`"`) || !strings.Contains(w.Body.String(), `data-template="large"`) {
			t.Fatalf("%s label: %d %s", source, w.Code, w.Body)
		}
	}
}
