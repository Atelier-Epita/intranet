package person

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/blindindex"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/blob"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// Service handles person commands and queries.
type Service struct {
	Store            *store.Store
	Keys             *cryptox.Keyring
	Blobs            *blob.S3
	Index            *blindindex.Index
	MaxPhotoBytes    int64
	PhotoRetention   time.Duration
	ArchiveRetention time.Duration
	Log              *slog.Logger
	Now              clock.Func
}

var (
	errNotFound = problem.NotFound("person_not_found", "person not found")
	errShredded = problem.Conflict("person_shredded", "the identity of this person was erased")
)

func unavailable(err error) error { return problem.Unavailable("person store unavailable").Wrap(err) }

func keyringDown(err error) error { return problem.Unavailable("keyring unavailable").Wrap(err) }

func storageDown(err error) error {
	return problem.Unavailable("identity storage unavailable").Wrap(err)
}

// Load returns the person state or a not found problem.
func (s *Service) Load(ctx context.Context, id string) (Person, error) {
	if !ids.Valid(id) {
		return Person{}, errNotFound
	}
	p, found, err := mongox.Get[Person](ctx, s.Store.Persons, mongox.ByID(id))
	switch {
	case err != nil:
		return p, unavailable(err)
	case !found:
		return p, errNotFound
	}
	return p, nil
}

// save commits events and the new state; p.Version is updated.
func (s *Service) save(ctx context.Context, p *Person, expected int64, action string, changes ...eventstore.Change) error {
	p.UpdatedAt = s.Now.Now()
	p.SiteIDs, p.Channels, p.SearchTerms = nonNil(p.SiteIDs), nonNil(p.Channels), nonNil(p.SearchTerms)
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: "person", AggregateID: p.ID, ExpectedVersion: expected, Changes: changes,
		State: p, StateColl: s.Store.Persons,
		Audit: []audit.Record{s.Store.Record(ctx, "borrowing.person."+action, ARN(p.ID).String())},
	})
	if errors.Is(err, eventstore.ErrConcurrency) {
		return problem.Conflict("concurrent_modification", "person was modified concurrently, retry")
	}
	if err != nil {
		return unavailable(err)
	}
	p.Version = v
	return nil
}

// SniffPhoto returns the content type of an accepted photo (jpeg, png, webp, heic).
func SniffPhoto(data []byte) (string, bool) {
	if len(data) >= 12 && string(data[4:8]) == "ftyp" {
		switch string(data[8:12]) {
		case "heic", "heix", "heim", "heis", "mif1", "msf1":
			return "image/heic", true
		}
	}
	ct := http.DetectContentType(data)
	switch ct {
	case "image/jpeg", "image/png", "image/webp":
		return ct, true
	}
	return "", false
}

// storePhoto seals and uploads a photo, returning its object key and content type.
func (s *Service) storePhoto(ctx context.Context, id string, ph Photo) (string, string, error) {
	if s.MaxPhotoBytes > 0 && int64(len(ph.Data)) > s.MaxPhotoBytes {
		return "", "", problem.PayloadTooLarge("photo is too large")
	}
	ct, ok := SniffPhoto(ph.Data)
	if !ok {
		return "", "", problem.UnsupportedMediaType("photo must be jpeg, png, webp or heic")
	}
	sealed, err := s.Keys.SealField(ctx, id, fieldPhoto, string(ph.Data))
	if err != nil {
		return "", "", keyringDown(err)
	}
	key := "persons/" + id + "/" + ids.New()
	if err := s.Blobs.Put(ctx, key, []byte(sealed)); err != nil {
		return "", "", storageDown(err)
	}
	return key, ct, nil
}

// dropPhoto deletes an object no person refers to any more; failures are only logged.
func (s *Service) dropPhoto(ctx context.Context, key string) {
	if key == "" {
		return
	}
	if err := s.Blobs.Delete(ctx, key); err != nil {
		s.Log.WarnContext(ctx, "identity photo not deleted", "err", err)
	}
}

