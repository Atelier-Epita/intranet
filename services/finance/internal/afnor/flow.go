package afnor

import "time"

// Syntaxes of a file (flowSyntax).
const (
	SyntaxCII     = "CII"
	SyntaxUBL     = "UBL"
	SyntaxFacturX = "Factur-X"
	SyntaxCDAR    = "CDAR"
)

// Processing rules (processingRule).
const (
	RuleB2B           = "B2B"
	RuleB2C           = "B2C"
	RuleB2BInt        = "B2BInt"
	RuleNotApplicable = "NotApplicable"
)

// Profiles (flowProfile).
const (
	ProfileCIUS      = "CIUS"
	ProfileUndefined = "Undefined"
)

// Flow types (flowType) the intranet reads.
const (
	TypeCustomerInvoice   = "CustomerInvoice"
	TypeSupplierInvoice   = "SupplierInvoice"
	TypeCustomerInvoiceLC = "CustomerInvoiceLC"
	TypeSupplierInvoiceLC = "SupplierInvoiceLC"
)

// Directions (flowDirection).
const (
	DirectionIn  = "In"
	DirectionOut = "Out"
)

// Acknowledgement statuses.
const (
	AckPending = "Pending"
	AckOk      = "Ok"
	AckError   = "Error"
)

// Versions of a file (docType).
const (
	DocOriginal = "Original"
	DocReadable = "ReadableView"
)

// File is a file to send.
type File struct {
	Name        string
	ContentType string
	Syntax      string
	Profile     string
	Rule        string
	TrackingID  string
	Data        []byte
}

// Where filters a search; empty fields are ignored.
type Where struct {
	UpdatedAfter *time.Time `json:"updatedAfter,omitempty"`
	TrackingID   string     `json:"trackingId,omitempty"`
}

// Detail explains an acknowledgement.
type Detail struct {
	Item          string `json:"item"`
	Level         string `json:"level"`
	ReasonCode    string `json:"reasonCode"`
	ReasonMessage string `json:"reasonMessage"`
}

// Flow is a file exchanged with the platform.
type Flow struct {
	ID              string    `json:"flowId"`
	Name            string    `json:"name"`
	TrackingID      string    `json:"trackingId"`
	Syntax          string    `json:"flowSyntax"`
	Direction       string    `json:"flowDirection"`
	Type            string    `json:"flowType"`
	Rule            string    `json:"processingRule"`
	SubmittedAt     time.Time `json:"submittedAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
	Acknowledgement struct {
		Status  string   `json:"status"`
		Details []Detail `json:"details"`
	} `json:"acknowledgement"`
}
