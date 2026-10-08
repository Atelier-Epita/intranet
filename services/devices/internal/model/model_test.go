package model

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestModel(t *testing.T) {
	d := Device{ID: "d1", SiteID: "paris", Kind: KindPrinter3D, Status: StatusDisabled, Moonraker: &Moonraker{APIKey: "sealed"}}
	if d.ARN().String() != "atl:devices:paris:device/d1" || !d.Disabled() || d.Agent() || !d.View().Moonraker.HasAPIKey || d.Moonraker.HasAPIKey {
		t.Fatalf("device helpers %+v", d)
	}
	if FileARN("paris", "d1").String() != "atl:devices:paris:file/d1" || SiteARN("paris").String() != "atl:settings:paris:site/paris" ||
		ProjectARN("paris", "p1").String() != "atl:projects:paris:project/p1" {
		t.Fatal("ARNs")
	}
	if DeviceEvent(d).DeviceID != "d1" {
		t.Fatal("device event")
	}
	j := Job{ID: "j1", SiteID: "paris", Type: JobLabel, Status: JobDone, Payload: bson.M{"item_id": "i1"}}
	if j.ARN().String() != "atl:devices:paris:job/j1" || !j.Final() || JobEvent(j).ItemID != "i1" {
		t.Fatalf("job helpers %+v", JobEvent(j))
	}
	p := Print{ID: "p1", Status: PrintInProgress, UserID: "u"}
	if p.Final() || PrintEvent(p).UserID != "u" {
		t.Fatal("print helpers")
	}
}