// Create stores a new person; the photo is optional.
func (s *Service) Create(ctx context.Context, in Input, photo *Photo) (Person, error) {
	in.FirstName, in.LastName = strings.TrimSpace(in.FirstName), strings.TrimSpace(in.LastName)
	if err := in.Validate(); err != nil {
		return Person{}, err
	}
	now := s.Now.Now()
	p := Person{
		ID: ids.New(), DocumentType: in.DocumentType, MemberID: in.MemberID, SiteIDs: []string{in.SiteID},
		Channels: channels(in.Email, in.Phone), Status: StatusActive, SearchTerms: s.Index.Terms(in.FirstName, in.LastName),
		CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now,
	}
	s.schedule(&p, now)
	pii := PII{FirstName: in.FirstName, LastName: in.LastName, BirthDate: in.BirthDate, Email: in.Email, Phone: in.Phone}
	var err error
	if p.PII, err = pii.convert(ctx, p.ID, s.Keys.SealField); err != nil {
		return Person{}, keyringDown(err)
	}
	if photo != nil {
		if p.PhotoKey, p.PhotoType, err = s.storePhoto(ctx, p.ID, *photo); err != nil {
			return Person{}, err
		}
	}
	data := CreatedData{PII: p.withoutContact(), DocumentType: p.DocumentType, MemberID: p.MemberID, SiteIDs: p.SiteIDs, HasPhoto: photo != nil}
	if err := s.save(ctx, &p, 0, "create", eventstore.Change{Type: EventCreated, Data: data}); err != nil {
		s.dropPhoto(ctx, p.PhotoKey)
		return Person{}, err
	}
	return p, nil
}

// Update applies a patch; changed identity fields are re-sealed.
func (s *Service) Update(ctx context.Context, id string, patch Patch) (Person, error) {
	if err := patch.Validate(); err != nil {
		return Person{}, err
	}
	p, err := s.Load(ctx, id)
	if err != nil {
		return p, err
	}
	if p.Status == StatusShredded {
		return p, errShredded
	}
	cur, err := p.convert(ctx, p.ID, s.Keys.OpenField)
	if err != nil {
		return p, problem.Internal(err)
	}
	var fields []string
	set := func(name string, dst *string, v *string) {
		if v != nil && strings.TrimSpace(*v) != *dst {
			*dst, fields = strings.TrimSpace(*v), append(fields, name)
		}
	}
	set("first_name", &cur.FirstName, patch.FirstName)
	set("last_name", &cur.LastName, patch.LastName)
	set("birth_date", &cur.BirthDate, patch.BirthDate)
	set("email", &cur.Email, patch.Email)
	set("phone", &cur.Phone, patch.Phone)
	set("document_type", &p.DocumentType, patch.DocumentType)
	set("member_id", &p.MemberID, patch.MemberID)
	if len(fields) == 0 {
		return p, nil
	}
	if p.PII, err = cur.convert(ctx, p.ID, s.Keys.SealField); err != nil {
		return p, keyringDown(err)
	}
	expected := p.Version
	p.Channels, p.SearchTerms = channels(cur.Email, cur.Phone), s.Index.Terms(cur.FirstName, cur.LastName)
	s.limitArchived(&p)
	data := UpdatedData{Fields: fields, PII: changedOnly(p.PII, fields).withoutContact(), DocumentType: p.DocumentType, MemberID: p.MemberID}
	return p, s.save(ctx, &p, expected, "update", eventstore.Change{Type: EventUpdated, Data: data})
}

func changedOnly(p PII, fields []string) PII {
	keep := func(name, v string) string {
		if slices.Contains(fields, name) {
			return v
		}
		return ""
	}
	return PII{FirstName: keep("first_name", p.FirstName), LastName: keep("last_name", p.LastName),
		BirthDate: keep("birth_date", p.BirthDate), Email: keep("email", p.Email), Phone: keep("phone", p.Phone)}
}

// ReplacePhoto stores a new ID photo and deletes the previous one.
func (s *Service) ReplacePhoto(ctx context.Context, id string, photo Photo) (Person, error) {
	p, err := s.Load(ctx, id)
	if err != nil {
		return p, err
	}
	if p.Status == StatusShredded {
		return p, errShredded
	}
	old := p.PhotoKey
	expected := p.Version
	if p.PhotoKey, p.PhotoType, err = s.storePhoto(ctx, p.ID, photo); err != nil {
		return p, err
	}
	s.limitArchived(&p)
	if err := s.save(ctx, &p, expected, "photo_replace", eventstore.Change{Type: EventPhotoReplaced, Data: struct{}{}}); err != nil {
		s.dropPhoto(ctx, p.PhotoKey)
		return p, err
	}
	s.dropPhoto(ctx, old)
	return p, nil
}

// Photo returns the decrypted ID photo and its content type.
func (s *Service) Photo(ctx context.Context, p Person) ([]byte, string, error) {
	notFound := problem.NotFound("photo_not_found", "no identity photo")
	if p.PhotoKey == "" || p.Status == StatusShredded {
		return nil, "", notFound
	}
	data, err := s.Blobs.Get(ctx, p.PhotoKey)
	if errors.Is(err, blob.ErrNotFound) {
		return nil, "", notFound
	}
	if err != nil {
		return nil, "", storageDown(err)
	}
	plain, err := s.Keys.OpenField(ctx, p.ID, fieldPhoto, string(bytes.TrimSpace(data)))
	if err != nil {
		return nil, "", notFound.Wrap(err)
	}
	return []byte(plain), p.PhotoType, nil
}
