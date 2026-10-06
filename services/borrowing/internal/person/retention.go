package person

import (
	"context"
	"errors"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

const jobBatch = 500

// ServiceContext returns ctx carrying the borrowing service principal (background jobs).
func ServiceContext(ctx context.Context) context.Context {
	return principal.WithContext(ctx, principal.Principal{ID: "borrowing", Kind: principal.KindService})
}

func (s *Service) schedule(p *Person, from time.Time) {
	archive, shred := from.Add(s.PhotoRetention), from.Add(s.ArchiveRetention)
	if p.Status == StatusActive {
		p.ArchiveAt = &archive
	}
	p.ShredAt = &shred
}

// Unresolved counts the sheets of a person still holding items or awaiting checkout.
func (s *Service) Unresolved(ctx context.Context, id string) (int64, error) {
	n, err := mongox.Primary(s.Store.Sheets).CountDocuments(ctx, bson.D{
		{Key: "borrower.person_id", Value: id},
		{Key: "status", Value: bson.D{{Key: "$nin", Value: store.ResolvedStatuses}}},
	})
	if err != nil {
		return 0, unavailable(err)
	}
	return n, nil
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
		changes = append(changes, eventstore.Change{Type: EventReactivated, Data: ReactivatedData{}})
	}
	if p.ArchiveAt == nil && p.ShredAt == nil && slices.Contains(p.SiteIDs, site) && len(changes) == 0 {
		return p, nil
	}
	expected := p.Version
	p.ArchiveAt, p.ShredAt = nil, nil
	if !slices.Contains(p.SiteIDs, site) {
		p.SiteIDs = append(p.SiteIDs, site)
	}
	return p, s.save(ctx, &p, expected, "hold", changes...)
}

// Settle starts the retention delays once the person has no unresolved sheet left.
func (s *Service) Settle(ctx context.Context, id string) error {
	n, err := s.Unresolved(ctx, id)
	if err != nil || n > 0 {
		return err
	}
	p, err := s.Load(ctx, id)
	if err != nil || p.Status == StatusShredded {
		return err
	}
	expected := p.Version
	s.schedule(&p, s.now())
	return s.save(ctx, &p, expected, "settle")
}

func (s *Service) due(ctx context.Context, field string, statuses ...string) ([]Person, error) {
	cur, err := mongox.Primary(s.Store.Persons).Find(ctx, bson.D{
		{Key: field, Value: bson.D{{Key: "$lte", Value: s.now()}}},
		{Key: "status", Value: bson.D{{Key: "$in", Value: statuses}}},
	}, options.Find().SetLimit(jobBatch))
	if err != nil {
		return nil, unavailable(err)
	}
	var out []Person
	if err := cur.All(ctx, &out); err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

// held clears the retention dates of a person who borrowed again; it reports whether p is held.
func (s *Service) held(ctx context.Context, p *Person) (bool, error) {
	n, err := s.Unresolved(ctx, p.ID)
	if err != nil || n == 0 {
		return false, err
	}
	expected := p.Version
	p.ArchiveAt, p.ShredAt = nil, nil
	return true, s.save(ctx, p, expected, "hold")
}

// ArchiveDue deletes the ID photo and contact of persons whose photo retention elapsed.
// Names and birth date are kept (archive) until ShredDue.
func (s *Service) ArchiveDue(ctx context.Context) (int, error) {
	ps, err := s.due(ctx, "archive_at", StatusActive)
	if err != nil {
		return 0, err
	}
	n, errs := 0, []error{}
	for _, p := range ps {
		if ok, err := s.held(ctx, &p); ok || err != nil {
			errs = append(errs, err)
			continue
		}
		hadPhoto := p.PhotoKey != ""
		if hadPhoto {
			if err := s.Blobs.Delete(ctx, p.PhotoKey); err != nil {
				errs = append(errs, problem.Unavailable("identity storage unavailable").Wrap(err))
				continue
			}
		}
		expected, now := p.Version, s.now()
		p.Email, p.Phone, p.Channels, p.PhotoKey, p.PhotoType = "", "", []string{}, "", ""
		p.Status, p.ArchivedAt, p.ArchiveAt = StatusArchived, &now, nil
		data := ArchivedData{PhotoDeleted: hadPhoto, ShredAt: p.ShredAt}
		if err := s.save(ctx, &p, expected, "archive", eventstore.Change{Type: EventArchived, Data: data}); err != nil {
			errs = append(errs, err)
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}

// ShredDue destroys the key of persons whose archive retention elapsed (crypto-shredding),
// unless a sheet is still unresolved. Their sheets show a pseudonym afterwards.
func (s *Service) ShredDue(ctx context.Context) (int, error) {
	ps, err := s.due(ctx, "shred_at", StatusActive, StatusArchived)
	if err != nil {
		return 0, err
	}
	n, errs := 0, []error{}
	for _, p := range ps {
		if ok, err := s.held(ctx, &p); ok || err != nil {
			errs = append(errs, err)
			continue
		}
		if err := s.shred(ctx, p); err != nil {
			errs = append(errs, err)
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}

func (s *Service) shred(ctx context.Context, p Person) error {
	if err := s.Keys.Shred(ctx, p.ID); err != nil {
		return problem.Unavailable("keyring unavailable").Wrap(err)
	}
	if p.PhotoKey != "" {
		if err := s.Blobs.Delete(ctx, p.PhotoKey); err != nil {
			return problem.Unavailable("identity storage unavailable").Wrap(err)
		}
	}
	if err := s.ClearSheetSearch(ctx, "borrower.person_id", p.ID); err != nil {
		return err
	}
	now := s.now()
	stub := Person{
		ID: p.ID, DocumentType: p.DocumentType, SiteIDs: p.SiteIDs, Status: StatusShredded,
		ShreddedAt: &now, CreatedBy: p.CreatedBy, CreatedAt: p.CreatedAt,
	}
	return s.save(ctx, &stub, p.Version, "shred", eventstore.Change{Type: EventShredded, Data: ShreddedData{ShreddedAt: now}})
}

// ClearSheetSearch removes the name index of the sheets whose borrower field equals id.
func (s *Service) ClearSheetSearch(ctx context.Context, field, id string) error {
	_, err := s.Store.Sheets.UpdateMany(ctx, bson.D{{Key: field, Value: id}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "search_terms", Value: bson.A{}}, {Key: "borrower.erased", Value: true}}},
			{Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}}})
	if err != nil {
		return unavailable(err)
	}
	return nil
}
