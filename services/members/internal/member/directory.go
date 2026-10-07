package member

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

// MaxDirectoryIDs caps the number of IDs resolved by one directory request.
const MaxDirectoryIDs = 100

// Entry is the public directory card of a member: no private or contact field.
type Entry struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	AvatarKey   string `json:"avatar_key,omitempty"`
}

// DirectoryFilter narrows a directory listing to active (non-deleted, non-erased) members.
type DirectoryFilter struct {
	Query string
	IDs   []string
	Scope authzclient.Scope
}

func (f DirectoryFilter) bson() bson.D {
	d := Filter{Query: f.Query, Scope: f.Scope}.bson()
	d = append(d, bson.E{Key: "erased_at", Value: nil})
	if len(f.IDs) > 0 {
		// Wrapped in $and so the cursor condition on _id does not override it.
		d = append(d, bson.E{Key: "$and", Value: bson.A{bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: f.IDs}}}}}})
	}
	return d
}

// PublicDirectory returns up to limit directory entries after the given ID (ascending).
func (s *Service) PublicDirectory(ctx context.Context, f DirectoryFilter, after string, limit int) ([]Entry, error) {
	ms, err := store.Page[Member](ctx, s.Store.Members, f.bson(), after, limit)
	if err != nil {
		return nil, problem.Unavailable("member store unavailable").Wrap(err)
	}
	out := make([]Entry, 0, len(ms))
	for _, m := range ms {
		name := m.DisplayName
		if name == "" {
			name = m.FirstName + " " + m.LastName
		}
		out = append(out, Entry{ID: m.ID, DisplayName: name, AvatarKey: m.AvatarKey})
	}
	return out, nil
}
