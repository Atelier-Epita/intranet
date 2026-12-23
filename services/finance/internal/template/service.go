package template

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

const maxNote = 1000

var (
	errNotFound = problem.NotFound("template_not_found", "quote template not found")
	errConflict = problem.Conflict("concurrent_modification", "modified concurrently, retry")
)

// Version is a published template. Its files never change.
type Version struct {
	ID          string    `bson:"_id" json:"id"`
	Number      int       `bson:"number" json:"number"`
	ChangeNote  string    `bson:"change_note" json:"change_note"`
	PublishedAt time.Time `bson:"published_at" json:"published_at"`
	PublishedBy string    `bson:"published_by" json:"-"`
	// ActivatedAt is when new quotes started to use it: the last one activated is current.
	ActivatedAt time.Time `bson:"activated_at" json:"activated_at"`
	Current     bool      `bson:"-" json:"current"`
}

// archive is the zip of a version, apart so that lists do not read it.
type archive struct {
	ID  string `bson:"_id"`
	Zip []byte `bson:"zip"`
}

// Service manages the quote templates.
type Service struct {
	Store    *store.Store
	Renderer *Renderer
	Clock    clock.Func
}

// ARN identifies a version.
func ARN(id string) arn.ARN { return access.ARN(access.TypeTemplate, arn.Wildcard, id) }

// publisher is the author of the versions made from the built-in template.
const publisher = "finance"

// Seed publishes the built-in template: as version 1 on a new database, then as a new version when
// a release changes it. A template published or chosen by staff is never replaced: the current
// version must be the last one the service published.
func (s *Service) Seed(ctx context.Context) error {
	cur, err := s.Current(ctx)
	note := "Modèle d'origine"
	switch {
	case err == nil:
		last, err := s.lastBuiltin(ctx)
		if err != nil || last.ID != cur.ID {
			return err
		}
		stored, err := s.bundle(ctx, cur.ID)
		if err != nil || maps.EqualFunc(stored, Builtin(), bytes.Equal) {
			return err
		}
		note = "Mise à jour du modèle d'origine"
	case !errors.Is(err, errNotFound):
		return err
	}
	if _, err = s.insert(principal.ServiceContext(ctx, publisher), Builtin(), note); errors.Is(err, errConflict) {
		return nil // another replica was faster
	}
	return err
}

// lastBuiltin returns the last version published by the service, the zero value without any.
func (s *Service) lastBuiltin(ctx context.Context) (Version, error) {
	v, err := s.firstOf(ctx, bson.D{{Key: "published_by", Value: publisher}}, bson.D{{Key: "number", Value: -1}})
	if errors.Is(err, errNotFound) {
		return Version{}, nil
	}
	return v, err
}

// List returns the versions, newest first.
func (s *Service) List(ctx context.Context, before string, limit int) ([]Version, error) {
	out, err := mongox.PageDesc[Version](ctx, s.Store.Templates, bson.D{}, before, limit)
	if err != nil {
		return nil, store.Problem(err, "template")
	}
	cur, err := s.Current(ctx)
	for i := range out {
		out[i].Current = out[i].ID == cur.ID
	}
	return out, err
}

// Get returns a version.
func (s *Service) Get(ctx context.Context, id string) (Version, error) {
	v, found, err := mongox.Get[Version](ctx, s.Store.Templates, mongox.ByID(id))
	if err == nil && !found {
		return v, errNotFound
	}
	return v, store.Problem(err, "template")
}

// Current returns the version of new quotes.
func (s *Service) Current(ctx context.Context) (Version, error) {
	return s.first(ctx, bson.D{{Key: "activated_at", Value: -1}, {Key: "_id", Value: -1}})
}

func (s *Service) first(ctx context.Context, sort bson.D) (Version, error) {
	return s.firstOf(ctx, bson.D{}, sort)
}

func (s *Service) firstOf(ctx context.Context, filter, sort bson.D) (Version, error) {
	var v Version
	err := s.Store.Templates.FindOne(ctx, filter, options.FindOne().SetSort(sort)).Decode(&v)
	if mongox.IsNotFound(err) {
		return v, errNotFound
	}
	return v, store.Problem(err, "template")
}

// Publish checks b and makes it the version of new quotes.
func (s *Service) Publish(ctx context.Context, b Bundle, note string) (Version, error) {
	note = strings.TrimSpace(note)
	if len([]rune(note)) > maxNote {
		return Version{}, problem.Validation(map[string]string{"change_note": "max"})
	}
	if _, err := s.Check(ctx, b); err != nil {
		return Version{}, err
	}
	return s.insert(ctx, b, note)
}

