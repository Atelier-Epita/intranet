package person

import (
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// jobBatch bounds the persons handled by one run of a job.
const jobBatch = 500

func (s *Service) schedule(p *Person, from time.Time) {
	archive, shred := from.Add(s.PhotoRetention), from.Add(s.ArchiveRetention)
	if p.Status == StatusActive || p.archivable() {
		p.ArchiveAt = &archive
	}
	p.ShredAt = &shred
}

// archivable reports whether p holds data deleted at archive.
func (p Person) archivable() bool { return p.PhotoKey != "" || p.Email != "" || p.Phone != "" }

// limitArchived gives a photo or contact added to an archived person its own retention.
func (s *Service) limitArchived(p *Person) {
	if p.Status == StatusArchived && p.ArchiveAt == nil && p.archivable() {
		at := s.Now.Now().Add(s.PhotoRetention)
		p.ArchiveAt = &at
	}
}

// borrowing reports whether a sheet of the person still holds items or awaits checkout.
func (s *Service) borrowing(ctx context.Context, id string) (bool, error) {
	n, err := mongox.Primary(s.Store.Sheets).CountDocuments(ctx, bson.D{
		{Key: "borrower.person_id", Value: id},
		{Key: "status", Value: bson.D{{Key: "$nin", Value: store.ResolvedStatuses}}},
	})
	if err != nil {
		return false, unavailable(err)
	}
	return n > 0, nil
}

// Hold keeps the identity while a new sheet uses it: retention is suspended (legitimate
// interest), an archived person becomes active again and the site is recorded.
func (s *Service) Hold(ctx context.Context, id, site string) (Person, error) {
	p, err := s.Load(ctx, id)
	if err != nil {
		return p, err
	}
	if p.Status == StatusShredded {
		return p, errShredded
	}
	var changes []eventstore.Change
	if p.Status == StatusArchived {
		p.Status, p.ArchivedAt = StatusActive, nil
		changes = append(changes, eventstore.Change{Type: EventReactivated, Data: struct{}{}})
	}
	if p.ArchiveAt == nil && p.ShredAt == nil && slices.Contains(p.SiteIDs, site) && len(changes) == 0 {
		return p, nil
	}
	p.ArchiveAt, p.ShredAt = nil, nil
	if !slices.Contains(p.SiteIDs, site) {
		p.SiteIDs = append(p.SiteIDs, site)
	}
	return p, s.save(ctx, &p, p.Version, "hold", changes...)
}

// Settle starts the retention delays once the person has no unresolved sheet left, and reports
// whether it did.
func (s *Service) Settle(ctx context.Context, id string) (bool, error) {
	if held, err := s.borrowing(ctx, id); held || err != nil {
		return false, err
	}
	p, err := s.Load(ctx, id)
	if err != nil || p.Status == StatusShredded {
		return false, err
	}
	s.schedule(&p, s.Now.Now())
	err = s.save(ctx, &p, p.Version, "settle")
	return err == nil, err
}

// SettleHeld starts the retention of persons left without retention dates although none of
// their sheets is unresolved any more (a failed Settle after a return or a cancellation).
func (s *Service) SettleHeld(ctx context.Context) (int, error) {
	ps, err := s.find(ctx, bson.D{
		{Key: "shred_at", Value: bson.D{{Key: "$exists", Value: false}}},
		{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{StatusActive, StatusArchived}}}},
	})
	if err != nil {
		return 0, err
	}
	return store.Batch(ps, func(p Person) (bool, error) { return s.Settle(ctx, p.ID) })
}

func (s *Service) find(ctx context.Context, filter bson.D) ([]Person, error) {
	ps, err := mongox.Find[Person](ctx, mongox.Primary(s.Store.Persons), filter, options.Find().SetLimit(jobBatch))
	if err != nil {
		return nil, unavailable(err)
	}
	return ps, nil
}

