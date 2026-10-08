// Package mail sends e-mail notifications through an SMTP relay (Google Workspace in production,
// Mailpit locally) with French and English templates.
package mail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/textproto"
	"strconv"
	"time"

	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
)

// SMTP is an SMTP relay. Port 465 uses implicit TLS; other ports upgrade with STARTTLS when the
// server offers it. Authentication (PLAIN) is used when User is set and requires TLS (or localhost).
type SMTP struct {
	Host     string
	Port     int
	User     string
	Password string
	Timeout  time.Duration
	// TLS overrides the TLS configuration (tests).
	TLS *tls.Config
}

func (s *SMTP) tlsConfig() *tls.Config {
	if s.TLS != nil {
		return s.TLS
	}
	return &tls.Config{ServerName: s.Host, MinVersion: tls.VersionTLS12}
}

// Send transmits msg to the recipients.
func (s *SMTP) Send(ctx context.Context, from string, to []string, msg []byte) error {
	addr := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	d := &net.Dialer{Timeout: s.Timeout}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return delivery.Transient("smtp_unreachable")
	}
	_ = conn.SetDeadline(time.Now().Add(s.Timeout))
	if s.Port == 465 {
		conn = tls.Client(conn, s.tlsConfig())
	}
	c, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		_ = conn.Close()
		return classify(err)
	}
	defer func() { _ = c.Close() }()
	if err := s.session(c, from, to, msg); err != nil {
		return classify(err)
	}
	return nil
}

func (s *SMTP) session(c *smtp.Client, from string, to []string, msg []byte) error {
	if ok, _ := c.Extension("STARTTLS"); ok && s.Port != 465 {
		if err := c.StartTLS(s.tlsConfig()); err != nil {
			return err
		}
	}
	if s.User != "" {
		if err := c.Auth(smtp.PlainAuth("", s.User, s.Password, s.Host)); err != nil {
			return err
		}
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	for _, r := range to {
		if err := c.Rcpt(r); err != nil {
			return err
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// classify maps SMTP replies to delivery errors: 5xx permanent, the rest transient.
func classify(err error) error {
	if te, ok := errors.AsType[*textproto.Error](err); ok {
		reason := fmt.Sprintf("smtp_%d", te.Code)
		if te.Code >= 500 {
			return delivery.Permanent(reason)
		}
		return delivery.Transient(reason)
	}
	return delivery.Transient("smtp_error")
}
