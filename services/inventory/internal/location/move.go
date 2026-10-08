package location

import (
	"context"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/text"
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
	newParentPath, newDepth := "/", 0
	if parentID != "" {
		p, err := s.Get(ctx, parentID)
		switch {
		case err != nil:
			return l, errParentNotFound
		case p.SiteID != l.SiteID:
			return l, errParentNotFound
		case strings.HasPrefix(p.Path, l.Path):
			return l, errCycle
		}
		newParentPath, newDepth = p.Path, p.Depth+1
	}
	oldPath, newPath := l.Path, newParentPath+l.ID+"/"
	shift := newDepth - l.Depth
	if err := s.checkDepth(ctx, oldPath, shift); err != nil {
		return l, err
	}
	rec := record(ctx, "move", l).WithRef("parent", ARN(l.SiteID, parentID).String())
	moved := MovedData{RootID: l.ID, FromParentID: l.ParentID, ToParentID: parentID}
	l.ParentID, l.Path, l.Depth, l.UpdatedAt = parentID, newPath, newDepth, s.now()
	under := bson.D{{Key: "$regex", Value: "^" + regexp.QuoteMeta(oldPath)}}
	err = s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		if _, err := s.Store.Locations.UpdateMany(ctx, bson.D{{Key: "path", Value: under}},
			rewrite("path", oldPath, newPath, bson.E{Key: "depth", Value: bson.D{{Key: "$add", Value: bson.A{"$depth", shift}}}})); err != nil {
			return err
		}
		if _, err := s.Store.Locations.UpdateOne(ctx, bson.D{{Key: "_id", Value: l.ID}}, bson.D{{Key: "$set", Value: bson.D{
			{Key: "parent_id", Value: parentID}, {Key: "updated_at", Value: l.UpdatedAt}}}}); err != nil {
			return err
		}
		if _, err := s.Store.Items.UpdateMany(ctx, bson.D{{Key: "location_path", Value: under}},
			rewrite("location_path", oldPath, newPath)); err != nil {
			return err
		}
		ds, err := s.descendants(ctx, newPath)
		if err != nil {
			return err
		}
		return s.publish(ctx, EventMoved, append([]Location{l}, ds...), func(n Location) any {
			d := moved
			d.ID, d.SiteID, d.Depth = n.ID, n.SiteID, n.Depth
			return d
		})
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
		key := strings.Join(text.Tokens(name), " ")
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
	cur, err := s.Store.Locations.Find(ctx, d, options.Find().SetSort(bson.D{{Key: "depth", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return unavailable(err)
	}
	defer func() { _ = cur.Close(ctx) }()
	for cur.Next(ctx) {
		var l Location
		if err := cur.Decode(&l); err != nil {
			return unavailable(err)
		}
		if err := fn(l); err != nil {
			return err
		}
	}
	return cur.Err()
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
