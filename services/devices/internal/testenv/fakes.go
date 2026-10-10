package testenv

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
)

// Keys is a fake authz device key issuer.
type Keys struct {
	mu   sync.Mutex
	n    int
	keys map[string]string // key ID -> device ID (active keys)
	// Err fails every call; RotateErr fails Rotate only.
	Err, RotateErr error
}

// NewKeys returns an empty fake.
func NewKeys() *Keys { return &Keys{keys: map[string]string{}} }

// Create implements device.Keys.
func (k *Keys) Create(_ context.Context, deviceID, _ string) (clients.Key, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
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
	k.mu.Lock()
	defer k.mu.Unlock()
	switch {
	case k.Err != nil:
		return clients.Key{}, k.Err
	case k.RotateErr != nil:
		return clients.Key{}, k.RotateErr
	case k.keys[keyID] != deviceID:
		return clients.Key{}, clients.ErrNotFound
	}
	k.n++
	return clients.Key{ID: keyID, Prefix: fmt.Sprintf("p%07d", k.n), Secret: fmt.Sprintf("atl_p%07d_secret", k.n)}, nil
}

// RevokeAll implements device.Keys.
func (k *Keys) RevokeAll(_ context.Context, deviceID string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.Err != nil {
		return k.Err
	}
	for id, d := range k.keys {
		if d == deviceID {
			delete(k.keys, id)
		}
	}
	return nil
}

// Active returns the number of active keys of a device.
func (k *Keys) Active(deviceID string) int {
	k.mu.Lock()
	defer k.mu.Unlock()
	n := 0
	for _, d := range k.keys {
		if d == deviceID {
			n++
		}
	}
	return n
}

// Move is a recorded stock movement.
type Move struct {
	ItemID    string
	Movement  clients.Movement
	AsService bool
	Token     string
}

// Inventory is a fake inventory.
type Inventory struct {
	mu    sync.Mutex
	Items map[string]clients.Item
	Moves []Move
	// MoveErr fails the next movements (then cleared when Once); ItemErr fails Item.
	MoveErr, ItemErr, HasErr error
	Once                     bool
}

// NewInventory returns an empty fake.
func NewInventory() *Inventory { return &Inventory{Items: map[string]clients.Item{}} }

// Add stores an item.
func (i *Inventory) Add(it clients.Item) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.Items[it.ID] = it
}

// Item implements stock.Inventory.
func (i *Inventory) Item(_ context.Context, id string) (clients.Item, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.ItemErr != nil {
		return clients.Item{}, i.ItemErr
	}
	it, ok := i.Items[id]
	if !ok {
		return it, clients.ErrNotFound
	}
	return it, nil
}

// Move implements stock.Inventory.
func (i *Inventory) Move(ctx context.Context, itemID string, m clients.Movement, asService bool) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.MoveErr; err != nil {
		if i.Once {
			i.MoveErr = nil
		}
		return err
	}
	i.Moves = append(i.Moves, Move{ItemID: itemID, Movement: m, AsService: asService, Token: principal.TokenFromContext(ctx)})
	return nil
}

// HasMovement implements stock.Inventory.
func (i *Inventory) HasMovement(_ context.Context, itemID, ref string) (bool, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.HasErr != nil {
		return false, i.HasErr
	}
	return slices.ContainsFunc(i.Moves, func(m Move) bool { return m.ItemID == itemID && m.Movement.Reference == ref }), nil
}

// LabelSVG implements api.Labels.
func (i *Inventory) LabelSVG(_ context.Context, itemID, template string) ([]byte, error) {
	if _, ok := i.Items[itemID]; !ok {
		return nil, clients.ErrNotFound
	}
	return []byte("<svg data-template=\"" + template + "\">" + itemID + "</svg>"), nil
}

// Moved returns the recorded movements.
func (i *Inventory) Moved() []Move {
	i.mu.Lock()
	defer i.mu.Unlock()
	return append([]Move{}, i.Moves...)
}

// Authz is a fake authorizer granting scopes per user and permission.
type Authz struct {
	mu     sync.Mutex
	grants map[string]map[string]authzclient.Scope
	// Fail makes every call fail with a dependency error.
	Fail bool
	// Checks records "permission target" of every check.
	Checks []string
}

// NewAuthz returns a fake with no grants.
func NewAuthz() *Authz { return &Authz{grants: map[string]map[string]authzclient.Scope{}} }

// Grant gives perm on scope to user ("*" for everyone).
func (a *Authz) Grant(user, perm string, scope authzclient.Scope) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.grants[user] == nil {
		a.grants[user] = map[string]authzclient.Scope{}
	}
	a.grants[user][perm] = scope
}

func (a *Authz) scope(ctx context.Context, perm string) (authzclient.Scope, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	id := principal.FromContext(ctx).ID
	if s, ok := a.grants[id][perm]; ok {
		return s, true
	}
	s, ok := a.grants["*"][perm]
	return s, ok
}

// Check implements api.Authorizer: sites match the target site, IDs the target leaf or the
// project parent.
func (a *Authz) Check(ctx context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	a.mu.Lock()
	a.Checks = append(a.Checks, perm+" "+target.String())
	a.mu.Unlock()
	switch {
	case a.Fail:
		return problem.Unavailable("authorization service unavailable")
	case !principal.FromContext(ctx).Authenticated():
		return problem.Unauthorized("authentication required")
	}
	s, ok := a.scope(ctx, perm)
	if ok && (s.All || slices.Contains(s.Sites, target.Site) || slices.Contains(s.IDs, target.Leaf().ID)) {
		return nil
	}
	for _, p := range parents {
		if ok && p.Service == "projects" && slices.Contains(s.Projects, p.Leaf().ID) {
			return nil
		}
	}
	return problem.Forbidden("permission denied")
}

// Lookup implements api.Authorizer.
func (a *Authz) Lookup(ctx context.Context, perm string) (authzclient.Scope, error) {
	if a.Fail {
		return authzclient.Scope{}, problem.Unavailable("authorization service unavailable")
	}
	s, _ := a.scope(ctx, perm)
	return s, nil
}
