package location

import (
	"context"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Move re-parents a node ("" = site root); the paths of its subtree and of the items it holds
// are rewritten in the same transaction.
func (s *Service) Move(ctx context.Context, id, parentID string) (Location, error) {
	l, err := s.Get(ctx, id)
	if err != nil {
		return l, err
	}
	if l.ParentID == parentID {
		return l, nil
	}
	p, err := s.parent(ctx, l.SiteID, parentID)
	if err != nil {
		return l, err
	}
	if strings.HasPrefix(p.Path, l.Path) {
		return l, errCycle
	}
	oldPath, newPath := l.Path, p.Path+l.ID+"/"
	shift := p.Depth + 1 - l.Depth
	if err := s.checkDepth(ctx, oldPath, shift); err != nil {
		return l, err
	}
	rec := s.record(ctx, "move", l).WithRef("parent", ARN(l.SiteID, parentID).String())
	moved := MovedData{RootID: l.ID, FromParentID: l.ParentID, ToParentID: parentID}
	l.ParentID, l.Path, l.Depth, l.UpdatedAt = parentID, newPath, l.Depth+shift, s.Clock.Now()
	under := bson.D{{Key: "$regex", Value: "^" + regexp.QuoteMeta(oldPath)}}
	err = s.Store.TxEffects(ctx, func(ctx context.Context) (eff docstore.Effects, err error) {
		if _, err := s.Store.Locations.UpdateMany(ctx, bson.D{{Key: "path", Value: under}},
			rewrite("path", oldPath, newPath, bson.E{Key: "depth", Value: bson.D{{Key: "$add", Value: bson.A{"$depth", shift}}}})); err != nil {
			return eff, err
		}
		if _, err := s.Store.Locations.UpdateOne(ctx, mongox.ByID(l.ID), bson.D{{Key: "$set", Value: bson.D{
			{Key: "parent_id", Value: parentID}, {Key: "updated_at", Value: l.UpdatedAt}}}}); err != nil {
			return eff, err
		}
		if _, err := s.Store.Items.UpdateMany(ctx, bson.D{{Key: "location_path", Value: under}},
			rewrite("location_path", oldPath, newPath)); err != nil {
			return eff, err
		}
		ds, err := s.descendants(ctx, newPath)
		return docstore.Effects{Audit: []audit.Record{rec}, Events: events(EventMoved, append([]Location{l}, ds...), func(n Location) any {
			d := moved
			d.ID, d.SiteID, d.Depth = n.ID, n.SiteID, n.Depth
			return d
		})}, err
	})
	return l, writeErr(err)
}

// rewrite returns an update pipeline replacing the oldPrefix of field by newPrefix.
func rewrite(field, oldPrefix, newPrefix string, extra ...bson.E) bson.A {
	set := bson.D{{Key: field, Value: bson.D{{Key: "$concat", Value: bson.A{newPrefix,
		bson.D{{Key: "$substrCP", Value: bson.A{"$" + field, len(oldPrefix), 1 << 20}}}}}}}}
	return bson.A{bson.D{{Key: "$set", Value: append(set, extra...)}}}
}

// checkDepth rejects a move that would push the deepest descendant beyond MaxDepth.
func (s *Service) checkDepth(ctx context.Context, path string, shift int) error {
	if shift <= 0 {
		return nil
	}
	var deepest Location
	err := s.Store.Locations.FindOne(ctx, bson.D{{Key: "path", Value: bson.Regex{Pattern: "^" + regexp.QuoteMeta(path)}}},
		options.FindOne().SetSort(bson.D{{Key: "depth", Value: -1}}).SetProjection(bson.D{{Key: "depth", Value: 1}})).Decode(&deepest)
	if err != nil {
		return unavailable(err)
	}
	if deepest.Depth+shift >= MaxDepth {
		return errTooDeep
	}
	return nil
}

// Resolve finds a location of a site by ID or by its name path ("Salle A/Armoire 1").
func (s *Service) Resolve(ctx context.Context, site, ref string) (Location, error) {
	if l, err := s.Get(ctx, ref); err == nil && l.SiteID == site {
		return l, nil
	}
	parent := ""
	var l Location
	for _, name := range strings.Split(ref, "/") {
		key := NameKey(name)
		if key == "" {
			return l, errNotFound
		}
		err := s.Store.Locations.FindOne(ctx, bson.D{{Key: "site_id", Value: site}, {Key: "parent_id", Value: parent},
			{Key: "name_key", Value: key}}).Decode(&l)
		if err != nil {
			return l, errNotFound
		}
		parent = l.ID
	}
	return l, nil
}

// Each calls fn for every location of a site, parents before children.
func (s *Service) Each(ctx context.Context, f Filter, fn func(Location) error) error {
	d, err := s.bson(ctx, f)
	if err != nil {
		return err
	}
	return store.Each(ctx, s.Store.Locations, d, bson.D{{Key: "depth", Value: 1}, {Key: "_id", Value: 1}}, unavailable, fn)
}

// Names returns the name path of a location ("Salle A/Armoire 1").
func (s *Service) Names(ctx context.Context, l Location) (string, error) {
	v, err := s.View(ctx, l)
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, len(v.Ancestors)+1)
	for _, a := range v.Ancestors {
		parts = append(parts, a.Name)
	}
	return strings.Join(append(parts, l.Name), "/"), nil
}
