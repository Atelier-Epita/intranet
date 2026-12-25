package cryptox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// RewrapInterval is how often the services run Rewrap.
const RewrapInterval = time.Hour

// unwrap decrypts a stored key with the KEK that wrapped it.
func (k *Keyring) unwrap(dk dataKey) ([]byte, error) {
	if r, ok := k.kek.(interface {
		UnwrapWith(id string, wrapped []byte) ([]byte, error)
	}); ok {
		return r.UnwrapWith(dk.KEKID, dk.Wrapped)
	}
	return k.kek.Unwrap(dk.Wrapped)
}

// Rewrap wraps with the active KEK every key wrapped by another one, and returns how many it changed.
// Once it succeeds, the former KEK is no longer needed. The sealed values do not change.
func (k *Keyring) Rewrap(ctx context.Context) (int, error) {
	cur, err := k.coll.Find(ctx, bson.D{{Key: "kek_id", Value: bson.D{{Key: "$ne", Value: k.kek.ID()}}}})
	if err != nil {
		return 0, fmt.Errorf("cryptox: rewrap: %w", err)
	}
	defer func() { _ = cur.Close(ctx) }()
	n := 0
	var errs []error
	for cur.Next(ctx) {
		var dk dataKey
		if err := cur.Decode(&dk); err != nil {
			return n, fmt.Errorf("cryptox: rewrap: %w", err)
		}
		changed, err := k.rewrap(ctx, dk)
		if err != nil {
			errs = append(errs, fmt.Errorf("cryptox: rewrap a key of KEK %s: %w", dk.KEKID, err))
			if len(errs) == 10 { // likely the same cause for all
				break
			}
		}
		if changed {
			n++
		}
	}
	return n, errors.Join(append(errs, cur.Err())...)
}

// rewrap changes one key, unless it was shredded or rewrapped meanwhile.
func (k *Keyring) rewrap(ctx context.Context, dk dataKey) (bool, error) {
	dek, err := k.unwrap(dk)
	if err != nil {
		return false, err
	}
	wrapped, err := k.kek.Wrap(dek)
	if err != nil {
		return false, err
	}
	res, err := k.coll.UpdateOne(ctx, append(mongox.ByID(dk.Subject), bson.E{Key: "kek_id", Value: dk.KEKID}),
		bson.D{{Key: "$set", Value: bson.D{{Key: "wrapped", Value: wrapped}, {Key: "kek_id", Value: k.kek.ID()}}}})
	return err == nil && res.ModifiedCount == 1, err
}
