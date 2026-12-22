package location

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Service handles locations and node types.
type Service struct {
	Store *store.Store
	Clock clock.Func
	// Codes generates short codes (tests); nil uses random ones.
	Codes func() string
}

func (s *Service) record(ctx context.Context, action string, l Location) audit.Record {
	return s.Store.Record(ctx, "inventory.location."+action, ARN(l.SiteID, l.ID).String())
}

// Get returns a location or a not found problem.
func (s *Service) Get(ctx context.Context, id string) (Location, error) {
	return store.Load[Location](ctx, s.Store.Locations, mongox.ByID(id), errNotFound, unavailable)
}

// View returns a location with its ancestors.
func (s *Service) View(ctx context.Context, l Location) (View, error) {
	v := View{Location: l, Ancestors: []Ref{}}
	ids := IDsOf(l.Path)
	if len(ids) <= 1 {
		return v, nil
	}
	refs, err := mongox.Find[Ref](ctx, s.Store.Locations, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: ids[:len(ids)-1]}}}},
		options.Find().SetProjection(bson.D{{Key: "name", Value: 1}, {Key: "type", Value: 1}}))
	if err != nil {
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
	l.NameKey = NameKey(l.Name)
	l.SearchTerms = text.Terms(l.Name, l.Type, l.ShortCode)
}

// Create adds a node under its parent (or at the site root).
func (s *Service) Create(ctx context.Context, in Input) (Location, error) {
	if err := in.Validate(); err != nil {
		return Location{}, err
	}
	if err := s.requireType(ctx, in.SiteID, in.Type); err != nil {
		return Location{}, err
	}
	now := s.Clock.Now()
	l := Location{ID: ids.New(), SiteID: in.SiteID, ParentID: in.ParentID, Type: in.Type,
		Name: strings.TrimSpace(in.Name), Description: in.Description, CreatedAt: now, UpdatedAt: now}
	p, err := s.parent(ctx, in.SiteID, in.ParentID)
	if err != nil {
		return l, err
	}
	if l.Depth = p.Depth + 1; l.Depth >= MaxDepth {
		return l, errTooDeep
	}
	l.Path = p.Path + l.ID + "/"
	return s.insert(ctx, l)
}

// insert stores a new node with a fresh short code.
func (s *Service) insert(ctx context.Context, l Location) (Location, error) {
	eff := docstore.Effects{Audit: []audit.Record{s.record(ctx, "create", l)}, Events: events(EventCreated, []Location{l}, func(l Location) any {
		return CreatedData{ID: l.ID, SiteID: l.SiteID, ParentID: l.ParentID, Type: l.Type, Name: l.Name, Depth: l.Depth}
	})}
	return l, writeErr(s.withCode(&l, func() error {
		return s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
			_, err := s.Store.Locations.InsertOne(ctx, l)
			return eff, err
		})
	}))
}

// parent returns the parent node named by id in a site; "" is the site root.
func (s *Service) parent(ctx context.Context, site, id string) (Location, error) {
	if id == "" {
		return Location{Path: "/", Depth: -1}, nil
	}
	p, err := s.Get(ctx, id)
	if errors.Is(err, errNotFound) || err == nil && p.SiteID != site {
		return p, errParentNotFound
	}
	return p, err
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
	l.UpdatedAt = s.Clock.Now()
	terms(&l)
	err = s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		eff := docstore.Effects{Audit: []audit.Record{s.record(ctx, "update", l)}, Events: events(EventUpdated, []Location{l}, updated(changes(prev, l)))}
		if _, err := s.Store.Locations.ReplaceOne(ctx, mongox.ByID(l.ID), l); err != nil || prev.Name == l.Name {
			return eff, err
		}
		// Descendants denormalise the ancestor names (search): refresh each of them.
		ds, err := s.descendants(ctx, l.Path)
		eff.Events = append(eff.Events, events(EventUpdated, ds, updated([]string{ChangedAncestors}))...)
		return eff, err
	})
	return l, writeErr(err)
}

// Delete removes an empty node (no sub-location, no live item).
func (s *Service) Delete(ctx context.Context, id string) error {
	l, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	eff := docstore.Effects{Audit: []audit.Record{s.record(ctx, "delete", l)}, Events: events(EventDeleted, []Location{l}, func(l Location) any {
		return DeletedData{ID: l.ID, SiteID: l.SiteID, ParentID: l.ParentID}
	})}
	return writeErr(s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		for c, held := range map[*mongo.Collection]bson.D{
			s.Store.Locations: {{Key: "parent_id", Value: id}},
			s.Store.Items:     mongox.NotDeleted(bson.D{{Key: "location_id", Value: id}}),
		} {
			n, err := c.CountDocuments(ctx, held, options.Count().SetLimit(1))
			if err != nil {
				return eff, err
			}
			if n > 0 {
				return eff, errNotEmpty
			}
		}
		_, err := s.Store.Locations.DeleteOne(ctx, mongox.ByID(id))
		return eff, err
	}))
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
	d := store.Where("site_id", f.Site)
	if f.Parent == "root" {
		d = append(d, bson.E{Key: "parent_id", Value: ""})
	} else if f.Parent != "" {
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
	return store.InScope(d, f.Scope, "site_id", "", "_id"), nil
}

// List returns up to limit locations after the given ID (ascending).
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Location, error) {
	d, err := s.bson(ctx, f)
	if err != nil {
		return nil, err
	}
	ls, err := mongox.Page[Location](ctx, s.Store.Locations, d, after, limit)
	return ls, unavailable(err)
}
