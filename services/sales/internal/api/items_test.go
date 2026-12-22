package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

// TestAttachmentAuthorize: the files of a production item follow the project the item really has,
// whatever parents the caller names.
func TestAttachmentAuthorize(t *testing.T) {
	x := newHarness(t)
	o := x.hoodieOrder(t, 1)
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders/"+o.ID+"/project", testenv.Seller, nil), http.StatusCreated, &o)
	var items listPage[itemBody]
	x.expect(x.Call(http.MethodGet, "/v1/sales/items?order="+o.ID, testenv.Seller, nil), http.StatusOK, &items)
	item := "atl:sales:paris:item/" + items.Items[0].ID
	const own = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"
	for user, project := range map[string]string{"inside": o.ProjectID, "outside": own} {
		x.authz.Grant(user, PermItemRead, authzclient.Scope{Projects: []string{project}})
		x.authz.Grant(user, PermItemUpdate, authzclient.Scope{Projects: []string{project}})
	}
	for _, tc := range []struct {
		user, owner string
		want        int
	}{
		{"inside", item, http.StatusNoContent},
		{"outside", item, http.StatusForbidden},
		{"outside", "atl:sales:paris:item/" + ids.New(), http.StatusNotFound},
		{"inside", "atl:sales:lyon:item/" + items.Items[0].ID, http.StatusNotFound},
		{"inside", "atl:sales:*:product/" + ids.New(), http.StatusNotFound},
	} {
		for _, action := range []string{"read", "write"} {
			x.expect(x.Call(http.MethodPost, "/internal/v1/attachments/authorize", tc.user, map[string]any{"owner": tc.owner, "action": action,
				"parents": []string{"atl:projects:paris:project/" + own}}), tc.want, nil)
		}
	}
}
