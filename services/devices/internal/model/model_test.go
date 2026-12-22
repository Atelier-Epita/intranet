package model

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestViewShowsThatAKeyIsStored(t *testing.T) {
	d := Device{Moonraker: &Moonraker{APIKey: "sealed"}}
	if !d.View().Moonraker.HasAPIKey || d.Moonraker.HasAPIKey {
		t.Fatalf("view %+v of %+v", d.View().Moonraker, d.Moonraker)
	}
	if (Device{Moonraker: &Moonraker{}}).View().Moonraker.HasAPIKey {
		t.Fatal("missing key reported")
	}
}

func TestJobEventPublishesLabelItemsOnly(t *testing.T) {
	j := Job{Type: JobLabel, Payload: bson.M{"item_id": "i1"}}
	if JobEvent(j).ItemID != "i1" {
		t.Fatalf("label event %+v", JobEvent(j))
	}
	if j.Type = JobGeneric; JobEvent(j).ItemID != "" {
		t.Fatal("payload of a generic job published")
	}
}
