package person

import (
	"context"
	"errors"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// PermIdentityRead is the permission of identity reads, and their audit action.
const PermIdentityRead = "borrowing.identity.read"

// DisplayName returns "First Last", or a pseudonym once the identity is shredded.
func (s *Service) DisplayName(ctx context.Context, p Person) string {
	first, err1 := s.Keys.OpenField(ctx, p.ID, fieldFirstName, p.FirstName)
	last, err2 := s.Keys.OpenField(ctx, p.ID, fieldLastName, p.LastName)
	if err := errors.Join(err1, err2); err != nil || p.Status == StatusShredded {
		if err != nil && !errors.Is(err, cryptox.ErrShredded) {
			s.Log.WarnContext(ctx, "person name not readable", "person", p.ID, "err", err)
		}
		return Pseudonym(p.ID)
	}
	return strings.TrimSpace(first + " " + last)
}

// View converts a state document (no identity data beyond the display name).
func (s *Service) View(ctx context.Context, p Person) View {
	return View{
		ID: p.ID, DisplayName: s.DisplayName(ctx, p), DocumentType: p.DocumentType, MemberID: p.MemberID,
		SiteIDs: nonNil(p.SiteIDs), Channels: nonNil(p.Channels), HasPhoto: p.PhotoKey != "", Status: p.Status,
		ArchiveAt: p.ArchiveAt, ShredAt: p.ShredAt, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

// Identity decrypts the identity of p.
func (s *Service) Identity(ctx context.Context, p Person) (Identity, error) {
	if p.Status == StatusShredded {
		return Identity{}, errShredded
	}
	v, err := p.convert(ctx, p.ID, s.Keys.OpenField)
	if errors.Is(err, cryptox.ErrShredded) {
		return Identity{}, errShredded
	}
	if err != nil {
		return Identity{}, problem.Internal(err)
	}
	return Identity{ID: p.ID, FirstName: v.FirstName, LastName: v.LastName, BirthDate: v.BirthDate, Email: v.Email,
		Phone: v.Phone, DocumentType: p.DocumentType, HasPhoto: p.PhotoKey != ""}, nil
}

// AuditRead records a read of the identity or photo (field) of a person.
func (s *Service) AuditRead(ctx context.Context, p Person, field string) error {
	return s.Store.Audit(ctx, s.Store.Record(ctx, PermIdentityRead, ARN(p.ID).String()).WithRef("field", field))
}

// Sorts are the sort orders of the person list. Names are encrypted, so the store cannot sort by them.
var Sorts = pagination.Sortable{
	"created":  {Key: "created_at"},
	"document": {Key: "document_type"},
	"status":   {Key: "status"},
}

// Filter narrows a person list. Scope restricts results to the persons of the granted sites or IDs.
type Filter struct {
	Order  *pagination.Order
	Scope  authzclient.Scope
	Query  string
	Status string
	Site   string
}

func scopeFilter(s authzclient.Scope) bson.D {
	or := bson.A{bson.D{{Key: "site_ids", Value: bson.D{{Key: "$in", Value: nonNil(s.Sites)}}}}}
	if len(s.IDs) > 0 {
		or = append(or, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: s.IDs}}}})
	}
	return bson.D{{Key: "$or", Value: or}}
}

// List returns up to limit persons after the given ID (ascending).
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]View, error) {
	d := bson.D{}
	if f.Status != "" {
		d = append(d, bson.E{Key: "status", Value: f.Status})
	}
	if f.Site != "" {
		d = append(d, bson.E{Key: "site_ids", Value: f.Site})
	}
	if terms := s.Index.Query(f.Query); len(terms) > 0 {
		d = append(d, bson.E{Key: "search_terms", Value: bson.D{{Key: "$all", Value: terms}}})
	}
	if !f.Scope.All {
		d = append(d, scopeFilter(f.Scope)...)
	}
	ps, err := mongox.PageBy[Person](ctx, s.Store.Persons, d, f.Order, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	out := make([]View, 0, len(ps))
	for _, p := range ps {
		out = append(out, s.View(ctx, p))
	}
	return out, nil
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
