package item

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Delete soft-deletes an item; it is purged after the purge delay.
func (s *Service) Delete(ctx context.Context, id string) (Item, error) {
	it, err := s.loadLive(ctx, id)
	if err != nil {
		return it, err
	}
	now := s.Clock.Now()
	purge := now.Add(s.PurgeDelay)
	it.DeletedAt, it.PurgeAt = &now, &purge
	err = s.save(ctx, &it, "delete", eventstore.Change{Type: EventDeleted, Data: DeletedData{PurgeAt: purge}})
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
	it.DeletedAt, it.PurgeAt = nil, nil
	err = s.save(ctx, &it, "restore", eventstore.Change{Type: EventRestored, Data: RestoredData{}})
	return it, err
}

// Purge hard-deletes an item, its event stream and its maintenance plans. Issues are kept.
func (s *Service) Purge(ctx context.Context, id string, forced bool) error {
	it, err := s.Load(ctx, id)
	if err != nil {
		return err
	}
	rec := s.Store.Record(ctx, "inventory.item.purge", it.ARN().String())
	eff := docstore.Effects{Audit: []audit.Record{rec}, Events: []docstore.Event{{Type: EventPurged, Subject: it.ID, Site: it.SiteID,
		Data: PurgedData{ItemID: it.ID, SiteID: it.SiteID, ARN: it.ARN().String(), Forced: forced}}}}
	err = s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		res, err := s.Store.Items.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "version", Value: it.Version}})
		if err != nil {
			return eff, err
		}
		if res.DeletedCount == 0 {
			return eff, errConcurrent
		}
		if _, err := s.Store.EventLog.DeleteMany(ctx, bson.D{{Key: "aggregate_id", Value: id}}); err != nil {
			return eff, err
		}
		_, err = s.Store.Plans.DeleteMany(ctx, bson.D{{Key: "item_id", Value: id}})
		return eff, err
	})
	if err != nil && !errors.Is(err, errConcurrent) {
		return unavailable(err)
	}
	return err
}

// PurgeDue purges items whose purge delay has elapsed; it returns the number purged.
func (s *Service) PurgeDue(ctx context.Context) (int, error) {
	due, err := mongox.Find[Item](ctx, mongox.Primary(s.Store.Items), bson.D{{Key: "purge_at", Value: bson.D{{Key: "$lte", Value: s.Clock.Now()}}}},
		options.Find().SetProjection(bson.D{{Key: "_id", Value: 1}}).SetLimit(500))
	n := 0
	for _, it := range due {
		if perr := s.Purge(ctx, it.ID, false); perr != nil {
			err = errors.Join(err, perr)
			continue
		}
		n++
	}
	return n, err
}
