package file

import (
	"context"
	"errors"
	"io"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/files/internal/delegate"
	"github.com/Atelier-Epita/intranet/services/files/internal/media"
)

// load returns a live file once authorize, called with its owner, allows it.
func (s *Service) load(ctx context.Context, id string, authorize func(ctx context.Context, a Access, f File) error) (File, error) {
	if !ids.Valid(id) {
		return File{}, errNotFound
	}
	f, found, err := mongox.Get[File](ctx, s.Store.Files, mongox.ByID(id))
	switch {
	case err != nil:
		return File{}, errDatabase.Wrap(err)
	case !found || f.DeletedAt != nil:
		return File{}, errNotFound
	}
	a, err := accessOf(f)
	if err == nil {
		err = authorize(ctx, a, f)
	}
	if err != nil {
		return File{}, err
	}
	return f, nil
}

func (s *Service) authorizeRead(ctx context.Context, a Access, f File) error {
	df := described(f)
	return s.authorize(ctx, a, delegate.ActionRead, &df)
}

// Get returns the metadata of a file.
func (s *Service) Get(ctx context.Context, id string) (File, error) {
	return s.load(ctx, id, s.authorizeRead)
}

// List returns up to limit live files of an owner after the given ID, ascending.
func (s *Service) List(ctx context.Context, owner string, parents []string, after string, limit int) ([]File, error) {
	a, err := ParseAccess(owner, parents)
	if err == nil {
		err = s.authorize(ctx, a, delegate.ActionRead, nil)
	}
	if err != nil {
		return nil, err
	}
	filter := mongox.NotDeleted(bson.D{{Key: "owner", Value: a.Owner.String()}})
	files, err := mongox.Page[File](ctx, s.Store.Files, filter, after, limit)
	if err != nil {
		return nil, errDatabase.Wrap(err)
	}
	return files, nil
}

// URL returns a short-lived download URL of a variant (original by default).
func (s *Service) URL(ctx context.Context, id, variant string) (Link, error) {
	if variant == "" {
		variant = media.Original
	}
	f, err := s.load(ctx, id, s.authorizeRead)
	if err != nil {
		return Link{}, err
	}
	v, ok := f.Variant(variant)
	if !ok {
		return Link{}, errVariant
	}
	expires := s.Clock.Now().Add(s.URLTTL)
	u, err := s.Blobs.PresignGet(ctx, f.object(v), s.URLTTL)
	if err != nil {
		return Link{}, errStorage.Wrap(err)
	}
	return Link{URL: u, Variant: variant, ExpiresAt: expires}, nil
}

// Content opens the original of a file, for services that cannot reach the public download URL; the
// caller closes it.
func (s *Service) Content(ctx context.Context, id string) (Variant, io.ReadCloser, error) {
	f, err := s.load(ctx, id, s.authorizeRead)
	if err != nil {
		return Variant{}, nil, err
	}
	v, ok := f.Variant(media.Original)
	if !ok {
		return v, nil, errVariant
	}
	r, err := s.Blobs.Get(ctx, v.Key)
	if err != nil {
		return v, nil, errStorage.Wrap(err)
	}
	return v, r, nil
}

// Delete soft-deletes a file; the purge job removes its objects after the purge delay.
func (s *Service) Delete(ctx context.Context, id string) error {
	f, err := s.load(ctx, id, s.authorizeDelete)
	if err != nil {
		return err
	}
	n, err := s.softDelete(ctx, []File{f})
	if err == nil && n == 0 {
		return errNotFound
	}
	return err
}

// softDelete marks live files as deleted with their audit records and events.
func (s *Service) softDelete(ctx context.Context, files []File) (int, error) {
	now := s.Clock.Now()
	purge := now.Add(s.PurgeDelay)
	var eff docstore.Effects
	idList := make(bson.A, 0, len(files))
	for _, f := range files {
		eff.Events = append(eff.Events, docstore.Event{Type: EventDeleted, Subject: f.ID, Site: siteOf(f),
			Data: DeletedData{ID: f.ID, Owner: f.Owner, SiteID: f.SiteID, PurgeAt: purge}})
		eff.Audit = append(eff.Audit, s.Store.Record(ctx, ActionDelete, f.ARN()).WithRef("owner", f.Owner))
		idList = append(idList, f.ID)
	}
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		res, err := s.Store.Files.UpdateMany(ctx,
			mongox.NotDeleted(bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: idList}}}}),
			bson.D{{Key: "$set", Value: bson.D{{Key: "deleted_at", Value: now}, {Key: "purge_at", Value: purge}}}})
		if err == nil && res.ModifiedCount != int64(len(files)) {
			err = errConcurrent
		}
		return eff, err
	})
	switch {
	case errors.Is(err, errConcurrent):
		return 0, nil
	case err != nil:
		return 0, errDatabase.Wrap(err)
	}
	return len(files), nil
}
