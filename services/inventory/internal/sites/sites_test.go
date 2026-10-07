package sites_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/inventory/internal/sites"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestSettings(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	if on, err := e.Sites.LowStockAlerts(ctx, "paris"); err != nil || on {
		t.Fatalf("alerts must be disabled by default: %v %v", on, err)
	}
	v, err := e.Sites.Put(ctx, sites.Settings{SiteID: "paris", LowStockAlerts: true})
	if err != nil || v.UpdatedAt.IsZero() {
		t.Fatal(err)
	}
	if on, _ := e.Sites.LowStockAlerts(ctx, "paris"); !on {
		t.Fatal("not enabled")
	}
	if sites.ARN("paris").String() != "atl:inventory:paris:item/*" {
		t.Fatal(sites.ARN("paris"))
	}
	if acts := e.Actions(t); len(acts) != 1 || acts[0] != "inventory.settings.update" {
		t.Fatal(acts)
	}
}