// expire runs fn on the persons of the given statuses whose retention date in field elapsed. Those
// who borrowed again are held instead: their dates are cleared.
func (s *Service) expire(ctx context.Context, field string, statuses []string, fn func(context.Context, Person) error) (int, error) {
	ps, err := s.find(ctx, bson.D{
		{Key: field, Value: bson.D{{Key: "$lte", Value: s.Now.Now()}}},
		{Key: "status", Value: bson.D{{Key: "$in", Value: statuses}}},
	})
	if err != nil {
		return 0, err
	}
	return store.Batch(ps, func(p Person) (bool, error) {
		held, err := s.borrowing(ctx, p.ID)
		if err != nil {
			return false, err
		}
		if held {
			p.ArchiveAt, p.ShredAt = nil, nil
			return false, s.save(ctx, &p, p.Version, "hold")
		}
		return true, fn(ctx, p)
	})
}

// ArchiveDue deletes the ID photo and contact of persons whose photo retention elapsed.
// Names and birth date are kept (archive) until ShredDue.
func (s *Service) ArchiveDue(ctx context.Context) (int, error) {
	if err := s.scheduleLeftovers(ctx); err != nil {
		return 0, err
	}
	return s.expire(ctx, "archive_at", []string{StatusActive, StatusArchived}, s.archive)
}

// scheduleLeftovers dates the photo and contact added to archived persons before limitArchived existed.
func (s *Service) scheduleLeftovers(ctx context.Context) error {
	set := bson.D{{Key: "$exists", Value: true}}
	_, err := s.Store.Persons.UpdateMany(ctx, bson.D{
		{Key: "status", Value: StatusArchived}, {Key: "archive_at", Value: bson.D{{Key: "$exists", Value: false}}},
		{Key: "$or", Value: bson.A{bson.D{{Key: "photo_key", Value: set}}, bson.D{{Key: "email", Value: set}}, bson.D{{Key: "phone", Value: set}}}},
	}, bson.D{{Key: "$set", Value: bson.D{{Key: "archive_at", Value: s.Now.Now().Add(s.PhotoRetention)}}}})
	if err != nil {
		return unavailable(err)
	}
	return nil
}

func (s *Service) archive(ctx context.Context, p Person) error {
	data := ArchivedData{PhotoDeleted: p.PhotoKey != "", ShredAt: p.ShredAt}
	if err := s.deletePhoto(ctx, p); err != nil {
		return err
	}
	if _, err := s.Store.DropEventContacts(ctx, p.ID); err != nil {
		return unavailable(err)
	}
	now := s.Now.Now()
	p.Email, p.Phone, p.Channels, p.PhotoKey, p.PhotoType = "", "", nil, "", ""
	p.Status, p.ArchivedAt, p.ArchiveAt = StatusArchived, &now, nil
	return s.save(ctx, &p, p.Version, "archive", eventstore.Change{Type: EventArchived, Data: data})
}

func (s *Service) deletePhoto(ctx context.Context, p Person) error {
	if p.PhotoKey == "" {
		return nil
	}
	if err := s.Blobs.Delete(ctx, p.PhotoKey); err != nil {
		return storageDown(err)
	}
	return nil
}

// ShredDue destroys the key of persons whose archive retention elapsed (crypto-shredding),
// unless a sheet is still unresolved. Their sheets show a pseudonym afterwards.
func (s *Service) ShredDue(ctx context.Context) (int, error) {
	return s.expire(ctx, "shred_at", []string{StatusActive, StatusArchived}, s.shred)
}

func (s *Service) shred(ctx context.Context, p Person) error {
	if err := s.Keys.Shred(ctx, p.ID); err != nil {
		return keyringDown(err)
	}
	if err := s.deletePhoto(ctx, p); err != nil {
		return err
	}
	_, err := s.Store.Sheets.UpdateMany(ctx, bson.D{{Key: "borrower.person_id", Value: p.ID}}, store.EraseBorrower)
	if err != nil {
		return unavailable(err)
	}
	now := s.Now.Now()
	stub := Person{
		ID: p.ID, DocumentType: p.DocumentType, SiteIDs: p.SiteIDs, Status: StatusShredded,
		ShreddedAt: &now, CreatedBy: p.CreatedBy, CreatedAt: p.CreatedAt,
	}
	return s.save(ctx, &stub, p.Version, "shred", eventstore.Change{Type: EventShredded, Data: ShreddedData{ShreddedAt: now}})
}
