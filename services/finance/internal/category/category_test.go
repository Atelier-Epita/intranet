package category_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestServiceSeedListCreate(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	if err := e.Categories.Seed(ctx); err != nil {
		t.Fatalf("reseed: %v", err)
	}
	list, err := e.Categories.List(ctx)
	if err != nil || len(list) != len(category.Defaults) {
		t.Fatalf("list %d %v, want %d", len(list), err, len(category.Defaults))
	}
	if ok, err := e.Categories.Exists(ctx, category.Defaults[0].ID); !ok || err != nil {
		t.Fatalf("exists %v %v", ok, err)
	}
	if ok, _ := e.Categories.Exists(ctx, "nope"); ok {
		t.Fatal("unknown category exists")
	}
	c, err := e.Categories.Create(ctx, category.Input{Group: " Divers ", Name: " Atelier ", Direction: category.Both})
	if err != nil || c.Name != "Atelier" || c.Group != "Divers" || c.System || c.CreatedBy != testenv.Treasurer {
		t.Fatalf("create %v %+v", err, c)
	}
	if _, err := e.Categories.Create(ctx, category.Input{Group: "Divers", Name: "Atelier", Direction: category.Debit}); problem.From(err).Code != "category_exists" {
		t.Fatalf("duplicate: %v", err)
	}
	if _, err := e.Categories.Create(ctx, category.Input{Direction: "x"}); problem.From(err).Code != "validation_failed" {
		t.Fatalf("invalid: %v", err)
	}
}

func TestServiceStoreDown(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	if err := e.Store.DB.Drop(ctx); err != nil {
		t.Fatal(err)
	}
	e.Store.Client.Disconnect(ctx) //nolint:errcheck
	svc := &category.Service{Store: e.Store}
	if err := svc.Seed(ctx); problem.From(err).Status != 503 {
		t.Fatalf("seed %v", err)
	}
	if _, err := svc.List(ctx); problem.From(err).Status != 503 {
		t.Fatalf("list %v", err)
	}
	if _, err := svc.Exists(ctx, "x"); problem.From(err).Status != 503 {
		t.Fatalf("exists %v", err)
	}
	if _, err := svc.Create(ctx, category.Input{Group: "g", Name: "n", Direction: category.Debit}); problem.From(err).Status != 503 {
		t.Fatalf("create %v", err)
	}
}
