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
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/blob"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/search"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// Keyring encrypts PII and photos per subject.
type Keyring interface {
	Seal(ctx context.Context, subject string, plaintext []byte) (string, error)
	Open(ctx context.Context, subject, sealed string) ([]byte, error)
	SealString(ctx context.Context, subject, s string) (string, error)
	OpenString(ctx context.Context, subject, sealed string) (string, error)
	Shred(ctx context.Context, subject string) error
}

// Service handles person commands and queries.
type Service struct {
	Store            *store.Store
	Keys             Keyring
	Blobs            blob.Store
	Index            *search.Index
	MaxPhotoBytes    int64
	PhotoRetention   time.Duration
	ArchiveRetention time.Duration
	Log              *slog.Logger
	Now              func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

var (
	errNotFound = problem.NotFound("person_not_found", "person not found")
	errShredded = problem.Conflict("person_shredded", "the identity of this person was erased")
)

func unavailable(err error) error { return problem.Unavailable("person store unavailable").Wrap(err) }

// Load returns the person state or a not found problem.
func (s *Service) Load(ctx context.Context, id string) (Person, error) {
	if !ids.Valid(id) {
		return Person{}, errNotFound
	}
	p, found, err := store.Get[Person](ctx, s.Store.Persons, id)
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
	p.UpdatedAt = s.now()
	if p.SiteIDs == nil {
		p.SiteIDs = []string{}
	}
	if p.Channels == nil {
		p.Channels = []string{}
	}
	if p.SearchTerms == nil {
		p.SearchTerms = []string{}
	}
	v, err := s.Store.Events.Save(ctx, eventstore.Commit{
		AggregateType: "person", AggregateID: p.ID, ExpectedVersion: expected, Changes: changes,
		State: p, StateColl: s.Store.Persons,
		Audit: []audit.Record{store.Record(ctx, "borrowing.person."+action, ARN(p.ID).String())},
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
	sealed, err := s.Keys.Seal(ctx, id, ph.Data)
	if err != nil {
		return "", "", problem.Unavailable("keyring unavailable").Wrap(err)
	}
	key := photoKey(id)
	if err := s.Blobs.Put(ctx, key, []byte(sealed)); err != nil {
		return "", "", problem.Unavailable("identity storage unavailable").Wrap(err)
	}
	return key, ct, nil
}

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
	now := s.now()
	p := Person{
		ID: ids.New(), DocumentType: in.DocumentType, MemberID: in.MemberID, SiteIDs: []string{in.SiteID},
		Channels: channels(in.Email, in.Phone), Status: StatusActive, SearchTerms: s.Index.Terms(in.FirstName, in.LastName),
		CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now,
	}
	s.schedule(&p, now)
	sealed, err := s.seal(ctx, p.ID, PII{FirstName: in.FirstName, LastName: in.LastName, BirthDate: in.BirthDate,
		Email: in.Email, Phone: in.Phone})
	if err != nil {
		return Person{}, problem.Unavailable("keyring unavailable").Wrap(err)
	}
	p.setPII(sealed)
	if photo != nil {
		if p.PhotoKey, p.PhotoType, err = s.storePhoto(ctx, p.ID, *photo); err != nil {
			return Person{}, err
		}
	}
	data := CreatedData{PII: sealed, DocumentType: p.DocumentType, MemberID: p.MemberID, SiteIDs: p.SiteIDs, HasPhoto: photo != nil}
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
	cur, err := s.open(ctx, p.ID, p.pii())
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
	sealed, err := s.seal(ctx, p.ID, cur)
	if err != nil {
		return p, problem.Unavailable("keyring unavailable").Wrap(err)
	}
	expected := p.Version
	p.setPII(sealed)
	p.Channels, p.SearchTerms = channels(cur.Email, cur.Phone), s.Index.Terms(cur.FirstName, cur.LastName)
	data := UpdatedData{Fields: fields, PII: changedOnly(sealed, fields), DocumentType: p.DocumentType, MemberID: p.MemberID}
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
	if err := s.save(ctx, &p, expected, "photo_replace", eventstore.Change{Type: EventPhotoReplaced, Data: PhotoReplacedData{}}); err != nil {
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
		return nil, "", problem.Unavailable("identity storage unavailable").Wrap(err)
	}
	plain, err := s.Keys.Open(ctx, p.ID, string(bytes.TrimSpace(data)))
	if err != nil {
		return nil, "", notFound.Wrap(err)
	}
	return plain, p.PhotoType, nil
}
