package hook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

// SignatureHeader carries "sha256=<hex HMAC-SHA256 of the body with the webhook secret>".
const SignatureHeader = "X-Atl-Signature"

// Sender delivers to the webhook referenced by a delivery (Discord or generic).
type Sender struct {
	Webhooks *webhooks.Service
	Contacts delivery.Contacts
	HTTP     *http.Client
	// WebURL prefixes notification links (e.g. https://intranet.example.org).
	WebURL string
	Clock  clock.Func
}

// Data is the data of the CloudEvent posted to generic webhooks.
type Data struct {
	EventID    string            `json:"event_id"`
	Type       string            `json:"type"`
	Title      string            `json:"title"`
	Body       string            `json:"body"`
	Link       string            `json:"link,omitempty"`
	SiteID     string            `json:"site_id,omitempty"`
	Locale     string            `json:"locale"`
	Params     map[string]string `json:"params"`
	OccurredAt time.Time         `json:"occurred_at"`
}

// Event is the CloudEvent (JSON, structured mode) posted to generic webhooks.
type Event struct {
	SpecVersion     string    `json:"specversion"`
	ID              string    `json:"id"`
	Source          string    `json:"source"`
	Type            string    `json:"type"`
	Time            time.Time `json:"time"`
	DataContentType string    `json:"datacontenttype"`
	Data            Data      `json:"data"`
}

// Sign returns the signature header value of body.
func Sign(secret string, body []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return "sha256=" + hex.EncodeToString(m.Sum(nil))
}

// Send implements delivery.Sender. The webhooks of a deleted member are silent until they are restored.
func (s *Sender) Send(ctx context.Context, d model.Delivery) error {
	w, err := s.Webhooks.Get(ctx, d.WebhookID)
	switch {
	case err != nil && problem.From(err).Status == http.StatusNotFound:
		return delivery.Permanent("webhook_gone")
	case err != nil:
		return delivery.Transient("store_error")
	case !w.Active:
		return delivery.Permanent("webhook_inactive")
	}
	if w.Scope == model.ScopeUser {
		if _, err := delivery.Reach(ctx, s.Contacts, w.OwnerID); err != nil {
			return err
		}
	}
	return s.Deliver(ctx, w, d.ID, d.Message)
}

// Deliver posts m to w and records the attempt on the webhook.
func (s *Sender) Deliver(ctx context.Context, w model.Webhook, deliveryID string, m model.Message) error {
	url, secret, err := s.Webhooks.Open(ctx, w)
	if err != nil {
		return delivery.Permanent("key_unavailable")
	}
	title, body := catalog.Render(m.Type, w.Locale, m.Params)
	link := ""
	if m.Link != "" {
		link = strings.TrimRight(s.WebURL, "/") + m.Link
	}
	var status string
	if w.Kind == model.KindDiscord {
		status, err = s.discord(ctx, url, title, body, link)
	} else {
		ev := Event{SpecVersion: "1.0", ID: deliveryID, Source: "atelier/notifications", Type: "atl.notification." + m.Type,
			Time: s.Clock.Now(), DataContentType: "application/json", Data: Data{EventID: m.EventID, Type: m.Type,
				Title: title, Body: body, Link: link, SiteID: m.SiteID, Locale: w.Locale, Params: m.Params, OccurredAt: m.OccurredAt}}
		raw, _ := json.Marshal(ev)
		h := http.Header{}
		h.Set(SignatureHeader, Sign(secret, raw))
		h.Set("X-Atl-Delivery", deliveryID)
		status, err = post(ctx, s.HTTP, url, "application/cloudevents+json", raw, h)
	}
	if rerr := s.Webhooks.RecordAttempt(ctx, w.ID, status, err == nil); rerr != nil {
		return errors.Join(err, rerr)
	}
	return err
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func (s *Sender) discord(ctx context.Context, url, title, body, link string) (string, error) {
	embed := map[string]any{"title": clip(title, 256), "description": clip(body, 4000)}
	if link != "" {
		embed["url"] = link
	}
	raw, _ := json.Marshal(map[string]any{
		"username": "Atelier", "embeds": []any{embed}, "allowed_mentions": map[string]any{"parse": []string{}},
	})
	return post(ctx, s.HTTP, url, "application/json", raw, nil)
}
