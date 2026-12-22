package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
)

// TestAttachmentsOfDocuments: the files of quotes and invoices follow the project the document really
// has, whatever parents the caller names.
func TestAttachmentsOfDocuments(t *testing.T) {
	x := newHarness(t)
	cust := x.customer()
	mine := authzclient.Scope{Projects: []string{project}}
	for _, kind := range []string{"quote", "invoice"} {
		x.authz.Grant(member, "finance."+kind+".read", mine)
		x.authz.Grant(member, "finance."+kind+".update", mine)
		create := func(projectID string) string {
			body := map[string]any{"site_id": "paris", "project_id": projectID, "customer_id": cust, "lines": lines()}
			if kind == "quote" {
				body["valid_until"] = "2026-12-31"
			}
			return x.do(http.MethodPost, "/v1/finance/"+kind+"s", treasurer, body, http.StatusCreated)["id"].(string)
		}
		inside, outside, orphan := create(project), create("01J9ZQ3V5W6X7Y8Z9A0B1C2D3F"), create("")
		owner := "atl:finance:paris:" + kind + "/"
		for _, tc := range []struct {
			name, user, owner string
			want              int
		}{
			{"project member", member, owner + inside, http.StatusNoContent},
			{"other project", member, owner + outside, http.StatusForbidden},
			{"no project", member, owner + orphan, http.StatusForbidden},
			{"unknown", member, owner + ids.New(), http.StatusNotFound},
			{"other site", member, "atl:finance:lyon:" + kind + "/" + inside, http.StatusNotFound},
			{"stranger", stranger, owner + inside, http.StatusForbidden},
		} {
			for _, action := range []string{"read", "write"} {
				w := x.Call(http.MethodPost, "/internal/v1/attachments/authorize", tc.user, map[string]any{"owner": tc.owner,
					"action": action, "parents": []string{"atl:projects:paris:project/" + project}})
				if w.Code != tc.want {
					t.Errorf("%s: %s, %s: %d %s", kind, tc.name, action, w.Code, w.Body)
				}
			}
		}
	}
}
