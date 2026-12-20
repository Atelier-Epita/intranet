package model

import (
	"testing"
)

func TestIDs(t *testing.T) {
	cases := map[string]string{
		MappingID("100", "R1"):         "100:R1",
		ManagedID("100", "500", "120"): "100:500:120",
		SyncedID("100", "E1"):          "100:E1",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("%s, want %s", got, want)
		}
	}
}

func TestAuthorized(t *testing.T) {
	for status, want := range map[string]bool{StatusPending: false, StatusAuthorized: true, StatusRevoking: false, "": false} {
		if got := (Guild{Status: status}).Authorized(); got != want {
			t.Errorf("%q: %v, want %v", status, got, want)
		}
	}
}
