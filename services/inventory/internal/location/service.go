package location

import (
	"context"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/text"
)

// Service handles locations and node types.
type Service struct {
	Store *store.Store
	Now   func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func record(ctx context.Context, action string, l Location) audit.Record {
	return store.Record(ctx, "inventory.location."+action, ARN(l.SiteID, l.ID).String())
}

// Get returns a location or a not found problem.
func (s *Service) Get(ctx context.Context, id string) (Location, error) {
	l, found, err := store.Get[Location](ctx, s.Store.Locations, id)
	switch {
	case err != nil:
		return l, unavailable(err)
	case !found:
		return l, errNotFound
	}
	return l, nil
}

// View returns a location with its ancestors.
func (s *Service) View(ctx context.Context, l Location) (View, error) {
	v := View{Location: l, Ancestors: []Ref{}}
	ids := IDsOf(l.Path)
	if len(ids) <= 1 {
		return v, nil
	}
	cur, err := s.Store.Locations.Find(ctx, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: ids[:len(ids)-1]}}}},
		options.Find().SetProjection(bson.D{{Key: "name", Value: 1}, {Key: "type", Value: 1}}))
	if err != nil {
		return v, unavailable(err)
	}
	var refs []Ref
	if err := cur.All(ctx, &refs); err != nil {
		return v, unavailable(err)
	}
	byID := map[string]Ref{}
	for _, r := range refs {
		byID[r.ID] = r
	}
	for _, id := range ids[:len(ids)-1] {
		if r, ok := byID[id]; ok {
			v.Ancestors = append(v.Ancestors, r)
		}
	}
	return v, nil
}

func terms(l *Location) {
	l.NameKey = strings.Join(text.Tokens(l.Name), " ")
	l.SearchTerms = text.Terms(l.Name, l.Type)
}

// Create adds a node under its parent (or at the site root).
func (s *Service) Create(ctx context.Context, in Input) (Location, error) {
	if err := in.Validate(); err != nil {
		return Location{}, err
	}
	if err := s.requireType(ctx, in.SiteID, in.Type); err != nil {
		return Location{}, err
	}
	now := s.now()
	l := Location{ID: ids.New(), SiteID: in.SiteID, ParentID: in.ParentID, Type: in.Type,
		Name: strings.TrimSpace(in.Name), Description: in.Description, CreatedAt: now, UpdatedAt: now}
	parentPath := "/"
	if in.ParentID != "" {
		p, found, err := store.Get[Location](ctx, s.Store.Locations, in.ParentID)
		switch {
		case err != nil:
			return l, unavailable(err)
		case !found || p.SiteID != in.SiteID:
			return l, errParentNotFound
		case p.Depth+1 >= MaxDepth:
			return l, errTooDeep
		}
		parentPath, l.Depth = p.Path, p.Depth+1
	}
	l.Path = parentPath + l.ID + "/"
	terms(&l)
	err := s.Store.Tx(ctx, []audit.Record{record(ctx, "create", l)}, func(ctx context.Context) error {
		if _, err := s.Store.Locations.InsertOne(ctx, l); err != nil {
			return err
		}
		return s.publish(ctx, EventCreated, []Location{l}, func(l Location) any {
			return CreatedData{ID: l.ID, SiteID: l.SiteID, ParentID: l.ParentID, Type: l.Type, Name: l.Name, Depth: l.Depth}
		})
	})
	return l, writeErr(err)
}

func writeErr(err error) error {
	switch {
	case err == nil:
		return nil
	case mongox.IsDuplicate(err):
		return errDuplicate
	case problem.From(err).Status < 500:
		return err
	}
	return unavailable(err)
}

