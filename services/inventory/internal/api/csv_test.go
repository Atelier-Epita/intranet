package api

import (
	"encoding/csv"
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/csvimport"
)

type importReply struct {
	DryRun bool `json:"dry_run"`
	Valid  int  `json:"valid"`
	Errors []struct {
		Line    int    `json:"line"`
		Column  string `json:"column"`
		Message string `json:"message"`
	} `json:"errors"`
	Lines []csvimport.Line `json:"lines"`
}

func (e *apiEnv) importCSV(path, body string, status int) importReply {
	e.t.Helper()
	var rep importReply
	e.upload(status, path, body).json(&rep)
	return rep
}

// records parses an exported CSV (BOM stripped).
func (e *apiEnv) records(path string) [][]string {
	e.t.Helper()
	r := e.expect(http.StatusOK, http.MethodGet, path, nil)
	if !strings.HasPrefix(r.Header().Get("Content-Disposition"), "attachment") {
		e.t.Fatalf("headers %v", r.Header())
	}
	recs, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(r.Body.String(), "\ufeff"))).ReadAll()
	if err != nil {
		e.t.Fatal(err)
	}
	return recs
}

func TestLocationsCSV(t *testing.T) {
	e := newAPI(t)
	const file = "site,path,type,description\n" +
		"paris,Salle A,room,\n" +
		"paris,Salle A/Armoire,furniture,métal\n" +
		"paris,Salle A/Armoire/Bac 1,bin,\n"
	rep := e.importCSV("/v1/inventory/locations/import?dry_run=true", file, http.StatusOK)
	if !rep.DryRun || rep.Valid != 3 || len(rep.Lines) != 0 {
		t.Fatalf("dry run %+v", rep)
	}
	rep = e.importCSV("/v1/inventory/locations/import", file, http.StatusOK)
	if len(rep.Lines) != 3 || rep.Lines[2].Status != "created" || rep.Lines[2].ID == "" {
		t.Fatalf("import %+v", rep)
	}
	rep = e.importCSV("/v1/inventory/locations/import", file+"paris,salle a/Étagère,shelf,\n", http.StatusOK)
	if rep.Lines[0].Status != "exists" || rep.Lines[3].Status != "created" {
		t.Fatalf("reimport %+v", rep)
	}
	rep = e.importCSV("/v1/inventory/locations/import", "site;path;type\nparis;X/Y;bin\nparis;Z;zz\nparis;;room\n",
		http.StatusUnprocessableEntity)
	if len(rep.Errors) != 3 || rep.Errors[0].Message != "parent_not_found" || rep.Errors[1].Column != "type" {
		t.Fatalf("errors %+v", rep)
	}

	recs := e.records("/v1/inventory/locations/export.csv?site=paris")
	if len(recs) != 5 || recs[0][2] != "path" || recs[4][2] != "Salle A/Armoire/Bac 1" {
		t.Fatalf("export %v", recs)
	}
	e.grant(PermLocationRead)
	rep = e.importCSV("/v1/inventory/locations/import", "site,path,type\nparis,New,room\n", http.StatusUnprocessableEntity)
	if rep.Errors[0].Message != "forbidden" {
		t.Fatalf("forbidden %+v", rep)
	}
	e.grant()
	e.expect(http.StatusForbidden, http.MethodGet, "/v1/inventory/locations/export.csv", nil)
}

func TestItemsCSV(t *testing.T) {
	e := newAPI(t)
	e.importCSV("/v1/inventory/locations/import", "site,path,type\nparis,Salle A,room\n", http.StatusOK)
	const items = "name,site,location,kind,tags,purchase_price,purchase_date,supplier,custom_fields,required_training_type_ids\n" +
		"Perceuse,paris,Salle A,tool,bois|métal,\"12,5\",2026-01-02,Brico,voltage=18V,t1\n" +
		"=cmd,paris,,machine,,,,,,\n"
	rep := e.importCSV("/v1/inventory/items/import", items+"Scie,paris,,,,,,,,\n", http.StatusOK)
	if rep.Valid != 3 || len(rep.Lines) != 3 || rep.Lines[0].Code == "" || rep.Lines[0].Status != "created" {
		t.Fatalf("import %+v", rep)
	}
	bad := "name,site,location,kind,purchase_price,custom_fields\n" +
		"A,paris,Nowhere,tool,,\nB,paris,,consumable,,\nC,paris,,tool,abc,\nD,paris,,tool,,novalue\n,paris,,tool,,\n"
	rep = e.importCSV("/v1/inventory/items/import?dry_run=true", bad, http.StatusUnprocessableEntity)
	if len(rep.Errors) != 5 || rep.Errors[0].Column != "location" || rep.Valid != 0 {
		t.Fatalf("errors %+v", rep)
	}
	e.expect(http.StatusBadRequest, http.MethodPost, "/v1/inventory/items/import", nil)
	e.upload(http.StatusBadRequest, "/v1/inventory/items/import", "")
	rep = e.importCSV("/v1/inventory/items/import", "id,name,site\nx,A,paris\n", http.StatusUnprocessableEntity)
	if len(rep.Errors) != 1 || rep.Errors[0].Column != "id" {
		t.Fatalf("read-only column %+v", rep)
	}

	const cons = "name;site;unit;quantity;unit_cost;low_stock_threshold\nFil PLA;paris;g;1000;0,02;100\n"
	rep = e.importCSV("/v1/inventory/consumables/import", cons, http.StatusOK)
	if len(rep.Lines) != 1 || rep.Lines[0].ID == "" {
		t.Fatalf("consumables %+v", rep)
	}
	rep = e.importCSV("/v1/inventory/consumables/import", "name,site,unit\nX,paris,boite\n", http.StatusUnprocessableEntity)
	if rep.Errors[0].Column != "unit" {
		t.Fatalf("consumable errors %+v", rep)
	}

	recs := e.records("/v1/inventory/items/export.csv")
	if len(recs) != 4 {
		t.Fatalf("items export %v", recs)
	}
	var perceuse, formula []string
	for _, r := range recs[1:] {
		switch r[3] {
		case "Perceuse":
			perceuse = r
		case "'=cmd":
			formula = r
		}
	}
	if perceuse == nil || formula == nil || perceuse[10] != "Salle A" || perceuse[14] != "bois|metal" ||
		perceuse[16] != "12.5" || perceuse[18] != "voltage=18V" || perceuse[19] != "t1" {
		t.Fatalf("items export %v", recs)
	}
	recs = e.records("/v1/inventory/consumables/export.csv?site=paris")
	if len(recs) != 2 || recs[1][20] != "1000" || recs[1][22] != "0.02" {
		t.Fatalf("consumables export %v", recs)
	}
	if len(e.records("/v1/inventory/items/export.csv?kind=machine")) != 2 {
		t.Fatal("kind filter")
	}
	e.expect(http.StatusUnprocessableEntity, http.MethodGet, "/v1/inventory/items/export.csv?kind=consumable", nil)
	e.expect(http.StatusUnprocessableEntity, http.MethodGet, "/v1/inventory/consumables/export.csv?kind=tool", nil)
	e.grant(PermRead)
	rep = e.importCSV("/v1/inventory/items/import", "name,site\nA,paris\n", http.StatusUnprocessableEntity)
	if rep.Errors[0].Message != "forbidden" {
		t.Fatalf("forbidden %+v", rep)
	}
	e.grant()
	e.expect(http.StatusForbidden, http.MethodGet, "/v1/inventory/items/export.csv", nil)
}
