package envelope

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/signatures/internal/documenso"
	"github.com/Atelier-Epita/intranet/services/signatures/internal/store"
)

// Provider is the e-signature backend (Documenso).
type Provider interface {
	Create(ctx context.Context, in documenso.NewEnvelope) (string, error)
	Distribute(ctx context.Context, id string) ([]documenso.Recipient, error)
	Get(ctx context.Context, id string) (documenso.Envelope, error)
	DownloadSigned(ctx context.Context, itemID string) ([]byte, error)
	DownloadCertificate(ctx context.Context, id string) ([]byte, error)
	Cancel(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
}

// Archive stores signed documents in the files service.
type Archive interface {
	Upload(ctx context.Context, owner string, parents []string, name, purpose string, data []byte) (string, error)
}

// Service handles envelope commands.
type Service struct {
	Store    *store.Store
	Provider Provider
	Archive  Archive
	// MaxBytes bounds a document to sign.
	MaxBytes int64
	// DeleteAfterArchive removes completed documents from the provider once archived.
	DeleteAfterArchive bool
	Log                *slog.Logger
	Now                func() time.Time
}

var errNotFound = problem.NotFound("envelope_not_found", "envelope not found")

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func unavailable(err error) error { return problem.Unavailable("envelope store unavailable").Wrap(err) }

// Create sends the document to the provider, distributes it without e-mail and records the
// envelope. The owner must belong to the calling service.
func (s *Service) Create(ctx context.Context, in CreateInput) (Envelope, error) {
	caller := principal.FromContext(ctx).ID
	owner, err := in.Validate(caller, s.MaxBytes)
	if err != nil {
		return Envelope{}, err
	}
	id := ids.New()
	recipients := make([]documenso.NewRecipient, len(in.Signers))
	for i, sg := range in.Signers {
		fields := make([]documenso.Field, len(sg.Fields))
		for j, f := range sg.Fields {
			fields[j] = documenso.Field{Type: f.Type, Page: f.Page, X: f.X, Y: f.Y, Width: f.Width, Height: f.Height}
		}
		recipients[i] = documenso.NewRecipient{Name: strings.TrimSpace(sg.Name), Email: strings.ToLower(strings.TrimSpace(sg.Email)),
			Role: "SIGNER", Order: i + 1, Fields: fields}
	}
	lang := in.Language
	if lang == "" {
		lang = "fr"
	}
	pid, err := s.Provider.Create(ctx, documenso.NewEnvelope{Title: strings.TrimSpace(in.Title), ExternalID: id, Language: lang,
		RedirectURL: in.RedirectURL, Recipients: recipients, FileName: id + ".pdf", PDF: in.Document})
	if err != nil {
		return Envelope{}, err
	}
	sent, err := s.Provider.Distribute(ctx, pid)
	if err != nil {
		s.discard(ctx, pid)
		return Envelope{}, err
	}
	signers, err := matchSigners(sent, len(in.Signers))
	if err != nil {
		s.discard(ctx, pid)
		return Envelope{}, err
	}
	now := s.now()
	e := Envelope{ID: id, Owner: owner.String(), Parents: nonNil(in.Parents), Service: caller, Site: owner.Site,
		Kind: strings.TrimSpace(in.Kind), ProviderID: pid, Status: StatusPending, Signers: signers,
		CreatedBy: caller, CreatedAt: now, UpdatedAt: now}
	err = s.commit(ctx, e, "create", EventCreated, func(ctx context.Context) error {
		_, err := s.Store.Envelopes.InsertOne(ctx, e)
		return err
	})
	if err != nil {
		s.discard(ctx, pid)
		return Envelope{}, unavailable(err)
	}
	return e, nil
}

// matchSigners maps the distributed recipients to signers by signing order.
func matchSigners(sent []documenso.Recipient, n int) ([]Signer, error) {
	out := make([]Signer, n)
	seen := 0
	for _, r := range sent {
		if r.SigningOrder == nil || *r.SigningOrder < 1 || *r.SigningOrder > n || r.Token == "" {
			continue
		}
		i := *r.SigningOrder - 1
		if out[i].Token == "" {
			seen++
		}
		out[i] = Signer{Index: i, Token: r.Token, SigningURL: r.SigningURL}
	}
	if seen != n {
		return nil, problem.BadGateway("documenso answered unexpected recipients")
	}
	return out, nil
}

// discard best-effort removes a provider document that could not be recorded.
func (s *Service) discard(ctx context.Context, pid string) {
	ctx = context.WithoutCancel(ctx)
	if err := s.Provider.Delete(ctx, pid); err != nil {
		s.Log.WarnContext(ctx, "orphan documenso envelope", "provider_id", pid, "err", err)
	}
}

// Get returns an envelope of the calling service.
func (s *Service) Get(ctx context.Context, id string) (Envelope, error) {
	if !ids.Valid(id) {
		return Envelope{}, errNotFound
	}
	e, found, err := store.Get[Envelope](ctx, s.Store.Envelopes, bson.D{{Key: "_id", Value: id}})
	switch {
	case err != nil:
		return e, unavailable(err)
	case !found || e.Service != principal.FromContext(ctx).ID:
		return Envelope{}, errNotFound
	}
	return e, nil
}

// Cancel withdraws a pending envelope; cancelling a cancelled one is a no-op.
func (s *Service) Cancel(ctx context.Context, id string) (Envelope, error) {
	e, err := s.Get(ctx, id)
	if err != nil || e.Status == StatusCancelled {
		return e, err
	}
	if !e.Open() {
		return e, problem.Conflict("envelope_closed", "only pending envelopes can be cancelled")
	}
	if err := s.Provider.Cancel(ctx, e.ProviderID); err != nil && !errors.Is(err, documenso.ErrNotFound) {
		return e, err
	}
	e.ProviderDeleted = s.Provider.Delete(ctx, e.ProviderID) == nil
	return s.transition(ctx, e, StatusCancelled, "cancel", EventCancelled)
}

// transition records a new status (and signer states) of an envelope.
func (s *Service) transition(ctx context.Context, e Envelope, status, action, event string) (Envelope, error) {
	prev := e.UpdatedAt
	e.Status, e.UpdatedAt, e.LockUntil = status, s.now(), nil
	err := s.commit(ctx, e, action, event, func(ctx context.Context) error {
		return s.replace(ctx, e, prev)
	})
	return e, err
}

// replace writes e if it was not modified since prev.
func (s *Service) replace(ctx context.Context, e Envelope, prev time.Time) error {
	res, err := s.Store.Envelopes.ReplaceOne(ctx, bson.D{{Key: "_id", Value: e.ID}, {Key: "updated_at", Value: prev}}, e)
	if err != nil {
		return unavailable(err)
	}
	if res.MatchedCount == 0 {
		return problem.Conflict("concurrent_modification", "envelope was modified concurrently, retry")
	}
	return nil
}

// commit runs write with the audit record and the event of action.
func (s *Service) commit(ctx context.Context, e Envelope, action, event string, write func(context.Context) error) error {
	rec := store.Record(ctx, "signatures.envelope."+action, e.ARN()).WithRef("owner", e.Owner)
	ev, err := cloudevent.New(ctx, store.Service, event, e.ID, eventData(e))
	if err != nil {
		return problem.Internal(err)
	}
	ev.Site = e.Site
	return s.Store.Tx(ctx, []audit.Record{rec}, []cloudevent.Event{ev}, write)
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
