package party

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/search"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Keyring encrypts personal data per subject.
type Keyring interface {
	SealString(ctx context.Context, subject, s string) (string, error)
	OpenString(ctx context.Context, subject, sealed string) (string, error)
}

// Service handles the parties of one role (customers or suppliers).
type Service struct {
	Store *store.Store
	Keys  Keyring
	Index *search.Index
	Role  string
	Now   func() time.Time
}

func (s *Service) coll() *mongo.Collection {
	if s.Role == RoleSupplier {
		return s.Store.Suppliers
	}
	return s.Store.Customers
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// ARN returns the identifier of a party (global: site "*").
func (s *Service) ARN(id string) arn.ARN { return access.ARN(s.Role, arn.Wildcard, id) }

func unavailable(err error) error { return problem.Unavailable("finance store unavailable").Wrap(err) }

func (s *Service) notFound() error {
	return problem.NotFound(s.Role+"_not_found", s.Role+" not found")
}

// Load returns a live party, decrypted.
func (s *Service) Load(ctx context.Context, id string) (Party, error) {
	if !ids.Valid(id) {
		return Party{}, s.notFound()
	}
	p, found, err := store.Get[Party](ctx, s.coll(), store.ByID(id))
	switch {
	case err != nil:
		return p, unavailable(err)
	case !found || p.DeletedAt != nil:
		return p, s.notFound()
	}
	return s.open(ctx, p)
}

// Create validates and stores a new party.
func (s *Service) Create(ctx context.Context, in Input) (Party, error) {
	if err := normalize(&in, s.Role); err != nil {
		return Party{}, err
	}
	now := s.now()
	p := Party{ID: ids.New(), Version: 1, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now}
	prefix := "C"
	if s.Role == RoleSupplier {
		prefix = "F"
	}
	p.AccountCode = prefix + strings.ToUpper(p.ID[len(p.ID)-8:])
	p.apply(in)
	return p, s.save(ctx, p, "create")
}

// Update replaces the editable fields of p.
func (s *Service) Update(ctx context.Context, p Party, in Input) (Party, error) {
	if err := normalize(&in, s.Role); err != nil {
		return p, err
	}
	p.apply(in)
	p.Version++
	return p, s.save(ctx, p, "update")
}

// Delete soft-deletes p (issued documents keep their own snapshot).
func (s *Service) Delete(ctx context.Context, p Party) error {
	now := s.now()
	p.DeletedAt = &now
	p.Version++
	return s.save(ctx, p, "delete")
}

// save seals p, stores it and publishes finance.<role>.<action>.
func (s *Service) save(ctx context.Context, p Party, action string) error {
	p.UpdatedAt = s.now()
	p.SearchTerms = s.Index.Terms(p.Name, p.SIREN, p.SIRET, p.AccountCode)
	sealed, err := s.seal(ctx, p)
	if err != nil {
		return err
	}
	typ := "finance." + s.Role + "." + map[string]string{"create": "created", "update": "updated", "delete": "deleted"}[action]
	err = s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		if err := store.Put(ctx, s.coll(), p.ID, p.Version, sealed); err != nil {
			return store.Effects{}, err
		}
		data := sealed
		data.SearchTerms = nil
		return store.Effects{
			Events: []store.Event{{Type: typ, Subject: p.ID, Site: arn.Wildcard, Data: data}},
			Audit:  []audit.Record{store.Record(ctx, "finance."+s.Role+"."+action, s.ARN(p.ID).String())},
		}, nil
	})
	if errors.Is(err, store.ErrConflict) {
		return problem.Conflict("concurrent_modification", s.Role+" was modified concurrently, retry")
	}
	if err != nil {
		return unavailable(err)
	}
	return nil
}

// fields returns the identity fields encrypted for individuals.
func fields(p *Party) []*string {
	out := []*string{&p.Name, &p.Phone, &p.Address.Line1, &p.Address.Line2, &p.Address.PostalCode, &p.Address.City}
	for i := range p.Emails {
		out = append(out, &p.Emails[i])
	}
	return out
}

func (s *Service) seal(ctx context.Context, p Party) (Party, error) {
	if !p.Sealed {
		return p, nil
	}
	p.Emails = append([]string{}, p.Emails...)
	for _, f := range fields(&p) {
		v, err := s.Keys.SealString(ctx, p.ID, *f)
		if err != nil {
			return p, problem.Unavailable("encryption unavailable").Wrap(err)
		}
		*f = v
	}
	return p, nil
}

func (s *Service) open(ctx context.Context, p Party) (Party, error) {
	if !p.Sealed {
		return p, nil
	}
	p.Emails = append([]string{}, p.Emails...)
	for _, f := range fields(&p) {
		v, err := s.Keys.OpenString(ctx, p.ID, *f)
		if err != nil {
			return p, problem.Unavailable("decryption unavailable").Wrap(err)
		}
		*f = v
	}
	return p, nil
}

// Filter narrows a list.
type Filter struct {
	Query  string
	Kind   string
	UserID string
}

// List returns a page of live parties, decrypted.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Party, error) {
	d := mongox.NotDeleted(bson.D{})
	if f.Kind != "" {
		d = append(d, bson.E{Key: "kind", Value: f.Kind})
	}
	if f.UserID != "" {
		d = append(d, bson.E{Key: "user_id", Value: f.UserID})
	}
	if q := s.Index.Query(f.Query); len(q) > 0 {
		d = append(d, bson.E{Key: "search_terms", Value: bson.D{{Key: "$all", Value: q}}})
	}
	ps, err := store.Page[Party](ctx, s.coll(), d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	for i, p := range ps {
		if ps[i], err = s.open(ctx, p); err != nil {
			return nil, err
		}
	}
	return ps, nil
}
