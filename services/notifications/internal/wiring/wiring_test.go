package wiring

import (
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/config"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/testenv"
)

func TestNew(t *testing.T) {
	cfg := config.Config{MembersURL: "http://members", WebURL: "http://web", WebhookTimeout: time.Second,
		SMTP:     config.SMTP{Host: "smtp", Port: 25, From: "a@x.test", Timeout: time.Second},
		Delivery: config.Delivery{MaxAttempts: 3, Backoff: time.Second, MaxBackoff: time.Minute, Batch: 5}}
	signer, _ := principal.NewSigner("ZGV2LW9ubHktZWQyNTUxOS1zZWVkLTMyLWJ5dGVzISE=")
	a := New(cfg, &store.Store{}, nil, signer, authzclient.New("http://authz"), testenv.Logger())
	if a.Worker.Senders[catalog.Email] == nil || a.Sources.Eraser == nil || a.Trainings.Within != 0 {
		t.Fatalf("wiring: %+v", a)
	}
	cfg.SMTP.Host = ""
	if a := New(cfg, &store.Store{}, nil, signer, authzclient.New("http://authz"), testenv.Logger()); a.Worker.Senders[catalog.Email] != nil {
		t.Fatal("e-mail disabled without SMTP_HOST")
	}
}
