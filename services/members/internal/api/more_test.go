package api_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
	"github.com/Atelier-Epita/intranet/services/members/internal/owndata"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

var errNow = errors.New("provider down")

func TestStatusesAndMandates(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate, api.PermUpdate, api.PermStatus)
	jean := h.create(member.Input{FirstName: "Jean", LastName: "Valjean"})

	var sts page[membership.Status]
	h.Expect(h.Call(http.MethodGet, "/v1/members/statuses", "u2", nil), http.StatusOK, &sts)
	if len(sts.Items) != 5 {
		t.Fatalf("statuses: %d", len(sts.Items))
	}
	var st membership.Status
	h.Expect(h.Call(http.MethodPost, "/v1/members/statuses", "u2", map[string]any{"key": "invite", "label": "Invité"}), http.StatusForbidden, nil)
	h.Expect(h.Call(http.MethodPost, "/v1/members/statuses", admin, map[string]any{"key": "invite", "label": "Invité"}), http.StatusCreated, &st)
	h.Expect(h.Call(http.MethodPatch, "/v1/members/statuses/"+st.ID, admin, map[string]any{"auto_renew": true}), http.StatusOK, &st)
	if !st.AutoRenew {
		t.Fatal("patch status")
	}
	h.Expect(h.Call(http.MethodDelete, "/v1/members/statuses/"+st.ID, admin, nil), http.StatusNoContent, nil)
	h.Expect(h.Call(http.MethodDelete, "/v1/members/statuses/"+st.ID, admin, nil), http.StatusNotFound, nil)

	var m membership.Mandate
	body := map[string]string{"position": "Président", "starts_on": "2026-09-01"}
	h.Expect(h.Call(http.MethodPost, "/v1/members/"+jean.ID+"/mandates", "u2", body), http.StatusForbidden, nil)
	h.Expect(h.Call(http.MethodPost, "/v1/members/"+jean.ID+"/mandates", admin, body), http.StatusCreated, &m)
	h.Expect(h.Call(http.MethodPost, "/v1/members/"+jean.ID+"/mandates", admin, map[string]string{"position": "x"}), http.StatusUnprocessableEntity, nil)
	body["ends_on"] = "2027-08-31"
	h.Expect(h.Call(http.MethodPut, "/v1/members/"+jean.ID+"/mandates/"+m.ID, admin, body), http.StatusOK, &m)
	if m.EndsOn != "2027-08-31" {
		t.Fatal("update mandate")
	}
	var ms page[membership.Mandate]
	h.Expect(h.Call(http.MethodGet, "/v1/members/"+jean.ID+"/mandates", jean.ID, nil), http.StatusOK, &ms)
	if len(ms.Items) != 1 {
		t.Fatal("list mandates")
	}
	h.Expect(h.Call(http.MethodDelete, "/v1/members/"+jean.ID+"/mandates/"+m.ID, admin, nil), http.StatusNoContent, nil)
}

