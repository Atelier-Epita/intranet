package owndata

import (
	"log/slog"
	"time"
)

// NotIncluded names the data about a member that no service gives to its owner yet. The export
// lists it, so that an access request can be completed by hand. shortlinks is not named here: it does not
// store who shares a page, only the audit records tell it.
var NotIncluded = []string{}

// New returns a reader of the services at u.
func New(u URLs, log *slog.Logger) *Reader {
	authz, borrowing, events := client("authz", u.Authz), client("borrowing", u.Borrowing), client("events", u.Events)
	finance, notifications := client("finance", u.Finance), client("notifications", u.Notifications)
	files, inventory, projects := client("files", u.Files), client("inventory", u.Inventory), client("projects", u.Projects)
	return &Reader{log: log, sources: []source{
		{"logins", list[login](authz, "/v1/authz/me/logins", nil)},
		{"role_assignments", list[assignment](authz, "/v1/authz/me/assignments", nil)},
		{"api_keys", list[apiKey](authz, "/v1/authz/me/api-keys", nil)},
		{"second_factors", list[factor](authz, "/v1/authz/me/mfa", nil)},
		{"borrowings", list[loan](borrowing, "/v1/borrowing/sheets?mine=true&borrower_kind=member&member_id={user}", nil)},
		{"borrowing_sheets_created", list(borrowing, "/v1/borrowing/sheets?mine=true",
			func(s createdSheet, userID string) bool { return s.CreatedBy == userID })},
		{"events_created", list[event](events, "/v1/events?mine=true", nil)},
		{"event_invitations", list[invitation](events, "/v1/events/me/invitations", nil)},
		{"calendar_link", one[calendarLink](events, "/v1/events/me/calendar-token")},
		{"expense_claims", list[expense](finance, "/v1/finance/expenses?mine=true", nil)},
		{"purchase_requests", list[purchase](finance, "/v1/finance/purchases?mine=true", nil)},
		{"finance_customer_record", list[customer](finance, "/v1/finance/me/customers", nil)},
		{"projects", list[project](projects, "/v1/projects?mine=true", nil)},
		{"project_tasks", list[task](projects, "/v1/projects/me/tasks", nil)},
		{"sales_orders_created", list[order](client("sales", u.Sales), "/v1/sales/me/orders", nil)},
		{"inventory_activity", list[activity](inventory, "/v1/inventory/me/activity", nil)},
		{"inventory_issues_reported", list[issue](inventory, "/v1/inventory/me/issues", nil)},
		{"device_prints", list[devicePrint](client("devices", u.Devices), "/v1/devices/me/prints", nil)},
		{"profile_files", list[file](files, "/v1/files?owner=atl:members:*:member/{user}", nil)},
		{"files_uploaded", list[upload](files, "/v1/files/me/uploads", nil)},
		{"notifications", list[notification](notifications, "/v1/notifications", nil)},
		{"notification_preferences", one[preferences](notifications, "/v1/notifications/preferences")},
		{"webhooks", list[webhook](notifications, "/v1/notifications/webhooks", nil)},
		{"discord_account", one[discordLink](client("discord", u.Discord), "/v1/discord/me/link")},
		{"audit_records", list[auditRecord](client("audit", u.Audit), "/v1/audit/me/records", nil)},
	}}
}

type login struct {
	Time      time.Time `json:"time"`
	IP        string    `json:"ip,omitempty"`
	UserAgent string    `json:"user_agent,omitempty"`
	Outcome   string    `json:"outcome"`
	Reason    string    `json:"reason,omitempty"`
	Source    string    `json:"source"`
}

type assignment struct {
	RoleID    string     `json:"role_id"`
	Source    string     `json:"source"`
	Active    bool       `json:"active"`
	CreatedAt time.Time  `json:"created_at"`
	RemovedAt *time.Time `json:"removed_at,omitempty"`
}

