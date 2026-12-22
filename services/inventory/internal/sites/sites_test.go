package sites_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/inventory/internal/sites"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestSettings(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	if s, err := e.Sites.Get(ctx, "paris"); err != nil || s.LowStockAlerts {
		t.Fatalf("alerts must be disabled by default: %+v %v", s, err)
	}
	v, err := e.Sites.Put(ctx, sites.Settings{SiteID: "paris", LowStockAlerts: true})
	if err != nil || v.UpdatedAt.IsZero() {
		t.Fatal(err)
	}
	if s, _ := e.Sites.Get(ctx, "paris"); !s.LowStockAlerts {
		t.Fatal("not enabled")
	}
	if as := e.Audits(t, "inventory.settings.update"); len(as) != 1 || as[0].Resource != "atl:inventory:paris:item/*" {
		t.Fatal(as)
	}
}