func TestTrainingsAndExport(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate, api.PermTraining, api.PermValidate, api.PermDelete)
	jean := h.create(member.Input{FirstName: "Jean", LastName: "Moulin"})

	var tt training.Type
	in := map[string]any{"name": "Laser", "validity_days": 365, "site": "paris", "tool_ids": []string{"laser-1"}}
	h.Expect(h.Call(http.MethodPost, "/v1/members/training-types", "u2", in), http.StatusForbidden, nil)
	h.Expect(h.Call(http.MethodPost, "/v1/members/training-types", admin, in), http.StatusCreated, &tt)
	h.Expect(h.Call(http.MethodGet, "/v1/members/training-types/"+tt.ID, "u2", nil), http.StatusOK, nil)
	h.Expect(h.Call(http.MethodGet, "/v1/members/training-types", "u2", nil), http.StatusOK, nil)
	in["name"] = "Découpe laser"
	h.Expect(h.Call(http.MethodPut, "/v1/members/training-types/"+tt.ID, admin, in), http.StatusOK, &tt)
	h.Expect(h.Call(http.MethodPut, "/v1/members/training-types/nope", admin, in), http.StatusNotFound, nil)

	var v training.ValidationView
	vb := map[string]string{"training_id": tt.ID}
	h.Expect(h.Call(http.MethodPost, "/v1/members/"+jean.ID+"/trainings", "u2", vb), http.StatusForbidden, nil)
	h.Expect(h.Call(http.MethodPost, "/v1/members/"+jean.ID+"/trainings", admin, vb), http.StatusCreated, &v)
	h.Expect(h.Call(http.MethodPost, "/v1/members/"+jean.ID+"/trainings", admin, map[string]string{"training_id": "nope"}), http.StatusNotFound, nil)
	h.Expect(h.Call(http.MethodPost, "/v1/members/nope/trainings", admin, vb), http.StatusNotFound, nil)
	var vs page[training.ValidationView]
	h.Expect(h.Call(http.MethodGet, "/v1/members/"+jean.ID+"/trainings", jean.ID, nil), http.StatusOK, &vs)
	if len(vs.Items) != 1 || vs.Items[0].TrainingName != "Découpe laser" {
		t.Fatalf("member trainings: %+v", vs)
	}
	h.Expect(h.Call(http.MethodGet, "/v1/members/trainings/expiring?within=8780h", admin, nil), http.StatusOK, &vs)
	if len(vs.Items) != 1 {
		t.Fatal("expiring")
	}
	h.Expect(h.Call(http.MethodGet, "/v1/members/trainings/expiring?within=x", admin, nil), http.StatusBadRequest, nil)
	h.Expect(h.Call(http.MethodGet, "/v1/members/trainings/expiring", "u2", nil), http.StatusForbidden, nil)

	// GDPR export: only the requester's data, without other people's identifiers.
	w := h.Call(http.MethodGet, "/v1/members/me/export", jean.ID, nil)
	var exp api.Export
	h.Expect(w, http.StatusOK, &exp)
	if exp.Profile.ID != jean.ID || exp.Profile.Private == nil || len(exp.Trainings) != 1 || len(exp.Terms) != 1 ||
		strings.Contains(w.Body.String(), admin) {
		t.Fatalf("gdpr export: %s", w.Body)
	}
	if exp.Services["projects"].Status != owndata.Complete || !strings.Contains(w.Body.String(), "Vélos") ||
		exp.Services["logins"].Status != owndata.Unavailable || exp.NotIncluded == nil || len(exp.NotIncluded) != 0 {
		t.Errorf("data of the other services: %+v", exp.Services)
	}
	h.Expect(h.Call(http.MethodGet, "/v1/members/me/export", "unknown", nil), http.StatusNotFound, nil)

	h.Expect(h.Call(http.MethodDelete, "/v1/members/"+jean.ID+"/trainings/"+v.ID, "u2", nil), http.StatusForbidden, nil)
	h.Expect(h.Call(http.MethodDelete, "/v1/members/"+jean.ID+"/trainings/"+v.ID, admin, nil), http.StatusNoContent, nil)
	h.Expect(h.Call(http.MethodDelete, "/v1/members/"+jean.ID+"/trainings/nope", admin, nil), http.StatusNotFound, nil)
	h.Expect(h.Call(http.MethodDelete, "/v1/members/training-types/"+tt.ID, admin, nil), http.StatusNoContent, nil)
	h.Expect(h.Call(http.MethodDelete, "/v1/members/"+jean.ID, admin, nil), http.StatusOK, nil)
	h.Expect(h.Call(http.MethodPost, "/v1/members/"+jean.ID+"/trainings", admin, vb), http.StatusConflict, nil)
}

// TestExpiringTrainingsScope checks that validators only see the trainings they may validate.
func TestExpiringTrainingsScope(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate, api.PermTraining, api.PermValidate)
	jean := h.create(member.Input{FirstName: "Jean", LastName: "Moulin"})
	types := map[string]training.Type{}
	for name, site := range map[string]string{"paris": "paris", "lyon": "lyon", "global": ""} {
		var tt training.Type
		h.Expect(h.Call(http.MethodPost, "/v1/members/training-types", admin,
			training.TypeInput{Name: name, Site: site, ValidityDays: 10}), http.StatusCreated, &tt)
		h.Expect(h.Call(http.MethodPost, "/v1/members/"+jean.ID+"/trainings", admin, map[string]string{"training_id": tt.ID}),
			http.StatusCreated, nil)
		types[name] = tt
	}
	for name, tc := range map[string]struct {
		scope authzclient.Scope
		want  []string
	}{
		"all":     {authzclient.Scope{All: true}, []string{"global", "lyon", "paris"}},
		"site":    {authzclient.Scope{Sites: []string{"paris"}}, []string{"paris"}},
		"type":    {authzclient.Scope{IDs: []string{types["global"].ID}}, []string{"global"}},
		"both":    {authzclient.Scope{Sites: []string{"lyon"}, IDs: []string{types["global"].ID}}, []string{"global", "lyon"}},
		"project": {authzclient.Scope{Projects: []string{"p1"}}, nil},
	} {
		h.authz.Grant("validator", api.PermValidate, tc.scope)
		var got []string
		// Pages of one item: the filter must apply before the limit.
		for cursor, first := "", true; first || cursor != ""; first = false {
			var p page[training.ValidationView]
			h.Expect(h.Call(http.MethodGet, "/v1/members/trainings/expiring?limit=1&cursor="+cursor, "validator", nil), http.StatusOK, &p)
			for _, v := range p.Items {
				got = append(got, v.TrainingName)
			}
			cursor = p.NextCursor
		}
		slices.Sort(got)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}

