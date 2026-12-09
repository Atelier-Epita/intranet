// Package testenv builds a sales environment on a test MongoDB with a fake authorizer.
package testenv

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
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
	Clock      *Clock
}

// Clock is a settable time source.
type Clock struct {
	mu sync.Mutex
	T  time.Time
}

// Now returns the clock time.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.T
}

// Advance moves the clock forward.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.T = c.T.Add(d)
}

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	clock := &Clock{T: time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)}
	e := &Env{Store: st, Clock: clock, Catalog: &catalog.Service{Store: st, PurgeDelay: PurgeDelay, Now: clock.Now},
		Promotions: &promotion.Service{Store: st, Now: clock.Now}, Finance: NewFinance(), Projects: &Projects{}, Inventory: NewInventory()}
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	e.Orders = &order.Service{Store: st, Catalog: e.Catalog, Promotions: e.Promotions, Finance: e.Finance, Location: paris, Now: clock.Now}
	e.Production = &production.Service{Store: st, Orders: e.Orders, Catalog: e.Catalog, Projects: e.Projects,
		PublicURL: "https://intranet.test", Now: clock.Now}
	e.Dashboard = &dashboard.Service{Store: st, Now: clock.Now}
	e.Purchasing = &purchasing.Service{Store: st, Production: e.Production, Purchases: e.Finance, Now: clock.Now}
	e.Stock = &stock.Service{Store: st, Inventory: e.Inventory, Needs: e.Projects, Links: e.Purchasing, Now: clock.Now}
	return e
}

// As returns ctx carrying a user principal.
func As(userID string) context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser, RequestID: "req-1"})
}
