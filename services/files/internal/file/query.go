package file

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/files/internal/media"
	"github.com/Atelier-Epita/intranet/services/files/internal/store"
)

// load returns a live file after checking the permission derived from its owner.
func (s *Service) load(ctx context.Context, id string, write bool) (File, error) {
	if !ids.Valid(id) {
		return File{}, errNotFound
	}
	f, found, err := store.Get[File](ctx, s.Store.Files, id)
	switch {
	case err != nil:
		return File{}, errDatabase.Wrap(err)
	case !found || f.DeletedAt != nil:
		return File{}, errNotFound
	}
	a, err := accessOf(f)
	if err != nil {
		return File{}, err
	}
	if err := s.authorize(ctx, a, write); err != nil {
		return File{}, err
	}
	return f, nil
}

// Get returns the metadata of a file.
func (s *Service) Get(ctx context.Context, id string) (File, error) { return s.load(ctx, id, false) }

// List returns the live files of an owner, ascending by ID.
func (s *Service) List(ctx context.Context, owner string, parents []string, p pagination.Params) (pagination.Page[File], error) {
	a, err := ParseAccess(owner, parents)
	if err != nil {
		return pagination.Page[File]{}, err
	}
	if err := s.authorize(ctx, a, false); err != nil {
		return pagination.Page[File]{}, err
	}
	after := ""
	if p.After != nil {
		after = p.After.ID
	}
	filter := mongox.NotDeleted(bson.D{{Key: "owner", Value: a.Owner.String()}})
	items, err := store.Find[File](ctx, s.Store.Files, filter, after, p.Limit+1)
	if err != nil {
		return pagination.Page[File]{}, errDatabase.Wrap(err)
	}
	return pagination.NewPage(items, p.Limit, func(f File) pagination.Cursor { return pagination.Cursor{ID: f.ID} }), nil
}

// URL returns a short-lived download URL of a variant (original by default).
func (s *Service) URL(ctx context.Context, id, variant string) (Link, error) {
	if variant == "" {
		variant = media.Original
	}
	f, err := s.load(ctx, id, false)
	if err != nil {
		return Link{}, err
	}
	v, ok := f.Variant(variant)
	if !ok {
		return Link{}, errVariant
	}
	expires := s.now().Add(s.URLTTL)
	u, err := s.Blobs.PresignGet(ctx, f.object(v), s.URLTTL)
	if err != nil {
		return Link{}, errStorage.Wrap(err)
	}
	return Link{URL: u, Variant: variant, ExpiresAt: expires}, nil
}

// Delete soft-deletes a file; the purge job removes its objects after the purge delay.
func (s *Service) Delete(ctx context.Context, id string) error {
	f, err := s.load(ctx, id, true)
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
	now := s.now()
	purge := now.Add(s.PurgeDelay)
	recs := make([]audit.Record, 0, len(files))
	evs := make([]cloudevent.Event, 0, len(files))
	idList := make(bson.A, 0, len(files))
	for _, f := range files {
		ev, err := cloudevent.New(ctx, store.Service, EventDeleted, f.ID,
			DeletedData{ID: f.ID, Owner: f.Owner, SiteID: f.SiteID, PurgeAt: purge})
		if err != nil {
			return 0, err
		}
		ev.Site = siteOf(f)
		evs = append(evs, ev)
		recs = append(recs, store.Record(ctx, ActionDelete, f.ARN()).WithRef("owner", f.Owner))
		idList = append(idList, f.ID)
	}
	var n int64
	err := s.Store.Tx(ctx, recs, evs, func(ctx context.Context) error {
		res, err := s.Store.Files.UpdateMany(ctx,
			mongox.NotDeleted(bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: idList}}}}),
			bson.D{{Key: "$set", Value: bson.D{{Key: "deleted_at", Value: now}, {Key: "purge_at", Value: purge}}}})
		if err != nil {
			return err
		}
		if n = res.ModifiedCount; n != int64(len(files)) {
			return errConcurrent
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errConcurrent) {
			return 0, nil
		}
		return 0, errDatabase.Wrap(err)
	}
	return int(n), nil
}
