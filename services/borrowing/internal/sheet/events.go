package sheet

import "time"

// Event types published on borrowing.sheet.v1 and borrowing.reminder.v1.
const (
	EventCreated       = "borrowing.sheet.created"
	EventUpdated       = "borrowing.sheet.updated"
	EventSignRequested = "borrowing.sheet.signature_requested"
	EventSignDeclined  = "borrowing.sheet.signature_declined"
	EventSubmitted     = "borrowing.sheet.submitted"
	EventApproved      = "borrowing.sheet.approved"
	EventCheckedOut    = "borrowing.sheet.checked_out"
	EventItemsReturned = "borrowing.sheet.items_returned"
	EventReturned      = "borrowing.sheet.returned"
	EventCancelled     = "borrowing.sheet.cancelled"
	EventDueSoon       = "borrowing.reminder.due_soon"
	EventOverdue       = "borrowing.reminder.overdue"
)

// CreatedData is the payload of borrowing.sheet.created (identifiers only).
type CreatedData struct {
	SheetID      string    `bson:"sheet_id" json:"sheet_id"`
	SiteID       string    `bson:"site_id" json:"site_id"`
	ProjectID    string    `bson:"project_id,omitempty" json:"project_id,omitempty"`
	BorrowerKind string    `bson:"borrower_kind" json:"borrower_kind"`
	MemberID     string    `bson:"member_id,omitempty" json:"member_id,omitempty"`
	PersonID     string    `bson:"person_id,omitempty" json:"person_id,omitempty"`
	ItemIDs      []string  `bson:"item_ids" json:"item_ids"`
	DueAt        time.Time `bson:"due_at" json:"due_at"`
}

// UpdatedData is the payload of borrowing.sheet.updated.
type UpdatedData struct {
	SheetID string   `bson:"sheet_id" json:"sheet_id"`
	Fields  []string `bson:"fields" json:"fields"`
}

// SigningData is the payload of borrowing.sheet.signature_requested and
// borrowing.sheet.signature_declined (Reason: rejected, cancelled or withdrawn).
type SigningData struct {
	SheetID    string `bson:"sheet_id" json:"sheet_id"`
	EnvelopeID string `bson:"envelope_id" json:"envelope_id"`
	Reason     string `bson:"reason,omitempty" json:"reason,omitempty"`
}

// SubmittedData is the payload of borrowing.sheet.submitted (signed, awaiting approval).
type SubmittedData struct {
	SheetID         string    `bson:"sheet_id" json:"sheet_id"`
	EnvelopeID      string    `bson:"envelope_id" json:"envelope_id"`
	SignatureFileID string    `bson:"signature_file_id" json:"signature_file_id"`
	SignedAt        time.Time `bson:"signed_at" json:"signed_at"`
}

// ApprovedData is the payload of borrowing.sheet.approved.
type ApprovedData struct {
	SheetID    string `bson:"sheet_id" json:"sheet_id"`
	ApprovedBy string `bson:"approved_by" json:"approved_by"`
}

// CheckedOutData is the payload of borrowing.sheet.checked_out (consumed by inventory).
type CheckedOutData struct {
	SheetID string   `bson:"sheet_id" json:"sheet_id"`
	SiteID  string   `bson:"site_id" json:"site_id"`
	ItemIDs []string `bson:"item_ids" json:"item_ids"`
}

// ItemsReturnedData is the payload of borrowing.sheet.items_returned (consumed by inventory).
type ItemsReturnedData struct {
	SheetID string   `bson:"sheet_id" json:"sheet_id"`
	ItemIDs []string `bson:"item_ids" json:"item_ids"`
}

// ResolvedData is the payload of borrowing.sheet.returned and borrowing.sheet.cancelled.
type ResolvedData struct {
	SheetID string `bson:"sheet_id" json:"sheet_id"`
	SiteID  string `bson:"site_id" json:"site_id"`
}

// ReminderData is the payload of borrowing.reminder.* (identifiers only: notifications resolve
// the member contact; external contacts are fetched from borrowing later).
type ReminderData struct {
	SheetID      string    `bson:"sheet_id" json:"sheet_id"`
	SiteID       string    `bson:"site_id" json:"site_id"`
	BorrowerKind string    `bson:"borrower_kind" json:"borrower_kind"`
	MemberID     string    `bson:"member_id,omitempty" json:"member_id,omitempty"`
	PersonID     string    `bson:"person_id,omitempty" json:"person_id,omitempty"`
	Channels     []string  `bson:"channels" json:"channels"`
	DueAt        time.Time `bson:"due_at" json:"due_at"`
	ItemIDs      []string  `bson:"item_ids" json:"item_ids"`
}
