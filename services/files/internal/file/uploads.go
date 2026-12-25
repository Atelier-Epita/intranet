package file

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// Uploads returns up to limit live files sent by a user after the given ID, ascending, whatever their
// owner: the caller must only show the user what they may know of them.
func (s *Service) Uploads(ctx context.Context, userID, after string, limit int) ([]File, error) {
	files, err := mongox.Page[File](ctx, s.Store.Files, mongox.NotDeleted(bson.D{{Key: "uploaded_by", Value: userID}}), after, limit)
	if err != nil {
		return nil, errDatabase.Wrap(err)
	}
	return files, nil
}
