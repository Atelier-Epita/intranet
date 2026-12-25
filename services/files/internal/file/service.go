package file

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/files/internal/delegate"
	"github.com/Atelier-Epita/intranet/services/files/internal/media"
	"github.com/Atelier-Epita/intranet/services/files/internal/storage"
	"github.com/Atelier-Epita/intranet/services/files/internal/store"
)

// Blobs stores file variants.
type Blobs interface {
	Put(ctx context.Context, o storage.Object, data []byte) error
	Delete(ctx context.Context, key string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	PresignGet(ctx context.Context, o storage.Object, ttl time.Duration) (string, error)
}

// Checker asks authz for decisions.
type Checker interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
}

// Service implements the files use cases.
type Service struct {
	Store *store.Store
	Blobs Blobs
	Authz Checker
	// Delegate is asked when the derived permission is denied, or alone for the types of ownerDecides and
	// ownerDeletes.
	Delegate   *delegate.Client
	Limits     media.Limits
	MaxBytes   int64
	URLTTL     time.Duration
	PurgeDelay time.Duration
	// Workers bounds concurrent conversions by its capacity.
	Workers chan struct{}
	Log     *slog.Logger
	Clock   clock.Func
}

var purposeRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)

// Upload is an upload request.
type Upload struct {
	Owner   string
	Parents []string
	Purpose string
	Name    string
	Data    []byte
}

// authorize checks the permission derived from the owner on its own site. When it is denied (403, not on
// authz errors) the delegate of the owner service decides, with the real parents of the owner; its denial
// keeps the original problem, so that an unknown owner looks like a refused one. For the types of
// ownerDecides the permission alone never grants access. f is the file read or written, nil to list.
func (s *Service) authorize(ctx context.Context, a Access, action string, f *delegate.File) error {
	perm, err := Permission(a.Owner, action != delegate.ActionRead)
	switch {
	case ownerDecides[a.ownerType()]:
		err = problem.Forbidden("permission denied")
	case err == nil:
		var site []arn.ARN
		if a.Owner.Site != arn.Wildcard {
			site = append(site, arn.Site(a.Owner.Site))
		}
		err = s.Authz.Check(ctx, perm, a.Owner, site...)
	}
	if err == nil || problem.From(err).Status != http.StatusForbidden || !principal.FromContext(ctx).Authenticated() {
		return err
	}
	derr := s.Delegate.Authorize(ctx, a.Owner.Service, a.Owner.String(), a.Strings(), action, f)
	if derr != nil && problem.From(derr).Status == http.StatusForbidden {
		return err
	}
	return derr
}

func described(f File) delegate.File {
	return delegate.File{ID: f.ID, Purpose: f.Purpose, UploadedBy: f.UploadedBy}
}

// authorizeDelete checks the deletion of f: the service of the owner alone decides for the types of ownerDeletes,
// other deletions are writes.
func (s *Service) authorizeDelete(ctx context.Context, a Access, f File) error {
	df := described(f)
	if !ownerDeletes[a.ownerType()] {
		return s.authorize(ctx, a, delegate.ActionWrite, &df)
	}
	return s.Delegate.AuthorizeDelete(ctx, a.Owner.Service, a.Owner.String(), a.Strings(), df)
}

// Upload validates, converts and stores a file attached to its owner.
func (s *Service) Upload(ctx context.Context, in Upload) (File, error) {
	a, err := ParseAccess(in.Owner, in.Parents)
	if err != nil {
		return File{}, err
	}
	if in.Purpose != "" && !purposeRe.MatchString(in.Purpose) {
		return File{}, invalid("purpose", "invalid")
	}
	if err := s.authorize(ctx, a, delegate.ActionWrite, &delegate.File{Purpose: in.Purpose}); err != nil {
		return File{}, err
	}
	switch {
	case len(in.Data) == 0:
		return File{}, errEmpty
	case int64(len(in.Data)) > s.MaxBytes:
		return File{}, problem.PayloadTooLarge("file exceeds the size limit")
	}
	format, err := media.Detect(in.Data, in.Name)
	if err != nil {
		return File{}, errUnsupported
	}
	variants, err := s.convert(ctx, in.Data, format)
	if err != nil {
		return File{}, err
	}
	f := s.newFile(ctx, a, in, format, variants)
	if err := s.putAll(ctx, f, variants); err != nil {
		return File{}, err
	}
	eff := docstore.Effects{
		Events: []docstore.Event{{Type: EventUploaded, Subject: f.ID, Site: siteOf(f), Data: uploadedData(f)}},
		Audit:  []audit.Record{s.Store.Record(ctx, ActionUpload, f.ARN()).WithRef("owner", f.Owner)},
	}
	err = s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		_, err := s.Store.Files.InsertOne(ctx, f)
		return eff, err
	})
	if err != nil {
		s.cleanup(ctx, f)
		return File{}, errDatabase.Wrap(err)
	}
	return f, nil
}

