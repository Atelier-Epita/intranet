package envelope

import "time"

// Event types (topic signatures.envelope.v1). Owner services react to completed, rejected and
// cancelled through the owner ARN.
const (
	EventCreated   = "signatures.envelope.created"
	EventSigned    = "signatures.envelope.signed"
	EventCompleted = "signatures.envelope.completed"
	EventRejected  = "signatures.envelope.rejected"
	EventCancelled = "signatures.envelope.cancelled"
)

// Topic is the Kafka topic of envelope events.
const Topic = "signatures.envelope.v1"

// EventData is the payload of every envelope event (identifiers only, no PII).
type EventData struct {
	EnvelopeID        string     `json:"envelope_id"`
	Owner             string     `json:"owner"`
	Kind              string     `json:"kind"`
	Site              string     `json:"site"`
	Status            string     `json:"status"`
	SignedCount       int        `json:"signed_count"`
	SignerCount       int        `json:"signer_count"`
	SignedFileID      string     `json:"signed_file_id,omitempty"`
	CertificateFileID string     `json:"certificate_file_id,omitempty"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
}

func eventData(e Envelope) EventData {
	signed := 0
	for _, s := range e.Signers {
		if s.SignedAt != nil {
			signed++
		}
	}
	return EventData{EnvelopeID: e.ID, Owner: e.Owner, Kind: e.Kind, Site: e.Site, Status: e.Status,
		SignedCount: signed, SignerCount: len(e.Signers), SignedFileID: e.SignedFileID,
		CertificateFileID: e.CertificateFileID, CompletedAt: e.CompletedAt}
}
