package mail

import (
	"context"
	"net/mail"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
)

// Transport sends a raw message.
type Transport interface {
	Send(ctx context.Context, from string, to []string, msg []byte) error
}

// Contacts resolves member contacts.
type Contacts interface {
	Contact(ctx context.Context, id string) (clients.Contact, bool, error)
}

// Sender delivers e-mail deliveries: to a member (address and locale from the members service,
// resolved at send time and never stored) or to the alert mailing list.
type Sender struct {
	Transport Transport
	Contacts  Contacts
	// From is the sender address (SMTP_FROM); AlertList the ALERT_EMAIL addresses.
	From      string
	AlertList []string
	// WebURL prefixes links (e.g. https://intranet.example.org).
	WebURL string
	Now    func() time.Time
}

// ParseAddresses validates a comma-separated address list and returns the bare addresses.
func ParseAddresses(s string) ([]string, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	list, err := mail.ParseAddressList(s)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(list))
	for i, a := range list {
		out[i] = a.Address
	}
	return out, nil
}

// recipient returns the addresses and locale of d.
func (s *Sender) recipient(ctx context.Context, d model.Delivery) ([]string, string, error) {
	if d.Target == model.TargetAlertList {
		if len(s.AlertList) == 0 {
			return nil, "", delivery.Permanent("no_address")
		}
		return s.AlertList, catalog.Locales[0], nil
	}
	c, found, err := s.Contacts.Contact(ctx, d.UserID)
	switch {
	case err != nil:
		return nil, "", delivery.Transient("members_unavailable")
	case !found || !c.Reachable():
		return nil, "", delivery.Permanent("member_unreachable")
	}
	a, err := mail.ParseAddress(c.Email)
	if err != nil {
		return nil, "", delivery.Permanent("no_address")
	}
	return []string{a.Address}, catalog.Locale(c.Locale), nil
}

// Send implements delivery.Sender.
func (s *Sender) Send(ctx context.Context, d model.Delivery) error {
	to, locale, err := s.recipient(ctx, d)
	if err != nil {
		return err
	}
	base := strings.TrimRight(s.WebURL, "/")
	title, body := catalog.Render(d.Message.Type, locale, d.Message.Params)
	c := Content{Locale: locale, Title: title, Body: body, Settings: base + "/app/profile#notifications"}
	if d.Message.Link != "" {
		c.Link = base + d.Message.Link
	}
	text, html, err := Render(c)
	if err != nil {
		return delivery.Permanent("template_error")
	}
	envelope := s.From
	if a, err := mail.ParseAddress(s.From); err == nil {
		envelope = a.Address
	}
	return s.Transport.Send(ctx, envelope, to, Build(s.From, to, title, text, html, s.Now()))
}