// convert runs media.Process within the worker limit.
func (s *Service) convert(ctx context.Context, data []byte, f media.Format) ([]media.Variant, error) {
	select {
	case s.Workers <- struct{}{}:
		defer func() { <-s.Workers }()
	case <-ctx.Done():
		return nil, problem.Unavailable("upload cancelled").Wrap(ctx.Err())
	}
	variants, err := media.Process(data, f, s.Limits)
	switch {
	case errors.Is(err, media.ErrTooLarge):
		return nil, errTooManyPixels
	case errors.Is(err, media.ErrUnsupported):
		return nil, errUnsupported
	case err != nil:
		return nil, errInvalidContent
	}
	return variants, nil
}

func (s *Service) newFile(ctx context.Context, a Access, in Upload, format media.Format, variants []media.Variant) File {
	id := ids.New()
	prefix := a.keyPrefix(id)
	ext := format.Ext
	if format.Raster {
		ext = media.WebP.Ext
	}
	f := File{
		ID: id, Owner: a.Owner.String(), Parents: a.Strings(), SiteID: a.Owner.Site, Name: media.SafeName(in.Name, ext),
		Purpose: in.Purpose, UploadedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now(),
	}
	for _, v := range variants {
		f.Variants = append(f.Variants, Variant{Name: v.Name, Key: prefix + "/" + v.Name, ContentType: v.ContentType,
			Size: int64(len(v.Data)), Width: v.Width, Height: v.Height})
		if v.Name == media.Original {
			sum := sha256.Sum256(v.Data)
			f.SHA256, f.Size, f.ContentType = hex.EncodeToString(sum[:]), int64(len(v.Data)), v.ContentType
		}
	}
	return f
}

func (f File) object(v Variant) storage.Object {
	return storage.Object{Key: v.Key, ContentType: v.ContentType, Disposition: media.Disposition(f.Name, v.ContentType)}
}

// putAll uploads every variant, removing the uploaded ones on failure.
func (s *Service) putAll(ctx context.Context, f File, variants []media.Variant) error {
	for i, v := range variants {
		if err := s.Blobs.Put(ctx, f.object(f.Variants[i]), v.Data); err != nil {
			s.cleanup(ctx, f)
			return errStorage.Wrap(err)
		}
	}
	return nil
}

// cleanup removes the objects of a file that could not be recorded; leftovers are logged.
func (s *Service) cleanup(ctx context.Context, f File) {
	if err := s.deleteBlobs(context.WithoutCancel(ctx), f); err != nil {
		s.Log.ErrorContext(ctx, "orphan file objects left in storage", "file_id", f.ID, "err", err)
	}
}

func (s *Service) deleteBlobs(ctx context.Context, f File) error {
	var errs []error
	for _, v := range f.Variants {
		errs = append(errs, s.Blobs.Delete(ctx, v.Key))
	}
	return errors.Join(errs...)
}

func uploadedData(f File) UploadedData {
	d := UploadedData{ID: f.ID, Owner: f.Owner, SiteID: f.SiteID, ContentType: f.ContentType, Size: f.Size, Purpose: f.Purpose}
	for _, v := range f.Variants {
		d.Variants = append(d.Variants, v.Name)
	}
	return d
}

// siteOf returns the event site attribute (empty for global owners).
func siteOf(f File) string {
	if f.SiteID == arn.Wildcard {
		return ""
	}
	return f.SiteID
}
