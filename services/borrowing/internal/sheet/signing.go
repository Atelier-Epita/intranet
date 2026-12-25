package sheet

import (
	"context"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/document"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
)

// EnvelopeKind is the kind of the borrowing sheet envelopes.
const EnvelopeKind = "borrowing_sheet"

// Reasons of borrowing.sheet.signature_declined.
const (
	ReasonRejected  = "rejected"
	ReasonCancelled = "cancelled"
	ReasonWithdrawn = "withdrawn"
)

// RequestSignature renders the sheet and sends it to the borrower for signature. The draft needs
// at least one item, a future due date and, for external borrowers, an ID photo.
func (s *Service) RequestSignature(ctx context.Context, id string) (Sheet, error) {
	sh, err := s.Load(ctx, id)
	if err != nil {
		return sh, err
	}
	if err := s.checkSubmittable(ctx, sh); err != nil {
		return sh, err
	}
	name := s.borrowerName(ctx, sh.Borrower, sh.Borrower.Name)
	doc, err := document.Render(s.documentOf(sh, name))
	if err != nil {
		return sh, problem.Internal(err)
	}
	fields := make([]signing.Field, len(doc.Fields))
	for i, f := range doc.Fields {
		fields[i] = signing.Field{Type: f.Type, Page: f.Page, X: f.X, Y: f.Y, Width: f.Width, Height: f.Height}
	}
	parents := make([]string, 0, 2)
	for _, p := range sh.Parents() {
		parents = append(parents, p.String())
	}
	env, err := s.Signatures.Create(ctx, signing.NewEnvelope{
		Owner: sh.signatureARN().String(), Parents: parents, Kind: EnvelopeKind, Language: "fr", Document: doc.PDF,
		Title:       "Fiche d'emprunt " + document.Reference(sh.ID),
		RedirectURL: strings.ReplaceAll(s.SignedRedirect, "{id}", sh.ID),
		Signers:     []signing.Signer{{Name: name, Fields: fields}},
	})
	if err != nil {
		return sh, err
	}
	now := s.Now.Now()
	sh.Status = StatusSigning
	sh.Signing = &Signing{EnvelopeID: env.ID, RequestedBy: principal.FromContext(ctx).ID, RequestedAt: now}
	err = s.save(ctx, &sh, sh.Version, "request_signature",
		eventstore.Change{Type: EventSignRequested, Data: SigningData{SheetID: sh.ID, EnvelopeID: env.ID}})
	if err != nil {
		s.dropEnvelope(ctx, env.ID)
	}
	return sh, err
}

// checkSubmittable reports why a sheet cannot be sent for signature.
func (s *Service) checkSubmittable(ctx context.Context, sh Sheet) error {
	switch {
	case sh.Status != StatusDraft:
		return problem.Conflict("sheet_not_draft", "only drafts can be sent for signature")
	case len(sh.ItemIDs) == 0:
		return problem.Validation(map[string]string{"item_ids": "required"})
	case !sh.DueAt.After(s.Now.Now()):
		return problem.Validation(map[string]string{"due_at": "future"})
	}
	if sh.Borrower.Kind == KindExternal {
		p, err := s.Persons.Load(ctx, sh.Borrower.PersonID)
		if err != nil {
			return err
		}
		if p.PhotoKey == "" || p.Status != person.StatusActive {
			return problem.Conflict("identity_photo_required", "an identity document photo is required")
		}
	}
	return nil
}

func (s *Service) documentOf(sh Sheet, name string) document.Sheet {
	lines := make([]document.Line, len(sh.Lines))
	for i, l := range sh.Lines {
		lines[i] = document.Line{Name: l.Name, ShortCode: l.ShortCode}
	}
	return document.Sheet{ID: sh.ID, Site: sh.SiteID, BorrowerName: name, External: sh.Borrower.Kind == KindExternal,
		ProjectID: sh.ProjectID, Purpose: sh.Purpose, CreatedAt: sh.CreatedAt, DueAt: sh.DueAt, Lines: lines}
}

// dropEnvelope cancels an envelope the sheet no longer needs; failures are only logged (the
// signatures reconciliation keeps it pending until it expires or is cancelled by hand).
func (s *Service) dropEnvelope(ctx context.Context, envelopeID string) {
	if err := s.Signatures.Drop(ctx, envelopeID); err != nil {
		s.Log.WarnContext(ctx, "signature request not cancelled", "envelope", envelopeID, "err", err)
	}
}

