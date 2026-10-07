package file

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/files/internal/store"
)

// batchSize bounds the files handled per transaction by background operations.
const batchSize = 200

// errConcurrent aborts a transaction when another writer changed the same files.
var errConcurrent = errors.New("file: concurrent modification")

// ServiceContext returns ctx acting as the files service (background jobs and consumers).
func ServiceContext(ctx context.Context) context.Context {
	return principal.WithContext(ctx, principal.Principal{ID: store.Service, Kind: principal.KindService})
}

// DeleteByOwner soft-deletes every live file of an owner (owner erasure or deletion).
// It performs no permission check: callers are trusted consumers. It returns the number deleted.
func (s *Service) DeleteByOwner(ctx context.Context, owner string) (int, error) {
	if _, err := arn.Parse(owner); err != nil {
		return 0, invalid("owner", "invalid")
	}
	filter := mongox.NotDeleted(bson.D{{Key: "owner", Value: owner}})
	total := 0
	for {
		files, err := store.Find[File](ctx, mongox.Primary(s.Store.Files), filter, "", batchSize)
		if err != nil {
			return total, errDatabase.Wrap(err)
		}
		if len(files) == 0 {
			return total, nil
		}
		n, err := s.softDelete(ctx, files)
		if err != nil {
			return total, err
		}
		total += n
	}
}

// PurgeDue removes the objects and metadata of files whose purge delay has elapsed.
func (s *Service) PurgeDue(ctx context.Context) (int, error) {
	filter := bson.D{{Key: "purge_at", Value: bson.D{{Key: "$lte", Value: s.now()}}}}
	total := 0
	for {
		cur, err := mongox.Primary(s.Store.Files).Find(ctx, filter, options.Find().SetLimit(batchSize))
		if err != nil {
			return total, errDatabase.Wrap(err)
		}
		var files []File
		if err := cur.All(ctx, &files); err != nil {
			return total, errDatabase.Wrap(err)
		}
		if len(files) == 0 {
			return total, nil
		}
		for _, f := range files {
			if err := s.purge(ctx, f, filter); err != nil {
				return total, err
			}
			total++
		}
	}
}

func (s *Service) purge(ctx context.Context, f File, due bson.D) error {
	if err := s.deleteBlobs(ctx, f); err != nil {
		return errStorage.Wrap(err)
	}
	rec := store.Record(ctx, ActionPurge, f.ARN()).WithRef("owner", f.Owner)
	err := s.Store.Tx(ctx, []audit.Record{rec}, nil, func(ctx context.Context) error {
		_, err := s.Store.Files.DeleteOne(ctx, append(bson.D{{Key: "_id", Value: f.ID}}, due...))
		return err
	})
	if err != nil {
		return errDatabase.Wrap(err)
	}
	return nil
}