func (s *Service) insert(ctx context.Context, b Bundle, note string) (Version, error) {
	data, err := b.Zip()
	if err != nil {
		return Version{}, problem.Internal(err)
	}
	now := s.Clock.Now()
	v := Version{ID: ids.New(), Number: 1, ChangeNote: note, PublishedAt: now, ActivatedAt: now, PublishedBy: principal.FromContext(ctx).ID, Current: true}
	last, err := s.first(ctx, bson.D{{Key: "number", Value: -1}})
	switch {
	case err == nil:
		v.Number = last.Number + 1
	case !errors.Is(err, errNotFound):
		return v, err
	}
	err = s.tx(ctx, "publish", v.ID, func(ctx context.Context) error {
		if _, err := s.Store.TemplateArchives.InsertOne(ctx, archive{ID: v.ID, Zip: data}); err != nil {
			return err
		}
		_, err := s.Store.Templates.InsertOne(ctx, v)
		return err
	})
	if mongo.IsDuplicateKeyError(err) {
		return v, errConflict
	}
	return v, store.Problem(err, "template")
}

// Restore makes an earlier version the one of new quotes.
func (s *Service) Restore(ctx context.Context, id string) (Version, error) {
	v, err := s.Get(ctx, id)
	if err != nil {
		return v, err
	}
	v.ActivatedAt, v.Current = s.Clock.Now(), true
	err = s.tx(ctx, "restore", id, func(ctx context.Context) error {
		_, err := s.Store.Templates.UpdateOne(ctx, mongox.ByID(id), bson.D{{Key: "$set", Value: bson.D{{Key: "activated_at", Value: v.ActivatedAt}}}})
		return err
	})
	return v, store.Problem(err, "template")
}

func (s *Service) tx(ctx context.Context, action, id string, fn func(context.Context) error) error {
	return s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		return docstore.Effects{Audit: []audit.Record{s.Store.Record(ctx, "finance.template."+action, ARN(id).String())}}, fn(ctx)
	})
}

// Check prints the sample quotes with b; it returns the PDF of the ordinary one.
func (s *Service) Check(ctx context.Context, b Bundle) ([]byte, error) {
	var first []byte
	for i, v := range Samples() {
		out, _, err := s.Renderer.RenderForSignature(ctx, b, v)
		var bad compileError
		switch {
		case errors.As(err, &bad):
			return nil, invalid(bad.message)
		case err != nil:
			return nil, problem.Internal(err)
		case i == 0:
			first = out
		}
	}
	return first, nil
}

// Preview returns the ordinary sample quote printed with a version.
func (s *Service) Preview(ctx context.Context, id string) ([]byte, error) {
	b, err := s.bundle(ctx, id)
	if err != nil {
		return nil, err
	}
	out, err := s.Renderer.Render(ctx, b, Samples()[0])
	return out, failed(err)
}

// Download returns the archive of a version with the files needed to work on it: the helpers and
// the data of a sample quote.
func (s *Service) Download(ctx context.Context, id string) ([]byte, error) {
	b, err := s.bundle(ctx, id)
	if err != nil {
		return nil, err
	}
	sample := Samples()[0]
	data, err := json.MarshalIndent(sample, "", "  ")
	if err != nil {
		return nil, problem.Internal(err)
	}
	out, err := b.with(lib).with(sample.pictures()).with(Bundle{dataFile: data}).Zip()
	return out, failed(err)
}

func (s *Service) bundle(ctx context.Context, id string) (Bundle, error) {
	a, found, err := mongox.Get[archive](ctx, s.Store.TemplateArchives, mongox.ByID(id))
	switch {
	case err != nil:
		return nil, store.Problem(err, "template")
	case !found:
		return nil, errNotFound
	}
	return ReadZip(a.Zip)
}

// pick returns the files of version id; without id, those of the current version for a draft, and of
// the first one for the quotes sent before templates existed.
func (s *Service) pick(ctx context.Context, id string, draft bool) (Bundle, error) {
	if id == "" {
		sort := bson.D{{Key: "number", Value: 1}}
		if draft {
			sort = bson.D{{Key: "activated_at", Value: -1}, {Key: "_id", Value: -1}}
		}
		v, err := s.first(ctx, sort)
		if err != nil {
			return nil, err
		}
		id = v.ID
	}
	return s.bundle(ctx, id)
}

// Render prints a quote with version id (see pick).
func (s *Service) Render(ctx context.Context, id string, d doc.Document) ([]byte, error) {
	b, err := s.pick(ctx, id, d.Draft)
	if err != nil {
		return nil, err
	}
	out, err := s.Renderer.Render(ctx, b, ViewOf(d))
	return out, failed(err)
}

// RenderForSignature prints a quote and returns its signer, called name.
func (s *Service) RenderForSignature(ctx context.Context, id string, d doc.Document, name string) ([]byte, signing.Signer, error) {
	b, err := s.pick(ctx, id, d.Draft)
	if err != nil {
		return nil, signing.Signer{}, err
	}
	out, fields, err := s.Renderer.RenderForSignature(ctx, b, ViewOf(d))
	return out, signing.Signer{Name: name, Fields: fields}, failed(err)
}

// failed hides the error of a published template from readers; it is logged.
func failed(err error) error {
	if err == nil {
		return nil
	}
	return problem.Internal(err)
}
