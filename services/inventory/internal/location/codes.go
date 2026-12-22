package location

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/shortcode"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

var errNoCode = problem.NotFound("location_not_found", "no location with this code")

// ByCode returns the location with a short code, as printed on its label.
func (s *Service) ByCode(ctx context.Context, code string) (Location, error) {
	return store.Load[Location](ctx, s.Store.Locations,
		bson.D{{Key: "short_code", Value: shortcode.Normalize(shortcode.Location, code)}}, errNoCode, unavailable)
}

// withCode runs write with a new short code set on l, again with another one when the code is taken.
func (s *Service) withCode(l *Location, write func() error) (err error) {
	for range 3 {
		l.ShortCode = shortcode.New(shortcode.Location)
		if s.Codes != nil {
			l.ShortCode = s.Codes()
		}
		terms(l)
		if err = write(); !codeTaken(err) {
			return err
		}
	}
	return err
}

// codeTaken tells a short code collision from a sibling with the same name.
func codeTaken(err error) bool {
	return mongo.IsDuplicateKeyError(err) && strings.Contains(err.Error(), "index: short_code")
}

// AssignCodes gives a short code to the locations created before locations had one, and returns their
// count. A code never changes once set: it is printed on labels.
func (s *Service) AssignCodes(ctx context.Context) (int, error) {
	missing := bson.E{Key: "short_code", Value: bson.D{{Key: "$exists", Value: false}}}
	ls, err := mongox.Find[Location](ctx, s.Store.Locations, bson.D{missing})
	if err != nil {
		return 0, unavailable(err)
	}
	n := 0
	for _, l := range ls {
		err := s.withCode(&l, func() error {
			res, err := s.Store.Locations.UpdateOne(ctx, append(mongox.ByID(l.ID), missing), bson.D{{Key: "$set",
				Value: bson.D{{Key: "short_code", Value: l.ShortCode}, {Key: "search_terms", Value: l.SearchTerms}}}})
			if err == nil {
				n += int(res.ModifiedCount)
			}
			return err
		})
		if err != nil {
			return n, unavailable(err)
		}
	}
	return n, nil
}
