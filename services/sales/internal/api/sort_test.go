package api

import (
	"fmt"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

func TestSortedLists(t *testing.T) {
	x := newHarness(t)
	category := "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"
	insert := func(c *mongo.Collection) {
		t.Helper()
		docs := []any{}
		for i, name := range []string{"bois", "Âtre", "Clou"} {
			docs = append(docs, bson.M{"_id": fmt.Sprintf("01J9ZQ3V5W6X7Y8Z9A0B1C2D%02d", i), "site_id": "paris", "name": name,
				"number": fmt.Sprint("CMD-", 9-i), "sku": name, "sku_keys": bson.A{name}, "code_key": name, "status": "draft", "kind": "good",
				"active": i == 1, "category_id": category, "position": 3 - i, "delivery_date": fmt.Sprint("2026-01-0", i+1),
				"totals": bson.M{"gross_cents": int64(100 * i)}, "created_at": time.Date(2026-i, 1, 1, 0, 0, 0, 0, time.UTC)})
		}
		if _, err := c.InsertMany(t.Context(), docs); err != nil {
			t.Fatal(err)
		}
	}
	insert(x.env.Store.Orders)
	insert(x.env.Store.Promotions)
	insert(x.env.Store.Products)
	for path, sorts := range map[string]pagination.Sortable{
		"orders": order.Sorts, "promotions": promotion.Sorts, "products": catalog.ProductSorts,
		"products?category=" + category: catalog.ProductSorts, // instead of the position
	} {
		testkit.CheckSorts(t, x.API, testenv.Seller, "/v1/sales/"+path, sorts)
	}
	if _, err := x.env.Store.Products.UpdateMany(t.Context(), bson.D{}, bson.D{{Key: "$unset", Value: bson.D{{Key: "category_id", Value: ""}}}}); err != nil {
		t.Fatal(err)
	}
	testkit.CheckSorts(t, x.API, testenv.Seller, "/v1/sales/products?category=none", catalog.ProductSorts)
}
