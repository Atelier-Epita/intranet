// Package catalog declares the notification types: their default channels and their French and
// English texts. Their recipients are chosen by package sources.
package catalog

import (
	"slices"
	"strings"
)

// Channel is a delivery channel.
type Channel string

// Channels.
const (
	InApp   Channel = "in_app"
	Email   Channel = "email"
	Discord Channel = "discord"
	Webhook Channel = "webhook"
)

// Channels lists every channel, in display order.
var Channels = []Channel{InApp, Email, Discord, Webhook}

// Locales supported by the texts; the first one is the default.
var Locales = []string{"fr", "en"}

// Locale returns l when supported, the default locale otherwise.
func Locale(l string) string {
	if slices.Contains(Locales, l) {
		return l
	}
	return Locales[0]
}

// Text is the title and body templates of a type in one locale (text/template on the params).
type Text struct {
	Title string
	Body  string
}

// Type is a notification type.
type Type struct {
	ID       string
	Category string
	// Defaults are the channels used when the recipient has no preference.
	Defaults []Channel
	// OptIn types have no default channel: recipients are the users who enabled one.
	OptIn bool
	// Org types carry no personal data and may be delivered to organisation webhooks.
	Org bool
}

// Notification type IDs.
const (
	BorrowingDueSoon      = "borrowing.due_soon"
	BorrowingOverdue      = "borrowing.overdue"
	BorrowingApproval     = "borrowing.approval_requested"
	InventoryStockLow     = "inventory.stock_low"
	InventoryIssue        = "inventory.issue_reported"
	InventoryMaintenance  = "inventory.maintenance_due"
	FinancePurchaseReq    = "finance.purchase_requested"
	FinancePurchaseDone   = "finance.purchase_decided"
	FinanceExpenseReq     = "finance.expense_submitted"
	FinanceExpenseDone    = "finance.expense_decided"
	FinanceInvoicePaid    = "finance.invoice_paid"
	BankConsentExpiring   = "bank.consent_expiring"
	BankConsentExpired    = "bank.consent_expired"
	MembersTrainingExpiry = "members.training_expiring"
	MembersDocument       = "members.document_to_sign"
	ProjectsMemberAdded   = "projects.member_added"
	EventsPublicCreated   = "events.public_event_created"
	MonitoringAlert       = "monitoring.alert"
	Broadcast             = "notifications.broadcast"
	WebhookTest           = "notifications.test"
)

var inApp, inAppAndEmail = []Channel{InApp}, []Channel{InApp, Email}

// types lists every type but WebhookTest, which has no preference, sorted by ID.
var types = []Type{
	{ID: BorrowingDueSoon, Category: "borrowing", Defaults: inAppAndEmail},
	{ID: BorrowingOverdue, Category: "borrowing", Defaults: inAppAndEmail},
	{ID: BorrowingApproval, Category: "borrowing", Defaults: inApp, Org: true},
	{ID: InventoryStockLow, Category: "inventory", Defaults: inApp, Org: true},
	{ID: InventoryIssue, Category: "inventory", Defaults: inApp, Org: true},
	{ID: InventoryMaintenance, Category: "inventory", Defaults: inApp, Org: true},
	{ID: FinancePurchaseReq, Category: "finance", Defaults: inAppAndEmail, Org: true},
	{ID: FinancePurchaseDone, Category: "finance", Defaults: inAppAndEmail},
	{ID: FinanceExpenseReq, Category: "finance", Defaults: inAppAndEmail, Org: true},
	{ID: FinanceExpenseDone, Category: "finance", Defaults: inAppAndEmail},
	{ID: FinanceInvoicePaid, Category: "finance", Defaults: inApp},
	{ID: BankConsentExpiring, Category: "finance", Defaults: inAppAndEmail, Org: true},
	{ID: BankConsentExpired, Category: "finance", Defaults: inAppAndEmail, Org: true},
	{ID: MembersTrainingExpiry, Category: "members", Defaults: inAppAndEmail},
	{ID: MembersDocument, Category: "members", Defaults: inAppAndEmail},
	{ID: ProjectsMemberAdded, Category: "projects", Defaults: inApp},
	{ID: EventsPublicCreated, Category: "events", OptIn: true, Org: true},
	{ID: MonitoringAlert, Category: "monitoring", Defaults: inAppAndEmail, Org: true},
	{ID: Broadcast, Category: "broadcast", Defaults: inApp, Org: true},
}

func init() { slices.SortFunc(types, func(a, b Type) int { return strings.Compare(a.ID, b.ID) }) }

// Get returns a registered type.
func Get(id string) (Type, bool) {
	i := slices.IndexFunc(types, func(t Type) bool { return t.ID == id })
	if i < 0 {
		return Type{}, false
	}
	return types[i], true
}

// All returns every type sorted by ID.
func All() []Type { return types }

// ValidChannels reports whether every channel of cs is known.
func ValidChannels(cs []Channel) bool {
	return !slices.ContainsFunc(cs, func(c Channel) bool { return !slices.Contains(Channels, c) })
}