type apiKey struct {
	ID     string `json:"id"`
	Prefix string `json:"prefix"`
	Name   string `json:"name"`
	Grants []struct {
		Permission string `json:"permission"`
		Resource   string `json:"resource"`
	} `json:"grants"`
	AllowedCIDRs []string   `json:"allowed_cidrs"`
	CreatedAt    time.Time  `json:"created_at"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	LastUsedAt   *time.Time `json:"last_used_at,omitempty"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty"`
}

type factor struct {
	Kind       string     `json:"kind"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

type loan struct {
	ID        string `json:"id"`
	SiteID    string `json:"site_id"`
	ProjectID string `json:"project_id,omitempty"`
	Borrower  struct {
		DisplayName string `json:"display_name"`
	} `json:"borrower"`
	Lines []struct {
		ItemID     string     `json:"item_id"`
		Name       string     `json:"name"`
		ReturnedAt *time.Time `json:"returned_at,omitempty"`
	} `json:"lines"`
	Purpose   string `json:"purpose,omitempty"`
	Status    string `json:"status"`
	Signature *struct {
		SignerName string    `json:"signer_name"`
		SignedAt   time.Time `json:"signed_at"`
	} `json:"signature,omitempty"`
	Returns []struct {
		At            time.Time `json:"at"`
		ItemIDs       []string  `json:"item_ids"`
		ConditionNote string    `json:"condition_note,omitempty"`
	} `json:"returns"`
	CreatedAt   time.Time  `json:"created_at"`
	DueAt       time.Time  `json:"due_at"`
	ApprovedAt  *time.Time `json:"approved_at,omitempty"`
	ReturnedAt  *time.Time `json:"returned_at,omitempty"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`
}

// createdSheet has no detail: the borrower may be someone else.
type createdSheet struct {
	ID        string    `json:"id"`
	SiteID    string    `json:"site_id"`
	Status    string    `json:"status"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type event struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	SiteID      string    `json:"site_id"`
	Location    string    `json:"location"`
	Visibility  string    `json:"visibility"`
	CreatedAt   time.Time `json:"created_at"`
}

type calendarLink struct {
	CreatedAt time.Time `json:"created_at"`
}

type expense struct {
	ID              string     `json:"id"`
	SiteID          string     `json:"site_id"`
	ProjectID       string     `json:"project_id,omitempty"`
	Title           string     `json:"title"`
	Date            string     `json:"date"`
	Category        string     `json:"category"`
	AmountCents     int64      `json:"amount_cents"`
	VATCents        int64      `json:"vat_cents"`
	PaidCents       int64      `json:"paid_cents"`
	ReceiptFileIDs  []string   `json:"receipt_file_ids"`
	Status          string     `json:"status"`
	DecisionComment string     `json:"decision_comment,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	SubmittedAt     *time.Time `json:"submitted_at,omitempty"`
	DecidedAt       *time.Time `json:"decided_at,omitempty"`
}

type purchase struct {
	ID              string    `json:"id"`
	SiteID          string    `json:"site_id"`
	ProjectID       string    `json:"project_id,omitempty"`
	Title           string    `json:"title"`
	Justification   string    `json:"justification,omitempty"`
	Status          string    `json:"status"`
	DecisionComment string    `json:"decision_comment,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type project struct {
	ID        string    `json:"id"`
	SiteID    string    `json:"site_id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type file struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	Purpose     string    `json:"purpose,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type notification struct {
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
}

type preferences struct {
	Types []struct {
		Type       string   `json:"type"`
		Channels   []string `json:"channels"`
		Customised bool     `json:"customised"`
	} `json:"types"`
}

type webhook struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Name      string    `json:"name"`
	URLHint   string    `json:"url_hint"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

type discordLink struct {
	Linked        bool       `json:"linked"`
	DiscordUserID string     `json:"discord_user_id,omitempty"`
	Username      string     `json:"username,omitempty"`
	LinkedAt      *time.Time `json:"linked_at,omitempty"`
}
