package party

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Service handles the parties of one role (customers or suppliers).
type Service struct {
	Store *store.Store
	Keys  *cryptox.Keyring
	Role  string
	Clock clock.Func
	// Settings and Retention (years) tell when a deleted individual may be erased, see PurgeDeleted.
	Settings  *settings.Service
	Retention int
}

// notesField names the notes in the keyring.
const notesField = "notes"

func (s *Service) coll() *mongo.Collection {
	if s.Role == RoleSupplier {
		return s.Store.Suppliers
	}
	return s.Store.Customers
}

// ARN returns the identifier of a party (global: site "*").
func (s *Service) ARN(id string) arn.ARN { return access.ARN(s.Role, arn.Wildcard, id) }

// Load returns a live party, decrypted.
func (s *Service) Load(ctx context.Context, id string) (Party, error) {
	p, err := store.Load[Party](ctx, s.coll(), id, problem.NotFound(s.Role+"_not_found", s.Role+" not found"))
	if err != nil {
		return p, err
	}
	return s.open(ctx, p)
}

// Create validates and stores a new party.
func (s *Service) Create(ctx context.Context, in Input) (Party, error) {
	if err := normalize(&in, s.Role); err != nil {
		return Party{}, err
	}
	now := s.Clock.Now()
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
	now := s.Clock.Now()
	p.DeletedAt = &now
	p.Version++
	return s.save(ctx, p, "delete")
}

// save seals p, stores it and publishes finance.<role>.<action>.
func (s *Service) save(ctx context.Context, p Party, action string) error {
	p.UpdatedAt = s.Clock.Now()
	p.SearchTerms = s.Store.Index.Terms(p.Name, p.SIREN, p.SIRET, p.AccountCode)
	sealed, err := s.seal(ctx, p)
	if err != nil {
		return err
	}
	name := "finance." + s.Role + "."
	typ := name + map[string]string{"create": "created", "update": "updated", "delete": "deleted"}[action]
	data := sealed
	data.SearchTerms = nil
	eff := s.Store.Change(ctx, docstore.Event{Type: typ, Subject: p.ID, Site: arn.Wildcard, Data: data}, name+action, s.ARN(p.ID))
	return store.Problem(s.Store.Save(ctx, s.coll(), p.ID, p.Version, sealed, eff), s.Role)
}

// identityField is an identity field with its name in the keyring.
type identityField struct {
	name  string
	value *string
}

// fields returns the identity fields encrypted for individuals.
func fields(p *Party) []identityField {
	a := &p.Address
	out := []identityField{{"name", &p.Name}, {"phone", &p.Phone}, {"address.line1", &a.Line1}, {"address.line2", &a.Line2},
		{"address.postal_code", &a.PostalCode}, {"address.city", &a.City}, {notesField, &p.Notes}}
	for i := range p.Emails {
		out = append(out, identityField{"email", &p.Emails[i]})
	}
	return out
}

func (s *Service) seal(ctx context.Context, p Party) (Party, error) {
	return s.convert(ctx, p, s.Keys.SealField, "encryption unavailable")
}

func (s *Service) open(ctx context.Context, p Party) (Party, error) {
	return s.convert(ctx, p, func(ctx context.Context, subject, field, v string) (string, error) {
		if !cryptox.Sealed(v) {
			return v, nil // empty, or notes stored in clear by an older version
		}
		return s.Keys.OpenField(ctx, subject, field, v)
	}, "decryption unavailable")
}

// convert applies fn to the identity fields of an individual.
func (s *Service) convert(ctx context.Context, p Party, fn func(ctx context.Context, subject, field, s string) (string, error), failure string) (Party, error) {
	if !p.Sealed {
		return p, nil
	}
	p.Emails = append([]string{}, p.Emails...)
	for _, f := range fields(&p) {
		v, err := fn(ctx, p.ID, f.name, *f.value)
		if err != nil {
			return p, problem.Unavailable(failure).Wrap(err)
		}
		*f.value = v
	}
	return p, nil
}

// Sorts are the sort orders of the party lists. Names are encrypted for individuals, so the store cannot sort by them.
var Sorts = pagination.Sortable{
	"account": {Key: "account_code"},
	"created": {Key: "created_at"},
	"kind":    {Key: "kind"},
}

// Filter narrows a list.
type Filter struct {
	Order  *pagination.Order
	Query  string
	Kind   string
	UserID string
}

// List returns a page of live parties, decrypted.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Party, error) {
	d := mongox.NotDeleted(store.Where([2]string{"kind", f.Kind}, [2]string{"user_id", f.UserID}))
	if q := s.Store.Index.Query(f.Query); len(q) > 0 {
		d = append(d, bson.E{Key: "search_terms", Value: bson.D{{Key: "$all", Value: q}}})
	}
	ps, err := store.PageBy[Party](ctx, s.coll(), d, f.Order, after, limit)
	if err != nil {
		return nil, err
	}
	for i, p := range ps {
		if ps[i], err = s.open(ctx, p); err != nil {
			return nil, err
		}
	}
	return ps, nil
}
