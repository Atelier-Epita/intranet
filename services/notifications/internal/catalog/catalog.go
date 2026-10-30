// Package catalog declares the notification types: their channels by default, their recipient
// rule and their French and English texts.
package catalog

import (
	"slices"
	"sort"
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

// Valid reports whether c is a known channel.
func (c Channel) Valid() bool { return slices.Contains(Channels, c) }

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
	// Recipients documents the recipient rule.
	Recipients string
	Texts      map[string]Text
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
	MembersBlameReceived = "members.blame_received"
	ProjectsMemberAdded   = "projects.member_added"
	EventsPublicCreated   = "events.public_event_created"
	MonitoringAlert       = "monitoring.alert"
	Broadcast             = "notifications.broadcast"
	WebhookTest           = "notifications.test"
)

var types = map[string]Type{}

func register(ts ...Type) {
	for _, t := range ts {
		t.Texts = texts[t.ID]
		types[t.ID] = t
	}
}

func init() {
	inbox, mail := []Channel{InApp}, []Channel{InApp, Email}
	register(
		Type{ID: BorrowingDueSoon, Category: "borrowing", Defaults: mail, Recipients: "borrower (member)"},
		Type{ID: BorrowingOverdue, Category: "borrowing", Defaults: mail, Recipients: "borrower (member)"},
		Type{ID: BorrowingApproval, Category: "borrowing", Defaults: inbox, Org: true, Recipients: "holders of borrowing.sheet.approve on the sheet"},
		Type{ID: InventoryStockLow, Category: "inventory", Defaults: inbox, Org: true, Recipients: "holders of inventory.issue.handle on the site"},
		Type{ID: InventoryIssue, Category: "inventory", Defaults: inbox, Org: true, Recipients: "holders of inventory.issue.handle on the issue"},
		Type{ID: InventoryMaintenance, Category: "inventory", Defaults: inbox, Org: true, Recipients: "assignee and holders of inventory.maintenance.manage on the plan"},
		Type{ID: FinancePurchaseReq, Category: "finance", Defaults: mail, Org: true, Recipients: "holders of finance.purchase.approve on the purchase"},
		Type{ID: FinancePurchaseDone, Category: "finance", Defaults: mail, Recipients: "requester"},
		Type{ID: FinanceExpenseReq, Category: "finance", Defaults: mail, Org: true, Recipients: "holders of finance.expense.approve on the expense claim"},
		Type{ID: FinanceExpenseDone, Category: "finance", Defaults: mail, Recipients: "requester"},
		Type{ID: FinanceInvoicePaid, Category: "finance", Defaults: inbox, Recipients: "invoice creator"},
		Type{ID: BankConsentExpiring, Category: "finance", Defaults: mail, Org: true, Recipients: "holders of finance.account.manage on the site"},
		Type{ID: BankConsentExpired, Category: "finance", Defaults: mail, Org: true, Recipients: "holders of finance.account.manage on the site"},
		Type{ID: MembersTrainingExpiry, Category: "members", Defaults: mail, Recipients: "member"},
		Type{ID: MembersBlameReceived, Category: "members", Defaults: mail, Recipients: "member receiving a blame"},
		Type{ID: ProjectsMemberAdded, Category: "projects", Defaults: inbox, Recipients: "added member"},
		Type{ID: EventsPublicCreated, Category: "events", OptIn: true, Org: true, Recipients: "users who opted in"},
		Type{ID: MonitoringAlert, Category: "monitoring", Defaults: mail, Org: true, Recipients: "holders of notifications.broadcast.send and ALERT_EMAIL"},
		Type{ID: Broadcast, Category: "broadcast", Defaults: inbox, Org: true, Recipients: "every active member"},
	)
}

// Get returns a registered type.
func Get(id string) (Type, bool) {
	t, ok := types[id]
	return t, ok
}

// All returns every type sorted by ID.
func All() []Type {
	out := make([]Type, 0, len(types))
	for _, t := range types {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ValidChannels reports whether every channel of cs is known.
func ValidChannels(cs []Channel) bool {
	for _, c := range cs {
		if !c.Valid() {
			return false
		}
	}
	return true
}