func TestBulkAndCSV(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate, api.PermRead, api.PermUpdate, api.PermDelete, api.PermExport)
	a := h.create(member.Input{FirstName: "Anne", LastName: "Un"})
	b := h.create(member.Input{FirstName: "Bob", LastName: "Deux"})

	var out struct {
		Results []struct {
			ID    string `json:"id"`
			OK    bool   `json:"ok"`
			Error string `json:"error"`
		} `json:"results"`
	}
	h.Expect(h.Call(http.MethodPost, "/v1/members/bulk", admin, map[string]any{"ids": []string{a.ID, b.ID, "nope"},
		"action": "update", "status": "alumni", "poles": []string{"bike"}}), http.StatusOK, &out)
	if !out.Results[0].OK || !out.Results[1].OK || out.Results[2].Error != "member_not_found" {
		t.Fatalf("bulk update: %+v", out)
	}
	h.Expect(h.Call(http.MethodPost, "/v1/members/bulk", "u2", map[string]any{"ids": []string{a.ID}, "action": "delete"}), http.StatusOK, &out)
	if out.Results[0].Error != "forbidden" {
		t.Fatalf("bulk forbidden: %+v", out)
	}
	h.Expect(h.Call(http.MethodPost, "/v1/members/bulk", admin, map[string]any{"ids": []string{a.ID}, "action": "delete"}), http.StatusOK, &out)
	h.Expect(h.Call(http.MethodPost, "/v1/members/bulk", admin, map[string]any{"ids": []string{a.ID}, "action": "restore"}), http.StatusOK, &out)
	if !out.Results[0].OK {
		t.Fatalf("bulk restore: %+v", out)
	}
	h.Expect(h.Call(http.MethodPost, "/v1/members/bulk", admin, map[string]any{"ids": []string{a.ID}, "action": "update"}), http.StatusUnprocessableEntity, nil)
	h.Expect(h.Call(http.MethodPost, "/v1/members/bulk", admin, map[string]any{"ids": []string{a.ID}, "action": "update", "poles": []string{"x"}}), http.StatusUnprocessableEntity, nil)
	h.Expect(h.Call(http.MethodPost, "/v1/members/bulk", admin, map[string]any{"ids": []string{}, "action": "x"}), http.StatusUnprocessableEntity, nil)

	w := h.Call(http.MethodGet, "/v1/members/export.csv", admin, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "first_name,last_name") || !strings.Contains(w.Body.String(), "bike") {
		t.Fatalf("export: %d %s", w.Code, w.Body)
	}
	h.Expect(h.Call(http.MethodGet, "/v1/members/export.csv", "u2", nil), http.StatusForbidden, nil)
	if n := len(h.env.Audits(t, api.PermExport)); n != 1 {
		t.Fatalf("export audited %d times", n)
	}

	valid := "first_name;last_name;personal_email;phone;poles;site;status\nClara;Trois;c@perso.fr;0600000000;tech|bike;paris;active\nDan;Quatre;;;;;\n"
	var rep struct {
		DryRun bool              `json:"dry_run"`
		Valid  int               `json:"valid"`
		Errors []json.RawMessage `json:"errors"`
		Lines  []struct {
			Line     int    `json:"line"`
			MemberID string `json:"member_id"`
		} `json:"lines"`
	}
	h.Expect(h.upload("/v1/members/import?dry_run=true", admin, valid), http.StatusOK, &rep)
	if !rep.DryRun || rep.Valid != 2 || len(rep.Lines) != 0 {
		t.Fatalf("dry run: %+v", rep)
	}
	invalid := "first_name,last_name,personal_email,poles,status\n,X,,,\nEve,Cinq,bad-mail,cuisine,nope\nFay,Six,,,\n"
	h.Expect(h.upload("/v1/members/import", admin, invalid), http.StatusUnprocessableEntity, &rep)
	if len(rep.Errors) < 3 {
		t.Fatalf("errors: %+v", rep)
	}
	h.Expect(h.upload("/v1/members/import", admin, valid), http.StatusOK, &rep)
	if len(rep.Lines) != 2 || rep.Lines[1].Line != 3 || rep.Lines[0].MemberID == "" {
		t.Fatalf("import: %+v", rep)
	}
	h.Expect(h.upload("/v1/members/import", admin, ""), http.StatusBadRequest, nil)
	h.Expect(h.upload("/v1/members/import", admin, "\"unterminated"), http.StatusBadRequest, nil)
	h.Expect(h.upload("/v1/members/import", "u2", valid), http.StatusForbidden, nil)
	h.Expect(h.upload("/v1/members/import", admin, "first_name\nx\n"), http.StatusUnprocessableEntity, nil)
	big := "first_name,last_name\n" + strings.Repeat("a,b\n", 501)
	h.Expect(h.upload("/v1/members/import", admin, big), http.StatusBadRequest, nil)
}
