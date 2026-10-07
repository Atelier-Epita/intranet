package item

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Delete soft-deletes an item; it is purged after the purge delay.
func (s *Service) Delete(ctx context.Context, id string) (Item, error) {
	it, err := s.loadLive(ctx, id)
	if err != nil {
		return it, err
	}
	now := s.now()
	purge := now.Add(s.PurgeDelay)
	expected := it.Version
	it.DeletedAt, it.PurgeAt = &now, &purge
	err = s.save(ctx, &it, expected, "delete", eventstore.Change{Type: EventDeleted, Data: DeletedData{PurgeAt: purge}})
	return it, err
}

// Restore cancels a soft delete before the purge. A location removed meanwhile is detached.
func (s *Service) Restore(ctx context.Context, id string) (Item, error) {
	it, err := s.Load(ctx, id)
	if err != nil {
		return it, err
	}
	if it.DeletedAt == nil {
		return it, problem.Conflict("item_not_deleted", "item is not deleted")
	}
	if _, err := s.location(ctx, it.SiteID, it.LocationID); err != nil {
		if problem.From(err).Status >= 500 {
			return it, err
		}
		it.LocationID, it.LocationPath = "", ""
	}
	expected := it.Version
	it.DeletedAt, it.PurgeAt = nil, nil
	err = s.save(ctx, &it, expected, "restore", eventstore.Change{Type: EventRestored, Data: RestoredData{}})
	return it, err
}

// Purge hard-deletes an item, its event stream and its maintenance plans. Issues are kept.
func (s *Service) Purge(ctx context.Context, id string, forced bool) error {
	it, err := s.Load(ctx, id)
	if err != nil {
		return err
	}
	rec := store.Record(ctx, "inventory.item.purge", it.ARN().String())
	msg, err := store.Message(ctx, EventPurged, it.ID, it.SiteID,
		PurgedData{ItemID: it.ID, SiteID: it.SiteID, ARN: it.ARN().String(), Forced: forced})
	if err != nil {
		return problem.Internal(err)
	}
	err = s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		res, err := s.Store.Items.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "version", Value: it.Version}})
		if err != nil {
			return err
		}
		if res.DeletedCount == 0 {
			return errConcurrent
		}
		if _, err := s.Store.EventLog.DeleteMany(ctx, bson.D{{Key: "aggregate_id", Value: id}}); err != nil {
			return err
		}
		if _, err := s.Store.Plans.DeleteMany(ctx, bson.D{{Key: "item_id", Value: id}}); err != nil {
			return err
		}
		return s.Store.Enqueue(ctx, msg)
	})
	if err != nil && !errors.Is(err, errConcurrent) {
		return unavailable(err)
	}
	return err
}

// PurgeDue purges items whose purge delay has elapsed; it returns the number purged.
func (s *Service) PurgeDue(ctx context.Context) (int, error) {
	ctx = principal.WithContext(ctx, principal.Principal{ID: "inventory", Kind: principal.KindService})
	cur, err := mongox.Primary(s.Store.Items).Find(ctx, bson.D{{Key: "purge_at", Value: bson.D{{Key: "$lte", Value: s.now()}}}},
		options.Find().SetProjection(bson.D{{Key: "_id", Value: 1}}).SetLimit(500))
	if err != nil {
		return 0, err
	}
	var due []struct {
		ID string `bson:"_id"`
	}
	if err := cur.All(ctx, &due); err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, d := range due {
		if err := s.Purge(ctx, d.ID, false); err != nil {
			errs = append(errs, err)
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}
