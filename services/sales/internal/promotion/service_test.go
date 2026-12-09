package promotion_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

var ctx = testenv.As(testenv.Seller)

func field(t *testing.T, err error, key, want string) {
	t.Helper()
	if got := problem.From(err).Fields[key]; got != want {
		t.Fatalf("field %s = %q, want %q (%v)", key, got, want, err)
	}
}

func valid() promotion.Input {
	return promotion.Input{Name: " Rentrée ", Code: " rentree10 ", Kind: promotion.KindPercent, Value: 1000, Scope: promotion.ScopeOrder, Active: true}
}

func TestLifecycle(t *testing.T) {
	e := testenv.New(t)
	p, err := e.Promotions.Create(ctx, valid())
	if err != nil || p.Name != "Rentrée" || p.Code != "RENTREE10" || p.Stacking != promotion.Exclusive || p.Version != 1 ||
		p.CreatedBy != testenv.Seller || len(p.ProductIDs) != 0 {
		t.Fatalf("create %+v %v", p, err)
	}
	if len(e.Audits(t, "sales.promotion.create")) != 1 || len(e.Published(t, "sales.promotion.v1", "sales.promotion.created")) != 1 {
		t.Fatal("create not audited or published")
	}
	if _, err := e.Promotions.Create(ctx, valid()); problem.From(err).Code != "promotion_exists" {
		t.Fatalf("duplicate code: %v", err)
	}
	byCode, err := e.Promotions.ByCode(ctx, "rentree10 ")
	if err != nil || byCode.ID != p.ID {
		t.Fatalf("by code %v", err)
	}
	if _, err := e.Promotions.ByCode(ctx, " "); problem.From(err).Code != "promotion_not_found" {
		t.Fatal("blank code")
	}

	in := valid()
	in.Code, in.Kind, in.Value, in.Scope, in.Active = "", promotion.KindFixed, 500, promotion.ScopeLine, false
	p2, err := e.Promotions.Update(ctx, p, in)
	if err != nil || p2.Version != 2 || p2.CodeKey != "" || p2.Active {
		t.Fatalf("update %+v %v", p2, err)
	}
	if _, err := e.Promotions.ByCode(ctx, "RENTREE10"); err == nil {
		t.Fatal("code kept after the update")
	}
	if _, err := e.Promotions.Update(ctx, p, in); problem.From(err).Code != "concurrent_modification" {
		t.Fatalf("stale update: %v", err)
	}

	if err := e.Promotions.Delete(ctx, p2); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Promotions.Load(ctx, p.ID, false); problem.From(err).Code != "promotion_not_found" {
		t.Fatal("deleted promotion loaded")
	}
	deleted, err := e.Promotions.Load(ctx, p.ID, true)
	if err != nil || deleted.DeletedAt == nil {
		t.Fatalf("load deleted: %v", err)
	}
	if _, err := e.Promotions.Load(ctx, "bad", true); problem.From(err).Code != "promotion_not_found" {
		t.Fatal("bad id")
	}
	if p3, err := e.Promotions.Restore(ctx, deleted); err != nil || p3.DeletedAt != nil {
		t.Fatalf("restore %v", err)
	}
}

func TestCodeIsFreedOnDeleteAndRestoreConflicts(t *testing.T) {
	e := testenv.New(t)
	p, _ := e.Promotions.Create(ctx, valid())
	if err := e.Promotions.Delete(ctx, p); err != nil {
		t.Fatal(err)
	}
	other, err := e.Promotions.Create(ctx, valid())
	if err != nil {
		t.Fatalf("code reused after the delete: %v", err)
	}
	deleted, _ := e.Promotions.Load(ctx, p.ID, true)
	if _, err := e.Promotions.Restore(ctx, deleted); problem.From(err).Code != "promotion_exists" {
		t.Fatalf("restore over a reused code: %v", err)
	}
	_ = other
}

func TestValidation(t *testing.T) {
	e := testenv.New(t)
	cases := map[string]func(*promotion.Input){
		"name":            func(in *promotion.Input) { in.Name = " " },
		"code":            func(in *promotion.Input) { in.Code = "a b" },
		"kind":            func(in *promotion.Input) { in.Kind = "gift" },
		"value":           func(in *promotion.Input) { in.Value = 10_001 },
		"scope":           func(in *promotion.Input) { in.Scope = "cart" },
		"product_ids":     func(in *promotion.Input) { in.Scope = promotion.ScopeProduct },
		"category_ids":    func(in *promotion.Input) { in.Scope = promotion.ScopeCategory; in.CategoryIDs = []string{"x"} },
		"starts_on":       func(in *promotion.Input) { in.StartsOn = "2026-13-01" },
		"ends_on":         func(in *promotion.Input) { in.StartsOn, in.EndsOn = "2026-06-02", "2026-06-01" },
		"min_order_cents": func(in *promotion.Input) { in.MinOrderCents = -1 },
		"stacking":        func(in *promotion.Input) { in.Stacking = "both" },
		"description":     func(in *promotion.Input) { in.Description = string(make([]rune, promotion.MaxDescription+1)) },
	}
	for key, mutate := range cases {
		in := valid()
		mutate(&in)
		if _, err := e.Promotions.Create(ctx, in); problem.From(err).Fields[key] == "" {
			t.Errorf("%s accepted: %v", key, err)
		}
	}
	fixed := valid()
	fixed.Kind, fixed.Value = promotion.KindFixed, promotion.MaxFixedCents+1
	_, err := e.Promotions.Create(ctx, fixed)
	field(t, err, "value", "range")
	scoped := valid()
	scoped.Scope, scoped.ProductIDs, scoped.CategoryIDs = promotion.ScopeCategory, []string{"01JCQSTM0R0000000000000000"}, []string{"01JCQSTM0R0000000000000001", "01JCQSTM0R0000000000000001"}
	p, err := e.Promotions.Create(ctx, scoped)
	if err != nil || len(p.ProductIDs) != 0 || len(p.CategoryIDs) != 1 {
		t.Fatalf("targets of the other scope are dropped and duplicates merged: %+v %v", p, err)
	}
}

func TestList(t *testing.T) {
	e := testenv.New(t)
	for _, n := range []string{"Rentrée", "Soldes d'hiver", "Fidélité"} {
		in := valid()
		in.Name, in.Code, in.Active = n, "", n != "Fidélité"
		if _, err := e.Promotions.Create(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	active := true
	if got, err := e.Promotions.List(ctx, promotion.Filter{Active: &active}, "", 10); err != nil || len(got) != 2 {
		t.Fatalf("active %v %d", err, len(got))
	}
	if got, _ := e.Promotions.List(ctx, promotion.Filter{Query: "soldes hiv"}, "", 10); len(got) != 1 {
		t.Fatalf("search %d", len(got))
	}
	all, _ := e.Promotions.List(ctx, promotion.Filter{}, "", 2)
	if rest, _ := e.Promotions.List(ctx, promotion.Filter{}, all[1].ID, 2); len(all) != 2 || len(rest) != 1 {
		t.Fatalf("pagination %d %d", len(all), len(rest))
	}
	_ = e.Promotions.Delete(ctx, all[0])
	if got, _ := e.Promotions.List(ctx, promotion.Filter{Deleted: true}, "", 10); len(got) != 1 {
		t.Fatalf("trash %d", len(got))
	}
}
