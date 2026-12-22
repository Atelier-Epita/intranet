package item

import (
	"cmp"
	"context"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/shortcode"
)

// NewCode returns a random short code ("A-7K3QZ0MD").
func NewCode() string { return shortcode.New(shortcode.Item) }

// NormalizeCode canonicalises a scanned or typed short code ("a-7k3qz0md", "A7K3QZOMD" → "A-7K3QZ0MD").
func NormalizeCode(s string) string { return shortcode.Normalize(shortcode.Item, s) }

// Prepare validates an input and builds the new item state without saving it (dry runs).
func (s *Service) Prepare(ctx context.Context, in Input) (Item, error) {
	if err := in.Validate(); err != nil {
		return Item{}, err
	}
	loc, err := s.location(ctx, in.SiteID, in.LocationID)
	if err != nil {
		return Item{}, err
	}
	now := s.Clock.Now()
	it := Item{ID: eventstore.NewID(), Fields: in.Fields, Status: cmp.Or(in.Status, StatusAvailable), LocationPath: loc.Path,
		CreatedAt: now, UpdatedAt: now}
	it.Name = strings.TrimSpace(it.Name)
	it.Tags = normTags(it.Tags)
	if it.IsConsumable() {
		q := 0.0
		if in.Quantity != nil {
			q = *in.Quantity
		}
		it.setQuantity(q)
	}
	return it, nil
}

// Insert stores a prepared item with a fresh short code; a code collision (the only possible
// conflict on a new ID) is retried with another code.
func (s *Service) Insert(ctx context.Context, it Item) (Item, error) {
	code := s.Codes
	if code == nil {
		code = NewCode
	}
	return retry(func() (Item, error) {
		it.ShortCode = code()
		data := CreatedData{Fields: it.Fields, Status: it.Status, ShortCode: it.ShortCode, Quantity: it.Quantity}
		err := s.save(ctx, &it, "create", eventstore.Change{Type: EventCreated, Data: data})
		return it, err
	})
}
