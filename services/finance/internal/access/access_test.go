package access_test

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
)

func TestIdentifiers(t *testing.T) {
	if got := access.ARN(access.TypeInvoice, "paris", "I1").String(); got != "atl:finance:paris:invoice/I1" {
		t.Fatalf("arn %s", got)
	}
	if got := access.Collection(access.TypePayment, "paris").String(); got != "atl:finance:paris:payment/*" {
		t.Fatalf("collection %s", got)
	}
	if ps := access.Parents("paris", ""); len(ps) != 1 || ps[0].String() != access.SiteARN("paris").String() {
		t.Fatalf("parents %v", ps)
	}
	if ps := access.Parents("paris", "P1"); len(ps) != 2 || ps[1].String() != access.ProjectARN("paris", "P1").String() {
		t.Fatalf("project parents %v", ps)
	}
	for site, ok := range map[string]bool{"paris": true, "le-kb_2": true, "": false, "Paris": false, "-x": false} {
		if access.ValidSite(site) != ok {
			t.Fatalf("site %q", site)
		}
	}
}

func TestScopeFilter(t *testing.T) {
	if access.ScopeFilter(authzclient.Scope{All: true}) != nil {
		t.Fatal("global scope filtered")
	}
	none := access.ScopeFilter(authzclient.Scope{})
	if len(none) != 1 || none[0].Key != "_id" {
		t.Fatalf("empty scope %v", none)
	}
	own := bson.D{{Key: "requested_by", Value: "u"}}
	f := access.ScopeFilter(authzclient.Scope{Sites: []string{"paris"}, Projects: []string{"P"}, IDs: []string{"X"}}, own)
	if len(f) != 1 || f[0].Key != "$or" || len(f[0].Value.(bson.A)) != 4 {
		t.Fatalf("scope %v", f)
	}
	if f := access.ScopeFilter(authzclient.Scope{}, own); len(f[0].Value.(bson.A)) != 1 {
		t.Fatalf("own only %v", f)
	}
}
