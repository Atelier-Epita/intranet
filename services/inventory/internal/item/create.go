package item

import (
	"context"
	"crypto/rand"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
)

// crockford is the Crockford base32 alphabet (no I, L, O, U: unambiguous on labels).
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// ShortCodePrefix starts every item short code.
const ShortCodePrefix = "A-"

// codeLen is the number of base32 symbols of a short code (40 random bits).
const codeLen = 8

// NewCode returns a random short code ("A-7K3QZ0MD").
func NewCode() string {
	var b [codeLen]byte
	_, _ = rand.Read(b[:])
	for i := range b {
		b[i] = crockford[b[i]%32]
	}
	return ShortCodePrefix + string(b[:])
}

// NormalizeCode canonicalises a scanned or typed short code ("a-7k3qz0md", "A7K3QZOMD" → "A-7K3QZ0MD").
func NormalizeCode(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	switch {
	case strings.HasPrefix(s, ShortCodePrefix):
		s = s[len(ShortCodePrefix):]
	case strings.HasPrefix(s, "A") && len(s) == codeLen+1:
		s = s[1:]
	}
	return ShortCodePrefix + strings.NewReplacer("O", "0", "I", "1", "L", "1").Replace(s)
}

// Prepare validates an input and builds the new item state without saving it (dry runs).
func (s *Service) Prepare(ctx context.Context, in Input) (Item, error) {
	if err := in.Validate(); err != nil {
		return Item{}, err
	}
	loc, err := s.location(ctx, in.SiteID, in.LocationID)
	if err != nil {
		return Item{}, err
	}
	now := s.now()
	it := Item{ID: eventstore.NewID(), Fields: in.Fields, Status: in.Status, LocationPath: loc.Path,
		CreatedAt: now, UpdatedAt: now}
	if it.Status == "" {
		it.Status = StatusAvailable
	}
	it.Name = strings.TrimSpace(it.Name)
	it.Tags = normTags(it.Tags)
	if it.Kind == KindConsumable {
		q := 0.0
		if in.Quantity != nil {
			q = *in.Quantity
		}
		it.Quantity = &q
		it.LowStock = it.LowStockThreshold != nil && q <= *it.LowStockThreshold
	}
	return it, nil
}

// Create validates and stores a new item.
func (s *Service) Create(ctx context.Context, in Input) (Item, error) {
	it, err := s.Prepare(ctx, in)
	if err != nil {
		return it, err
	}
	return s.Insert(ctx, it)
}

// Insert stores a prepared item with a fresh short code; a code collision (the only possible
// conflict on a new ID) is retried with another code.
func (s *Service) Insert(ctx context.Context, it Item) (Item, error) {
	err := retry(func() error {
		it.ShortCode = s.newCode()
		data := CreatedData{Fields: it.Fields, Status: it.Status, ShortCode: it.ShortCode, Quantity: it.Quantity}
		return s.save(ctx, &it, 0, "create", eventstore.Change{Type: EventCreated, Data: data})
	})
	return it, err
}

func (s *Service) newCode() string {
	if s.Codes != nil {
		return s.Codes()
	}
	return NewCode()
}
