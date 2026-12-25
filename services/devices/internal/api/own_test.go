package api

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// TestMyPrints: members read the prints attributed to them, and nothing else, without any permission.
func TestMyPrints(t *testing.T) {
	x := newHarness(t)
	for _, p := range []model.Print{
		{Filename: "first.gcode", UserID: member, AttributedBy: manager},
		{Filename: "second.gcode", UserID: member, AttributedBy: member, Stock: &model.StockLine{ItemID: "SPOOL", Status: model.StockDone}},
		{Filename: "other.gcode", UserID: manager, AttributedBy: member},
		{Filename: "nobody.gcode"},
	} {
		p.ID, p.DeviceID, p.SiteID, p.Status = ids.New(), "d1", "paris", model.PrintCompleted
		p.MoonrakerJobID = p.ID
		if _, err := x.env.Store.Prints.InsertOne(t.Context(), p); err != nil {
			t.Fatal(err)
		}
	}
	got := x.Own("/v1/devices/me/prints", member)
	if len(got) != 2 || !strings.Contains(string(got[0]), "second.gcode") || !strings.Contains(string(got[1]), "first.gcode") {
		t.Fatalf("prints %s", got)
	}
	for _, p := range got {
		for _, hidden := range []string{manager, "SPOOL", "attributed_by", "user_id"} {
			if strings.Contains(string(p), hidden) {
				t.Errorf("%s in %s", hidden, p)
			}
		}
	}
	if got := x.Own("/v1/devices/me/prints", stranger); len(got) != 0 {
		t.Errorf("a stranger reads %s", got)
	}
}
