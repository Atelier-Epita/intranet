// Package model defines the notifications domain types shared by the store, the dispatcher and
// the API.
package model

import (
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
)

// Service is the service name used in events, audit records and ARNs.
const Service = "notifications"

// Message is the content of a notification, built from a source event.
type Message struct {
	// EventID is the source event ID (idempotency key with the recipient and channel).
	EventID string            `bson:"event_id" json:"event_id"`
	Type    string            `bson:"type" json:"type"`
	SiteID  string            `bson:"site_id,omitempty" json:"site_id,omitempty"`
	Params  map[string]string `bson:"params" json:"params"`
	// Link is a web path (e.g. /app/borrowing/01J...), prefixed with the web URL in e-mails.
	Link       string    `bson:"link,omitempty" json:"link,omitempty"`
	OccurredAt time.Time `bson:"occurred_at" json:"occurred_at"`
	// ActorID is the user who caused the event; never notified of their own action.
	ActorID string `bson:"actor_id,omitempty" json:"-"`
}

// Notification is an in-app notification of one user.
type Notification struct {
	ID        string            `bson:"_id" json:"id"`
	UserID    string            `bson:"user_id" json:"-"`
	EventID   string            `bson:"event_id" json:"-"`
	Type      string            `bson:"type" json:"type"`
	SiteID    string            `bson:"site_id,omitempty" json:"site_id,omitempty"`
	Params    map[string]string `bson:"params" json:"params"`
	Link      string            `bson:"link,omitempty" json:"link,omitempty"`
	CreatedAt time.Time         `bson:"created_at" json:"created_at"`
	ReadAt    *time.Time        `bson:"read_at,omitempty" json:"read_at,omitempty"`
}

// ARN returns the resource identifier of a notification.
func (n Notification) ARN() arn.ARN { return arn.New(Service, arn.Wildcard, "notification", n.ID) }

// Delivery statuses.
const (
	StatusPending = "pending"
	StatusSent    = "sent"
	StatusFailed  = "failed"
)

// TargetAlertList is the delivery target of the alert mailing list (ALERT_EMAIL).
const TargetAlertList = "alert_list"

// Delivery is one message to send on an external channel (e-mail, Discord, webhook).
type Delivery struct {
	ID string `bson:"_id" json:"id"`
	// Key is "<event>|<recipient>|<channel>", unique.
	Key           string          `bson:"key" json:"-"`
	Channel       catalog.Channel `bson:"channel" json:"channel"`
	UserID        string          `bson:"user_id,omitempty" json:"user_id,omitempty"`
	WebhookID     string          `bson:"webhook_id,omitempty" json:"webhook_id,omitempty"`
	Target        string          `bson:"target,omitempty" json:"target,omitempty"`
	Message       Message         `bson:"message" json:"message"`
	Status        string          `bson:"status" json:"status"`
	Attempts      int             `bson:"attempts" json:"attempts"`
	NextAttemptAt time.Time       `bson:"next_attempt_at" json:"next_attempt_at"`
	LeaseUntil    time.Time       `bson:"lease_until" json:"-"`
	// LastError is a short error class (HTTP status, SMTP code): never a response body.
	LastError string     `bson:"last_error,omitempty" json:"last_error,omitempty"`
	CreatedAt time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`
	SentAt    *time.Time `bson:"sent_at,omitempty" json:"sent_at,omitempty"`
}

// DeliveryKey returns the idempotency key of a delivery.
func DeliveryKey(eventID, recipient string, c catalog.Channel) string {
	return eventID + "|" + recipient + "|" + string(c)
}

// Webhook scopes and kinds.
const (
	ScopeUser         = "user"
	ScopeOrganization = "organization"
	KindDiscord       = "discord"
	KindWebhook       = "webhook"
)

// Webhook is a Discord or generic webhook owned by a user or the organisation. URL and secret
// are sealed with the keyring (subject = webhook ID).
type Webhook struct {
	ID      string `bson:"_id"`
	Scope   string `bson:"scope"`
	OwnerID string `bson:"owner_id,omitempty"`
	Kind    string `bson:"kind"`
	Name    string `bson:"name"`
	URL     string `bson:"url"`
	// URLHint is the scheme and host of the URL, shown instead of the full URL.
	URLHint string `bson:"url_hint"`
	Secret  string `bson:"secret,omitempty"`
	// Types filters organisation webhooks (empty: every organisation type).
	Types         []string   `bson:"types"`
	Locale        string     `bson:"locale"`
	Active        bool       `bson:"active"`
	Version       int64      `bson:"version"`
	CreatedBy     string     `bson:"created_by"`
	CreatedAt     time.Time  `bson:"created_at"`
	UpdatedAt     time.Time  `bson:"updated_at"`
	LastStatus    string     `bson:"last_status,omitempty"`
	LastAttemptAt *time.Time `bson:"last_attempt_at,omitempty"`
	FailureCount  int        `bson:"failure_count"`
}

// ARN returns the resource identifier of a webhook.
func (w Webhook) ARN() arn.ARN { return WebhookARN(w.ID) }

// WebhookARN returns the identifier of a webhook (wildcard for the collection).
func WebhookARN(id string) arn.ARN { return arn.New(Service, arn.Wildcard, "webhook", id) }

// Preference lists the channels a user enabled for one type.
type Preference struct {
	ID        string            `bson:"_id"`
	UserID    string            `bson:"user_id"`
	Type      string            `bson:"type"`
	Channels  []catalog.Channel `bson:"channels"`
	UpdatedAt time.Time         `bson:"updated_at"`
}

// PreferenceID returns the document ID of a preference.
func PreferenceID(userID, typ string) string { return userID + "|" + typ }

// Broadcast is a message sent by a holder of notifications.broadcast.send to every member.
type Broadcast struct {
	ID        string    `bson:"_id" json:"id"`
	Title     string    `bson:"title" json:"title"`
	Body      string    `bson:"body" json:"body"`
	Link      string    `bson:"link,omitempty" json:"link,omitempty"`
	SenderID  string    `bson:"sender_id" json:"sender_id"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

// ARN returns the resource identifier of a broadcast.
func (b Broadcast) ARN() arn.ARN { return BroadcastARN(b.ID) }

// BroadcastARN returns the identifier of a broadcast (wildcard for the collection).
func BroadcastARN(id string) arn.ARN { return arn.New(Service, arn.Wildcard, "broadcast", id) }
