// Package esign holds what quotes need to be signed electronically (Documenso, through the
// signatures service): the stored state, the signers and the signing sessions.
package esign

import (
	"context"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
)

// RoleCustomer is the role of the signer: only customers sign.
const RoleCustomer = "customer"

// maxName bounds a signer name.
const maxName = 120

// Request is a signature request in progress. Roles lists the signers in envelope order.
type Request struct {
	EnvelopeID  string    `bson:"envelope_id" json:"-"`
	Roles       []string  `bson:"roles" json:"roles"`
	RequestedBy string    `bson:"requested_by" json:"requested_by"`
	RequestedAt time.Time `bson:"requested_at" json:"requested_at"`
}

// Signature references the signed copy and its certificate, files of the document.
type Signature struct {
	EnvelopeID        string    `bson:"envelope_id" json:"-"`
	FileID            string    `bson:"file_id" json:"file_id"`
	CertificateFileID string    `bson:"certificate_file_id,omitempty" json:"certificate_file_id,omitempty"`
	SignedAt          time.Time `bson:"signed_at" json:"signed_at"`
}

// Input names the person who signs, printed on the document and never stored in clear.
type Input struct {
	CustomerName string `json:"customer_name"`
}

// Validate trims the names; an empty one falls back to the party of the document.
func (in *Input) Validate() error {
	f := map[string]string{}
	in.CustomerName = strings.TrimSpace(in.CustomerName)
	if len([]rune(in.CustomerName)) > maxName {
		f["customer_name"] = "max"
	}
	return problem.Invalid(f)
}

// Signer is the state of a signer, with the signing session until then.
type Signer struct {
	Role     string           `json:"role"`
	SignedAt *time.Time       `json:"signed_at,omitempty"`
	Session  *signing.Session `json:"session,omitempty"`
}

// Status is the progress of a signature request.
type Status struct {
	Signers []Signer `json:"signers"`
}

// Document is a document to send for signature.
type Document struct {
	Owner   arn.ARN
	Parents []arn.ARN
	Kind    string
	Title   string
	PDF     []byte
	// Signers are in the order of the envelope.
	Signers []signing.Signer
	Roles   []string
}

// Service sends documents to the signatures service.
type Service struct {
	Client *signing.Client
	// Redirect is the page shown after signing.
	Redirect string
}

// Send creates the envelope of d and returns its request.
func (s *Service) Send(ctx context.Context, d Document, now time.Time) (*Request, error) {
	parents := make([]string, len(d.Parents))
	for i, p := range d.Parents {
		parents[i] = p.String()
	}
	env, err := s.Client.Create(ctx, signing.NewEnvelope{Owner: d.Owner.String(), Parents: parents, Kind: d.Kind,
		Title: d.Title, Language: "fr", RedirectURL: s.Redirect, Document: d.PDF, Signers: d.Signers})
	if err != nil {
		return nil, err
	}
	return &Request{EnvelopeID: env.ID, Roles: d.Roles, RequestedBy: principal.FromContext(ctx).ID, RequestedAt: now}, nil
}

// Status reads the progress of r.
func (s *Service) Status(ctx context.Context, r *Request) (Status, error) {
	if r == nil {
		return Status{}, ErrNotRequested
	}
	env, err := s.Client.Get(ctx, r.EnvelopeID)
	if err != nil {
		return Status{}, err
	}
	if env.Status != signing.StatusPending || len(env.Signers) != len(r.Roles) {
		return Status{}, signing.ErrClosed
	}
	out := Status{Signers: make([]Signer, len(r.Roles))}
	for i, role := range r.Roles {
		out.Signers[i] = Signer{Role: role, SignedAt: env.Signers[i].SignedAt}
		if env.Signers[i].SignedAt != nil {
			continue
		}
		session, err := env.Session(i)
		if err != nil {
			return Status{}, err
		}
		out.Signers[i].Session = &session
	}
	return out, nil
}

// ErrNotRequested is the answer when no signature is in progress.
var ErrNotRequested = problem.Conflict("signature_not_requested", "no signature is in progress on this document")

// SignatureOf returns the signature of a completed envelope.
func SignatureOf(env signing.Envelope, now time.Time) (*Signature, error) {
	if env.SignedFileID == "" {
		return nil, problem.BadGateway("completed envelope without signed document")
	}
	at := now
	if env.CompletedAt != nil {
		at = env.CompletedAt.UTC().Truncate(time.Millisecond)
	}
	return &Signature{EnvelopeID: env.ID, FileID: env.SignedFileID, CertificateFileID: env.CertificateFileID, SignedAt: at}, nil
}

// OwnerID returns the ID of the document of type typ owning env, "" for another owner.
func OwnerID(env signing.Envelope, typ string) string {
	o, err := arn.Parse(env.Owner)
	if err != nil || o.Service != "finance" || len(o.Path) != 1 || o.Leaf().Type != typ {
		return ""
	}
	return o.Leaf().ID
}
