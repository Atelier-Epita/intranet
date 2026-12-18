package sheet

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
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

// Session is what the signer needs to sign: Token is a bearer secret of the borrower. QR is a PNG
// data URL of SigningURL, scanned by the borrower to sign on their phone.
type Session struct {
	Token      string `json:"token"`
	SigningURL string `json:"signing_url"`
	QR         string `json:"qr"`
}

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
	fields := make([]clients.EnvelopeField, len(doc.Fields))
	for i, f := range doc.Fields {
		fields[i] = clients.EnvelopeField{Type: f.Type, Page: f.Page, X: f.X, Y: f.Y, Width: f.Width, Height: f.Height}
	}
	parents := make([]string, 0, 2)
	for _, p := range sh.Parents() {
		parents = append(parents, p.String())
	}
	env, err := s.Signatures.Create(ctx, clients.NewEnvelope{
		Owner: sh.ARN().String(), Parents: parents, Kind: EnvelopeKind, Language: "fr", Document: doc.PDF,
		Title:       "Fiche d'emprunt " + document.Reference(sh.ID),
		RedirectURL: strings.ReplaceAll(s.SignedRedirect, "{id}", sh.ID),
		Signers:     []clients.EnvelopeSigner{{Name: name, Fields: fields}},
	})
	if err != nil {
		return sh, err
	}
	now, expected := s.now(), sh.Version
	sh.Status = StatusSigning
	sh.Signing = &Signing{EnvelopeID: env.ID, RequestedBy: principal.FromContext(ctx).ID, RequestedAt: now}
	err = s.save(ctx, &sh, expected, "request_signature",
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
		return wrongStatus("sheet_not_draft", "only drafts can be sent for signature")
	case len(sh.ItemIDs) == 0:
		return validation(map[string]string{"item_ids": "required"})
	case !sh.DueAt.After(s.now()):
		return validation(map[string]string{"due_at": "future"})
	}
	if sh.Borrower.Kind == KindExternal {
		p, err := s.Persons.Load(ctx, sh.Borrower.PersonID)
		if err != nil {
			return err
		}
		if p.PhotoKey == "" || p.Status != person.StatusActive {
			return wrongStatus("identity_photo_required", "an identity document photo is required")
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
	_, err := s.Signatures.Cancel(context.WithoutCancel(ctx), envelopeID)
	if err != nil && !errors.Is(err, clients.ErrNotFound) && problem.From(err).Code != "envelope_closed" {
		s.Log.WarnContext(ctx, "signature request not cancelled", "envelope", envelopeID, "err", err)
	}
}

// Session returns the signing session of a sheet awaiting signature.
func (s *Service) Session(ctx context.Context, sh Sheet) (Session, error) {
	if sh.Status != StatusSigning || sh.Signing == nil {
		return Session{}, wrongStatus("sheet_not_signing", "the sheet is not awaiting signature")
	}
	env, err := s.Signatures.Get(ctx, sh.Signing.EnvelopeID)
	if err != nil {
		return Session{}, err
	}
	if env.Status != clients.EnvelopePending || len(env.Signers) == 0 || env.Signers[0].Token == "" {
		return Session{}, wrongStatus("signature_closed", "the signature request is closed; refresh the sheet")
	}
	signer := env.Signers[0]
	png, err := qrcode.Encode(signer.SigningURL, qrcode.Medium, 512)
	if err != nil {
		return Session{}, problem.Internal(err)
	}
	return Session{Token: signer.Token, SigningURL: signer.SigningURL,
		QR: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)}, nil
}

// Refresh reads the signature request again (after the signer finished) and applies it.
func (s *Service) Refresh(ctx context.Context, id string) (Sheet, error) {
	sh, err := s.Load(ctx, id)
	if err != nil || sh.Status != StatusSigning || sh.Signing == nil {
		return sh, err
	}
	env, err := s.Signatures.Sync(ctx, sh.Signing.EnvelopeID)
	if errors.Is(err, clients.ErrNotFound) {
		env, err = clients.Envelope{ID: sh.Signing.EnvelopeID, Owner: sh.ARN().String(), Status: clients.EnvelopeCancelled}, nil
	}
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
		return sh, wrongStatus("sheet_not_signing", "the sheet is not awaiting signature")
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
func (s *Service) Apply(ctx context.Context, env clients.Envelope) (Sheet, error) {
	site, id, ok := SheetOf(env.Owner)
	if !ok {
		return Sheet{}, nil
	}
	sh, err := s.Load(ctx, id)
	if problem.From(err).Code == "sheet_not_found" || (err == nil && sh.SiteID != site) {
		return sh, nil
	}
	if err != nil || sh.Status != StatusSigning || sh.Signing == nil || sh.Signing.EnvelopeID != env.ID {
		return sh, err
	}
	switch env.Status {
	case clients.EnvelopeCompleted:
		return sh, s.signed(ctx, &sh, env)
	case clients.EnvelopeRejected:
		return sh, s.decline(ctx, &sh, ReasonRejected)
	case clients.EnvelopeCancelled:
		return sh, s.decline(ctx, &sh, ReasonCancelled)
	}
	return sh, nil
}

func (s *Service) signed(ctx context.Context, sh *Sheet, env clients.Envelope) error {
	if env.SignedFileID == "" {
		return problem.BadGateway("completed envelope without signed document")
	}
	now, expected := s.now(), sh.Version
	at := now
	if env.CompletedAt != nil {
		at = env.CompletedAt.UTC().Truncate(time.Millisecond)
	}
	sh.Signature = &Signature{EnvelopeID: env.ID, FileID: env.SignedFileID, CertificateFileID: env.CertificateFileID,
		SignerName: sh.Borrower.Name, SignedAt: at}
	sh.Status, sh.SubmittedAt, sh.Signing = StatusPending, &now, nil
	data := SubmittedData{SheetID: sh.ID, EnvelopeID: env.ID, SignatureFileID: env.SignedFileID, SignedAt: at}
	return s.save(ctx, sh, expected, "submit", eventstore.Change{Type: EventSubmitted, Data: data})
}

func (s *Service) decline(ctx context.Context, sh *Sheet, reason string) error {
	expected, envelopeID := sh.Version, sh.Signing.EnvelopeID
	sh.Status, sh.Signing = StatusDraft, nil
	return s.save(ctx, sh, expected, "decline_signature", eventstore.Change{Type: EventSignDeclined,
		Data: SigningData{SheetID: sh.ID, EnvelopeID: envelopeID, Reason: reason}})
}

// SheetOf returns the site and ID of the sheet named by an owner ARN.
func SheetOf(owner string) (site, id string, ok bool) {
	o, err := arn.Parse(owner)
	if err != nil || o.Service != "borrowing" || len(o.Path) != 1 || o.Leaf().Type != "sheet" || !ids.Valid(o.Leaf().ID) {
		return "", "", false
	}
	return o.Site, o.Leaf().ID, true
}
