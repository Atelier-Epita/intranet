// Package testenv wires the sales services on a test MongoDB with fakes of the other services.
package testenv

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/dashboard"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Test users (Keycloak IDs).
const (
	Seller   = "00000000-0000-4000-8000-0000000000a1"
	Reader   = "00000000-0000-4000-8000-0000000000b2"
	Stranger = "00000000-0000-4000-8000-0000000000c3"
)

// PurgeDelay is the purge delay of the environment.
const PurgeDelay = 24 * time.Hour

// Env groups the services wired on a fresh database.
type Env struct {
	testkit.Outbox
	Store      *store.Store
	Catalog    *catalog.Service
	Promotions *promotion.Service
	Orders     *order.Service
	Production *production.Service
	Purchasing *purchasing.Service
	Dashboard  *dashboard.Service
	Stock      *stock.Service
	Inventory  *Inventory
	Finance    *Finance
	Projects   *Projects
	Clock      *testkit.Clock
}

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC))
	e := &Env{Outbox: testkit.Outbox{DB: db}, Store: st, Clock: clock, Finance: NewFinance(), Projects: &Projects{}, Inventory: NewInventory()}
	e.Catalog = &catalog.Service{Store: st, PurgeDelay: PurgeDelay, Clock: clock.Now}
	e.Promotions = &promotion.Service{Store: st, Clock: clock.Now}
	e.Orders = &order.Service{Store: st, Catalog: e.Catalog, Promotions: e.Promotions, Finance: e.Finance, Location: paris, Clock: clock.Now}
	e.Production = &production.Service{Store: st, Orders: e.Orders, Projects: e.Projects, PublicURL: "https://intranet.test", Clock: clock.Now}
	e.Dashboard = &dashboard.Service{Store: st, Clock: clock.Now}
	e.Purchasing = &purchasing.Service{Store: st, Production: e.Production, Purchases: e.Finance, Clock: clock.Now}
	e.Stock = &stock.Service{Store: st, Inventory: e.Inventory, Projects: e.Projects, Purchasing: e.Purchasing, Clock: clock.Now}
	return e
}
