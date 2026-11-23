package model

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
)

func TestIdentifiers(t *testing.T) {
	tests := []struct {
		name, got, want string
	}{
		{"notification", Notification{ID: "n1"}.ARN().String(), "atl:notifications:*:notification/n1"},
		{"webhook", Webhook{ID: "w1"}.ARN().String(), "atl:notifications:*:webhook/w1"},
		{"broadcast", Broadcast{ID: "b1"}.ARN().String(), "atl:notifications:*:broadcast/b1"},
		{"delivery key", DeliveryKey("e1", "u1", catalog.Channel("email")), "e1|u1|email"},
		{"preference id", PreferenceID("u1", "inventory.issue"), "u1|inventory.issue"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}
