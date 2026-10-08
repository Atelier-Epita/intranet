package mail

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
)

// mailpitImage is the local SMTP sink used by the integration test (same as docker-compose).
const mailpitImage = "axllent/mailpit:v1.31.4"

func startMailpit(t *testing.T) (host string, smtpPort int, api string) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}
	ctx := context.Background()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image: mailpitImage, ExposedPorts: []string{"1025/tcp", "8025/tcp"},
			WaitingFor: wait.ForHTTP("/api/v1/info").WithPort("8025/tcp").WithStartupTimeout(time.Minute),
		},
		Started: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Terminate(context.Background()) })
	host, _ = c.Host(ctx)
	sp, _ := c.MappedPort(ctx, "1025/tcp")
	ap, _ := c.MappedPort(ctx, "8025/tcp")
	return host, int(sp.Num()), fmt.Sprintf("http://%s:%d", host, ap.Num())
}

func TestSMTPMailpit(t *testing.T) {
	host, port, api := startMailpit(t)
	s := &SMTP{Host: host, Port: port, Timeout: 5 * time.Second}
	text, html, _ := Render(Content{Locale: "fr", Title: "Problème signalé", Body: "Scie cassée", Link: "http://localhost:3000/app/inventory/i1",
		Settings: "http://localhost:3000/app/profile#notifications"})
	msg := Build("Atelier <noreply@atelier.test>", []string{"alice@atelier.test"}, "Problème signalé", text, html, time.Now())
	if err := s.Send(context.Background(), "noreply@atelier.test", []string{"alice@atelier.test"}, msg); err != nil {
		t.Fatal(err)
	}
	res, err := http.Get(api + "/api/v1/messages") //nolint:noctx // test helper
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var list struct {
		Messages []struct {
			Subject string `json:"Subject"`
			To      []struct {
				Address string `json:"Address"`
			} `json:"To"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil || len(list.Messages) != 1 {
		t.Fatalf("mailpit: %+v %v", list, err)
	}
	if got := list.Messages[0]; got.Subject != "Problème signalé" || got.To[0].Address != "alice@atelier.test" {
		t.Fatalf("received: %+v", got)
	}
	// Authentication without TLS is refused by net/smtp: reported as a transient SMTP error.
	s.User, s.Password, s.Host = "u", "p", strings.Replace(host, "localhost", "127.0.0.1", 1)
	if err := s.Send(context.Background(), "noreply@atelier.test", []string{"a@atelier.test"}, msg); err == nil {
		t.Fatal("plain auth over cleartext to a remote host must fail")
	}
	bad := &SMTP{Host: "127.0.0.1", Port: 1, Timeout: time.Second}
	if err := bad.Send(context.Background(), "a@x", []string{"b@x"}, msg); delivery.Reason(err) != "smtp_unreachable" {
		t.Fatalf("unreachable: %v", err)
	}
}