// Session returns the signing session of a sheet awaiting signature.
func (s *Service) Session(ctx context.Context, sh Sheet) (signing.Session, error) {
	if sh.Status != StatusSigning || sh.Signing == nil {
		return signing.Session{}, problem.Conflict("sheet_not_signing", "the sheet is not awaiting signature")
	}
	env, err := s.Signatures.Get(ctx, sh.Signing.EnvelopeID)
	if err != nil {
		return signing.Session{}, err
	}
	return env.Session(0)
}

// Refresh reads the signature request again (after the signer finished) and applies it.
func (s *Service) Refresh(ctx context.Context, id string) (Sheet, error) {
	sh, err := s.Load(ctx, id)
	if err != nil || sh.Status != StatusSigning || sh.Signing == nil {
		return sh, err
	}
	env, err := s.Signatures.Refresh(ctx, sh.Signing.EnvelopeID, sh.ARN().String())
	if err != nil {
		return sh, err
	}
	return s.Apply(ctx, env)
}

// Withdraw cancels the signature request and puts the sheet back in draft (to edit it).
func (s *Service) Withdraw(ctx context.Context, id string) (Sheet, error) {
	sh, err := s.Load(ctx, id)
	if err != nil {
		return sh, err
	}
	if sh.Status != StatusSigning || sh.Signing == nil {
		return sh, problem.Conflict("sheet_not_signing", "the sheet is not awaiting signature")
	}
	envelopeID := sh.Signing.EnvelopeID
	if err := s.decline(ctx, &sh, ReasonWithdrawn); err != nil {
		return sh, err
	}
	s.dropEnvelope(ctx, envelopeID)
	return sh, nil
}

// Apply records the outcome of the signature request of a sheet. Envelopes of other owners,
// stale envelopes and sheets no longer awaiting signature are ignored (idempotent).
func (s *Service) Apply(ctx context.Context, env signing.Envelope) (Sheet, error) {
	owner, err := arn.Parse(env.Owner)
	if err != nil {
		return Sheet{}, nil
	}
	id, _, ok := OwnerOf(owner)
	if !ok {
		return Sheet{}, nil
	}
	sh, err := s.Load(ctx, id)
	if problem.From(err).Code == "sheet_not_found" || (err == nil && sh.SiteID != owner.Site) {
		return sh, nil
	}
	if err == nil && sh.Borrower.Erased && env.Status == signing.StatusCompleted {
		return sh, s.deleteSigned(ctx, env.SignedFileID, env.CertificateFileID) // signed after the erasure
	}
	if err != nil || sh.Status != StatusSigning || sh.Signing == nil || sh.Signing.EnvelopeID != env.ID {
		return sh, err
	}
	switch env.Status {
	case signing.StatusCompleted:
		return sh, s.signed(ctx, &sh, env)
	case signing.StatusRejected:
		return sh, s.decline(ctx, &sh, ReasonRejected)
	case signing.StatusCancelled:
		return sh, s.decline(ctx, &sh, ReasonCancelled)
	}
	return sh, nil
}

func (s *Service) signed(ctx context.Context, sh *Sheet, env signing.Envelope) error {
	if env.SignedFileID == "" {
		return problem.BadGateway("completed envelope without signed document")
	}
	now := s.Now.Now()
	at := now
	if env.CompletedAt != nil {
		at = env.CompletedAt.UTC().Truncate(time.Millisecond)
	}
	sh.Signature = &Signature{EnvelopeID: env.ID, FileID: env.SignedFileID, CertificateFileID: env.CertificateFileID,
		SignerName: sh.Borrower.Name, SignedAt: at}
	sh.Status, sh.SubmittedAt, sh.Signing = StatusPending, &now, nil
	data := SubmittedData{SheetID: sh.ID, EnvelopeID: env.ID, SignatureFileID: env.SignedFileID, SignedAt: at}
	return s.save(ctx, sh, sh.Version, "submit", eventstore.Change{Type: EventSubmitted, Data: data})
}

func (s *Service) decline(ctx context.Context, sh *Sheet, reason string) error {
	envelopeID := sh.Signing.EnvelopeID
	sh.Status, sh.Signing = StatusDraft, nil
	return s.save(ctx, sh, sh.Version, "decline_signature", eventstore.Change{Type: EventSignDeclined,
		Data: SigningData{SheetID: sh.ID, EnvelopeID: envelopeID, Reason: reason}})
}
