package testenv

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
)

// Keys is a fake authz device key issuer.
type Keys struct {
	n    int
	keys map[string]string // key ID -> device ID (active keys)
	// Err fails every call; RotateErr fails Rotate only.
	Err, RotateErr error
}

// NewKeys returns an empty fake.
func NewKeys() *Keys { return &Keys{keys: map[string]string{}} }

// Create implements device.Keys.
func (k *Keys) Create(_ context.Context, deviceID, _ string) (clients.Key, error) {
	if k.Err != nil {
		return clients.Key{}, k.Err
	}
	k.n++
	id := fmt.Sprintf("KEY%023d", k.n)
	k.keys[id] = deviceID
	return clients.Key{ID: id, Prefix: fmt.Sprintf("p%07d", k.n), Secret: fmt.Sprintf("atl_p%07d_secret", k.n)}, nil
}

// Rotate implements device.Keys.
func (k *Keys) Rotate(_ context.Context, deviceID, keyID string) (clients.Key, error) {
	switch {
	case k.Err != nil:
		return clients.Key{}, k.Err
	case k.RotateErr != nil:
		return clients.Key{}, k.RotateErr
	case k.keys[keyID] != deviceID:
		return clients.Key{}, svcclient.ErrNotFound
	}
	k.n++
	return clients.Key{ID: keyID, Prefix: fmt.Sprintf("p%07d", k.n), Secret: fmt.Sprintf("atl_p%07d_secret", k.n)}, nil
}

// RevokeAll implements device.Keys.
func (k *Keys) RevokeAll(_ context.Context, deviceID string) error {
	if k.Err != nil {
		return k.Err
	}
	maps.DeleteFunc(k.keys, func(_, d string) bool { return d == deviceID })
	return nil
}

// Active returns the number of active keys of a device, or of all with "".
func (k *Keys) Active(deviceID string) int {
	n := 0
	for _, d := range k.keys {
		if d == deviceID || deviceID == "" {
			n++
		}
	}
	return n
}

// Move is a recorded stock movement.
type Move struct {
	ItemID   string
	Movement clients.Movement
	// Token is the caller token, empty for the service.
	Token string
}

// Inventory is a fake inventory.
type Inventory struct {
	Items map[string]clients.Item
	Moves []Move
	// MoveErr, ItemErr and HasErr fail Move, Item and HasMovement.
	MoveErr, ItemErr, HasErr error
	// During, when set, is called once within the next Item or Move call, to run a concurrent action.
	During func()
}

// NewInventory returns an empty fake.
func NewInventory() *Inventory { return &Inventory{Items: map[string]clients.Item{}} }

// Add stores an item, of the site paris by default.
func (i *Inventory) Add(it clients.Item) {
	if it.SiteID == "" {
		it.SiteID = "paris"
	}
	i.Items[it.ID] = it
}

func (i *Inventory) concurrent() {
	if fn := i.During; fn != nil {
		i.During = nil
		fn()
	}
}

// Item implements stock.Inventory.
func (i *Inventory) Item(_ context.Context, id string) (clients.Item, error) {
	i.concurrent()
	if i.ItemErr != nil {
		return clients.Item{}, i.ItemErr
	}
	it, ok := i.Items[id]
	if !ok {
		return it, svcclient.ErrNotFound
	}
	return it, nil
}

// Move implements stock.Inventory.
func (i *Inventory) Move(ctx context.Context, itemID string, m clients.Movement) error {
	i.concurrent()
	if i.MoveErr != nil {
		return i.MoveErr
	}
	i.Moves = append(i.Moves, Move{ItemID: itemID, Movement: m, Token: principal.TokenFromContext(ctx)})
	return nil
}

// HasMovement implements stock.Inventory.
func (i *Inventory) HasMovement(_ context.Context, itemID, ref string) (bool, error) {
	if i.HasErr != nil {
		return false, i.HasErr
	}
	return slices.ContainsFunc(i.Moves, func(m Move) bool { return m.ItemID == itemID && m.Movement.Reference == ref }), nil
}

// LabelSVG implements api.Labels.
func (i *Inventory) LabelSVG(_ context.Context, itemID, template string) ([]byte, error) {
	if _, err := i.Item(context.Background(), itemID); err != nil {
		return nil, err
	}
	return []byte("<svg data-template=\"" + template + "\">" + itemID + "</svg>"), nil
}
