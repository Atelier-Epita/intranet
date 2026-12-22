package api_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

type importReport struct {
	Valid  int `json:"valid"`
	Errors []struct {
		Line   int    `json:"line"`
		Column string `json:"column"`
	} `json:"errors"`
	Lines []struct {
		Line           int    `json:"line"`
		MemberID       string `json:"member_id"`
		ProvisioningID string `json:"provisioning_id"`
		Error          string `json:"error"`
	} `json:"lines"`
}

// TestImportReportsErrors: an error names its line and column, and nothing is imported.
func TestImportReportsErrors(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate)
	for column, csv := range map[string]string{
		"site":           "first_name,last_name,site\nAnne,Un,paris\nBob,Deux,Not a site\n",
		"personal_email": "first_name,last_name,personal_email\nAnne,Un,anne@perso.fr\nBob,Deux,nope\n",
	} {
		var rep importReport
		h.Expect(h.upload("/v1/members/import", admin, csv), http.StatusUnprocessableEntity, &rep)
		if len(rep.Errors) != 1 || rep.Errors[0].Line != 3 || rep.Errors[0].Column != column || rep.Valid != 0 {
			t.Errorf("%s: %+v", column, rep)
		}
	}
	if len(h.env.Workspace.Users) != 0 {
		t.Fatal("accounts created from an invalid file")
	}
}

// TestImportSurvivesFailures: each line reports its own outcome, with the provisioning to retry.
func TestImportSurvivesFailures(t *testing.T) {
	h := newHarness(t)
	h.grant(admin, api.PermCreate)
	const csv = "first_name,last_name\nAnne,Un\n"
	var rep importReport

	h.env.Directory.FailCreate = errors.New("down")
	h.Expect(h.upload("/v1/members/import", admin, csv), http.StatusOK, &rep)
	if len(rep.Lines) != 1 || rep.Lines[0].Error != "keycloak_failed" || rep.Lines[0].ProvisioningID == "" || rep.Lines[0].MemberID != "" {
		t.Fatalf("keycloak down: %+v", rep)
	}
	h.env.Directory.FailCreate = nil
	if res, err := h.env.Members.Retry(testenv.As(admin), rep.Lines[0].ProvisioningID); err != nil || res.Member == nil {
		t.Fatalf("retry: %v %+v", err, res)
	}

	rep = importReport{}
	h.env.Workspace.FailExists = errors.New("down")
	h.Expect(h.upload("/v1/members/import", admin, csv), http.StatusOK, &rep)
	if len(rep.Lines) != 1 || rep.Lines[0].Error != "unavailable" || rep.Lines[0].ProvisioningID != "" {
		t.Fatalf("workspace down: %+v", rep)
	}
}
