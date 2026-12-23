package agreement

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

// Service manages the documents and their signatures.
type Service struct {
	Store   *store.Store
	Members *member.Service
	Files   *svcclient.Files
	Signing *signing.Client
	// Redirect is the page shown after signing.
	Redirect string
	Now      clock.Func
	Log      *slog.Logger
}

// Get returns a document.
func (s *Service) Get(ctx context.Context, id string) (Document, error) {
	d, found, err := mongox.Get[Document](ctx, s.Store.Documents, mongox.ByID(id))
	if err == nil && !found {
		return d, ErrNotFound
	}
	return d, unavailable(err)
}

// List returns the documents by ID, archived ones included on request.
func (s *Service) List(ctx context.Context, archived bool, after string, limit int) ([]Document, error) {
	f := bson.D{}
	if !archived {
		f = append(f, bson.E{Key: "archived_at", Value: nil})
	}
	out, err := mongox.Page[Document](ctx, s.Store.Documents, f, after, limit)
	return out, unavailable(err)
}

// Versions returns the published versions of a document, newest first.
func (s *Service) Versions(ctx context.Context, id, before string, limit int) ([]Version, error) {
	out, err := mongox.PageDesc[Version](ctx, s.Store.DocumentVersions, bson.D{{Key: "document_id", Value: id}}, before, limit)
	return out, unavailable(err)
}

func (d Document) event(typ string) docstore.Event {
	data := EventData{DocumentID: d.ID, Title: d.Title, Blocking: d.Blocking}
	if d.Current != nil {
		data.Version, data.RequiresSignature = d.Current.Number, d.Current.RequiresSignature
	}
	return docstore.Event{Type: typ, Subject: d.ID, Data: data}
}

// Create adds a document without version: members see it once a version is published.
func (s *Service) Create(ctx context.Context, in Input) (Document, error) {
	title, err := cleanTitle(in.Title)
	if err != nil {
		return Document{}, err
	}
	now := s.Now.Now()
	d := Document{ID: ids.New(), Rev: 1, Title: title, Blocking: in.Blocking, CreatedAt: now, UpdatedAt: now}
	return d, s.tx(ctx, "members.document.create", d, EventCreated, func(ctx context.Context) error {
		_, err := s.Store.Documents.InsertOne(ctx, d)
		return err
	})
}

// Update changes the title or the rules of a document, archives it or restores it.
func (s *Service) Update(ctx context.Context, id string, p Patch) (Document, error) {
	d, err := s.Get(ctx, id)
	if err != nil {
		return d, err
	}
	now := s.Now.Now()
	if p.Title != nil {
		if d.Title, err = cleanTitle(*p.Title); err != nil {
			return d, err
		}
	}
	if p.Blocking != nil {
		d.Blocking = *p.Blocking
	}
	switch {
	case p.Archived == nil:
	case !*p.Archived:
		d.ArchivedAt = nil
	case d.ArchivedAt == nil:
		d.ArchivedAt = &now
	}
	d.UpdatedAt = now
	return d, s.tx(ctx, "members.document.update", d, EventUpdated, func(ctx context.Context) error { return s.replace(ctx, &d) })
}

// Publish makes a PDF attached to the document its current version.
func (s *Service) Publish(ctx context.Context, id string, in PublishInput) (Document, error) {
	note := strings.TrimSpace(in.ChangeNote)
	if len([]rune(note)) > maxNote {
		return Document{}, problem.Validation(map[string]string{"change_note": "max"})
	}
	d, err := s.Get(ctx, id)
	if err != nil {
		return d, err
	}
	if d.ArchivedAt != nil {
		return d, problem.Conflict("document_archived", "the document is archived")
	}
	sum, err := s.checkFile(ctx, d, in.FileID)
	if err != nil {
		return d, err
	}
	now := s.Now.Now()
	v := Version{ID: ids.New(), DocumentID: d.ID, Number: 1, FileID: in.FileID, SHA256: sum, ChangeNote: note,
		RequiresSignature: in.RequiresSignature || d.Current == nil, PublishedAt: now, PublishedBy: principal.FromContext(ctx).ID}
	if d.Current != nil {
		v.Number = d.Current.Number + 1
	}
	if v.RequiresSignature {
		d.Required = v.Number
	}
	d.Current, d.UpdatedAt = &v, now
	return d, s.tx(ctx, "members.document.publish", d, EventPublished, func(ctx context.Context) error {
		if err := s.replace(ctx, &d); err != nil {
			return err
		}
		_, err := s.Store.DocumentVersions.InsertOne(ctx, v)
		return err
	})
}

// checkFile makes sure the file belongs to d and is a PDF a signature page can be added to.
func (s *Service) checkFile(ctx context.Context, d Document, fileID string) (sum string, err error) {
	owner, err := s.Files.Owner(ctx, fileID)
	if errors.Is(err, svcclient.ErrNotFound) || (err == nil && owner != ARN(d.ID).String()) {
		return "", problem.Validation(map[string]string{"file_id": "not_attached"})
	}
	if err != nil {
		return "", err
	}
	b, err := s.Files.Download(ctx, fileID)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	sum = hex.EncodeToString(h[:])
	if _, _, err := withSignaturePage(ctx, b, page{Title: d.Title, Version: 1, SHA256: sum, Name: "-", Date: s.Now.Now()}); err != nil {
		s.Log.InfoContext(ctx, "document refused", "document", d.ID, "err", err)
		return "", problem.Validation(map[string]string{"file_id": "pdf"})
	}
	return sum, nil
}

// replace writes d unless it changed since it was read.
func (s *Service) replace(ctx context.Context, d *Document) error {
	next := *d
	next.Rev++
	res, err := s.Store.Documents.ReplaceOne(ctx, append(mongox.ByID(d.ID), bson.E{Key: "rev", Value: d.Rev}), next)
	if err == nil && res.MatchedCount == 0 {
		return errConflict
	}
	return err
}

// tx commits a document change with its event and audit record.
func (s *Service) tx(ctx context.Context, action string, d Document, event string, fn func(context.Context) error) error {
	return s.commit(ctx, docstore.Effects{Events: []docstore.Event{d.event(event)}}, action, ARN(d.ID).String(), fn)
}

func (s *Service) commit(ctx context.Context, eff docstore.Effects, action, resource string, fn func(context.Context) error) error {
	eff.Audit = append(eff.Audit, s.Store.Record(ctx, action, resource))
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) { return eff, fn(ctx) })
	if err == nil || problem.From(err).Status < 500 {
		return err
	}
	return unavailable(err)
}