// Update renames, retypes or describes a node.
func (s *Service) Update(ctx context.Context, id string, p Patch) (Location, error) {
	if err := p.Validate(); err != nil {
		return Location{}, err
	}
	l, err := s.Get(ctx, id)
	if err != nil {
		return l, err
	}
	prev := l
	if p.Type != nil && *p.Type != l.Type {
		if err := s.requireType(ctx, l.SiteID, *p.Type); err != nil {
			return l, err
		}
		l.Type = *p.Type
	}
	if p.Name != nil {
		l.Name = strings.TrimSpace(*p.Name)
	}
	if p.Description != nil {
		l.Description = *p.Description
	}
	l.UpdatedAt = s.now()
	terms(&l)
	err = s.Store.Tx(ctx, []audit.Record{record(ctx, "update", l)}, func(ctx context.Context) error {
		if _, err := s.Store.Locations.ReplaceOne(ctx, bson.D{{Key: "_id", Value: l.ID}}, l); err != nil {
			return err
		}
		changed := changes(prev, l)
		if err := s.publish(ctx, EventUpdated, []Location{l}, updated(changed)); err != nil || prev.Name == l.Name {
			return err
		}
		// Descendants denormalise the ancestor names (search): refresh each of them.
		ds, err := s.descendants(ctx, l.Path)
		if err != nil {
			return err
		}
		return s.publish(ctx, EventUpdated, ds, updated([]string{ChangedAncestors}))
	})
	return l, writeErr(err)
}

// Delete removes an empty node (no sub-location, no live item).
func (s *Service) Delete(ctx context.Context, id string) error {
	l, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	err = s.Store.Tx(ctx, []audit.Record{record(ctx, "delete", l)}, func(ctx context.Context) error {
		if n, err := s.Store.Locations.CountDocuments(ctx, bson.D{{Key: "parent_id", Value: id}}, options.Count().SetLimit(1)); err != nil || n > 0 {
			return orNotEmpty(err)
		}
		f := mongox.NotDeleted(bson.D{{Key: "location_id", Value: id}})
		if n, err := s.Store.Items.CountDocuments(ctx, f, options.Count().SetLimit(1)); err != nil || n > 0 {
			return orNotEmpty(err)
		}
		if _, err := s.Store.Locations.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}}); err != nil {
			return err
		}
		return s.publish(ctx, EventDeleted, []Location{l}, func(l Location) any {
			return DeletedData{ID: l.ID, SiteID: l.SiteID, ParentID: l.ParentID}
		})
	})
	return writeErr(err)
}

func orNotEmpty(err error) error {
	if err != nil {
		return err
	}
	return errNotEmpty
}

// Filter narrows a location list. Scope restricts results to what the caller may read.
type Filter struct {
	Site   string
	Parent string // "root" for root nodes
	Under  string // subtree of this node (excluded)
	Query  string
	Scope  authzclient.Scope
}

func (s *Service) bson(ctx context.Context, f Filter) (bson.D, error) {
	d := bson.D{}
	if f.Site != "" {
		d = append(d, bson.E{Key: "site_id", Value: f.Site})
	}
	switch f.Parent {
	case "":
	case "root":
		d = append(d, bson.E{Key: "parent_id", Value: ""})
	default:
		d = append(d, bson.E{Key: "parent_id", Value: f.Parent})
	}
	if f.Under != "" {
		u, err := s.Get(ctx, f.Under)
		if err != nil {
			return nil, err
		}
		d = append(d, bson.E{Key: "path", Value: bson.Regex{Pattern: "^" + regexp.QuoteMeta(u.Path) + "."}})
	}
	if m := text.Match(f.Query); m != nil {
		d = append(d, bson.E{Key: "search_terms", Value: m})
	}
	if !f.Scope.All {
		or := bson.A{bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: append([]string{}, f.Scope.IDs...)}}}}}
		if len(f.Scope.Sites) > 0 {
			or = append(or, bson.D{{Key: "site_id", Value: bson.D{{Key: "$in", Value: f.Scope.Sites}}}})
		}
		d = append(d, bson.E{Key: "$or", Value: or})
	}
	return d, nil
}

// List returns up to limit locations after the given ID (ascending).
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Location, error) {
	d, err := s.bson(ctx, f)
	if err != nil {
		return nil, err
	}
	ls, err := store.Page[Location](ctx, s.Store.Locations, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return ls, nil
}
