package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/csvimport"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
)

func TestImportExport(t *testing.T) {
	x := newHarness(t)
	var c catalog.Category
	x.expect(x.Call(http.MethodPost, "/v1/sales/categories", seller, categoryBody()), http.StatusCreated, &c)
	file := "sku;name;price;vat_rate;cost_price;category;active;attributes;kind;cost_vat_rate;supplier_url\n" +
		"POLO-M;Polo M;15,50;20;8;Vêtements;oui;size=M;;20;https://shop.example/polo\n" +
		"SRV;Digitalisation;30;5,5;;;non;;service;;\n"
	var rep struct {
		DryRun bool `json:"dry_run"`
		Valid  int  `json:"valid"`
		Errors []struct {
			Line    int    `json:"line"`
			Column  string `json:"column"`
			Message string `json:"message"`
		} `json:"errors"`
		Lines []csvimport.Line `json:"lines"`
	}
	x.expect(x.upload("/v1/sales/products/import?dry_run=true", seller, file), http.StatusOK, &rep)
	if !rep.DryRun || rep.Valid != 2 || len(rep.Lines) != 0 {
		t.Fatalf("dry run: %+v", rep)
	}
	x.expect(x.upload("/v1/sales/products/import", seller, file), http.StatusOK, &rep)
	if len(rep.Lines) != 2 || rep.Lines[0].Status != "created" || rep.Lines[0].ID == "" {
		t.Fatalf("import: %+v", rep)
	}
	ctx := context.Background()
	p, err := x.env.Catalog.FindProductBySKU(ctx, "POLO-M")
	if err != nil || p.PriceCents != 1550 || *p.CostCents != 800 || p.CategoryID != c.ID || !p.Active || p.Attributes["size"] != "M" {
		t.Fatalf("imported polo: %+v", p)
	}
	srv, _ := x.env.Catalog.FindProductBySKU(ctx, "SRV")
	if srv.VATRateBP != 550 || srv.Kind != catalog.KindService || srv.Active || srv.CostCents != nil {
		t.Fatalf("imported service: %+v", srv)
	}

	if p.CostVATRateBP != 2000 || *p.FullCostCents != 960 || p.SupplierURL != "https://shop.example/polo" {
		t.Fatalf("imported supply: %+v", p)
	}

	in := p.Input()
	in.Pricing = catalog.PriceRule{Mode: catalog.PriceAmount, Value: 100}
	in.Tasks = []catalog.TaskTemplate{{Name: "Broder", Mode: catalog.TaskPerUnit}}
	if _, err := x.env.Catalog.UpdateProduct(ctx, p, in); err != nil {
		t.Fatal(err)
	}
	x.expect(x.upload("/v1/sales/products/import", seller, "sku,name,price\nPOLO-M,Polo taille M,16\n"), http.StatusOK, &rep)
	p, _ = x.env.Catalog.FindProductBySKU(ctx, "POLO-M")
	if rep.Lines[0].Status != "updated" || p.Name != "Polo taille M" || p.PriceCents != 1060 || p.CostVATRateBP != 2000 || len(p.Tasks) != 1 ||
		*p.CostCents != 800 || !p.Active || p.VATRateBP != 2000 || p.CategoryID != c.ID || p.Attributes["size"] != "M" {
		t.Fatalf("update by import: %+v %+v", rep, p)
	}

	bad := "sku,name,price,category,active,vat_rate\n" +
		"A,A,x,,,\n" +
		"B,B,1,Inconnue,,\n" +
		"C,C,1,,peut-être,\n" +
		"D,D,1,,,19\n" +
		"D,D bis,1,,,\n"
	x.expect(x.upload("/v1/sales/products/import", seller, bad), http.StatusUnprocessableEntity, &rep)
	got := map[int]string{}
	for _, e := range rep.Errors {
		got[e.Line] += e.Column + ":" + e.Message + " "
	}
	for line, want := range map[int]string{2: "price", 3: "category:not_found", 4: "active", 5: "vat_rate_bp:oneof", 6: "sku:duplicate_in_file"} {
		if !strings.Contains(got[line], want) {
			t.Errorf("line %d: %q, want %q", line, got[line], want)
		}
	}
	x.expect(x.upload("/v1/sales/products/import", seller, "unknown\nx\n"), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/products/import", seller, nil), http.StatusBadRequest, nil)

	w := x.Call(http.MethodGet, "/v1/sales/products/export.csv", reader, nil)
	x.expect(w, http.StatusOK, nil)
	body := w.Body.String()
	if !strings.HasPrefix(body, "\ufeffid,sku,name") || !strings.Contains(body, "SRV,Digitalisation,service,,30.00,5.5,,0,,false") ||
		!strings.Contains(body, "Polo taille M") {
		t.Fatalf("export:\n%s", body)
	}
	if len(x.env.Audits(t, "sales.product.export")) != 1 {
		t.Fatal("export not audited")
	}
}

func TestCSVHelpers(t *testing.T) {
	for in, want := range map[string]int64{"12": 1200, "12,5": 1250, "12.05 €": 1205, "1 234,56": 123456, "5.5%": 550, "0": 0} {
		if got, err := parseHundredths(in); err != nil || got != want {
			t.Errorf("parse %q = %d %v, want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "-1", "1.234", "abc"} {
		if _, err := parseHundredths(in); err == nil {
			t.Errorf("parse %q accepted", in)
		}
	}
	for in, want := range map[int64]string{2000: "20", 550: "5.5", 210: "2.1", 0: "0", 1005: "10.05"} {
		if got := formatHundredths(in, true); got != want {
			t.Errorf("format %d = %q, want %q", in, got, want)
		}
	}
	if formatHundredths(1205, false) != "12.05" {
		t.Error("format cents")
	}
	if _, err := parseBool("maybe"); err == nil {
		t.Error("parseBool accepted maybe")
	}
}
