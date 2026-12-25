// Package apikeys implements API key commands and authentication.
package apikeys

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/tuples"
)

// ErrInvalid is returned for unknown, suspended, revoked or expired keys.
var ErrInvalid = errors.New("apikeys: invalid key")

// DeviceIssuer is the only service principal allowed to manage device keys.
const DeviceIssuer = "devices"

// DeviceIssuerOnly reports whether the principal in ctx may manage device keys.
func DeviceIssuerOnly(ctx context.Context) bool {
	p := principal.FromContext(ctx)
	return p.Kind == principal.KindService && p.ID == DeviceIssuer
}

// Service runs API key commands.
type Service struct {
	st     *store.Store
	sync   *tuples.Syncer
	roles  *roles.Service
	pepper []byte
	now    clock.Func
}

// New returns an API key service; pepper is mixed into every key hash.
func New(st *store.Store, sync *tuples.Syncer, r *roles.Service, pepper string) *Service {
	return &Service{st: st, sync: sync, roles: r, pepper: []byte(pepper)}
}

// Input holds the fields of a new key.
type Input struct {
	Name         string        `json:"name" binding:"required,min=1,max=100"`
	Grants       []model.Grant `json:"grants" binding:"max=500,dive"`
	AllowedCIDRs []string      `json:"allowed_cidrs" binding:"max=50"`
	ExpiresAt    *time.Time    `json:"expires_at"`
}

// keyData is the payload of API key events (never the hash). KeyID duplicates ID for the
// gateway cache invalidation contract; the event subject is the key ID too.
type keyData struct {
	ID           string              `bson:"id" json:"id"`
	KeyID        string              `bson:"key_id" json:"key_id"`
	Prefix       string              `bson:"prefix" json:"prefix"`
	OwnerKind    principal.OwnerKind `bson:"owner_kind" json:"owner_kind"`
	OwnerID      string              `bson:"owner_id" json:"owner_id"`
	Grants       []model.Grant       `bson:"grants" json:"grants"`
	AllowedCIDRs []string            `bson:"allowed_cidrs" json:"allowed_cidrs"`
	ExpiresAt    *time.Time          `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
}

func (s *Service) record(ctx context.Context, action, keyID string, owner principal.OwnerKind, ownerID string) audit.Record {
	return s.st.Record(ctx, "authz.apikey."+action, model.APIKeyARN(keyID).String()).
		WithRef("owner_kind", string(owner)).WithRef("owner_id", ownerID)
}

func (s *Service) save(ctx context.Context, k *model.APIKey, event, action string) error {
	v, err := s.st.Events.Save(ctx, eventstore.Commit{
		AggregateType: "apikey", AggregateID: k.ID, ExpectedVersion: k.Version,
		Changes: []eventstore.Change{{Type: "authz.apikey." + event, Data: keyData{
			ID: k.ID, KeyID: k.ID, Prefix: k.Prefix, OwnerKind: k.OwnerKind, OwnerID: k.OwnerID, Grants: k.Grants,
			AllowedCIDRs: k.AllowedCIDRs, ExpiresAt: k.ExpiresAt,
		}}},
		State: *k, StateColl: s.st.Keys,
		Audit: []audit.Record{s.record(ctx, action, k.ID, k.OwnerKind, k.OwnerID)},
	})
	switch {
	case errors.Is(err, eventstore.ErrConcurrency):
		return problem.Conflict("concurrent_modification", "the key changed, retry")
	case err != nil:
		return problem.Internal(err)
	}
	k.Version = v
	return nil
}

func (s *Service) validate(owner principal.OwnerKind, ownerID string, in *Input) error {
	in.Name = strings.TrimSpace(in.Name)
	fields := map[string]string{}
	if in.Name == "" {
		fields["name"] = "required"
	}
	if !roles.ValidID(ownerID) || (owner != principal.OwnerUser && owner != principal.OwnerProject && owner != principal.OwnerDevice) {
		fields["owner"] = "invalid"
	}
	// Device keys hold no grant: the devices service authorizes agent calls by key owner.
	if owner == principal.OwnerDevice && len(in.Grants) > 0 {
		fields["grants"] = "not_allowed"
	}
	for i, c := range in.AllowedCIDRs {
		p, err := netip.ParsePrefix(strings.TrimSpace(c))
		if err != nil {
			fields["allowed_cidrs"] = "invalid_cidr"
			break
		}
		in.AllowedCIDRs[i] = p.Masked().String()
	}
	if in.ExpiresAt != nil && !in.ExpiresAt.After(s.now.Now()) {
		fields["expires_at"] = "past"
	}
	if err := problem.Invalid(fields); err != nil {
		return err
	}
	project := ""
	if owner == principal.OwnerProject {
		project = ownerID
	}
	return roles.ValidateGrants(in.Grants, project)
}

// Create creates a key and returns it with the raw secret, shown only once.
func (s *Service) Create(ctx context.Context, owner principal.OwnerKind, ownerID string, in Input) (model.APIKey, string, error) {
	if owner == principal.OwnerDevice && !DeviceIssuerOnly(ctx) {
		return model.APIKey{}, "", problem.Forbidden("device keys are issued by the devices service only")
	}
	if err := s.validate(owner, ownerID, &in); err != nil {
		return model.APIKey{}, "", err
	}
	prefix, raw := generate()
	k := model.APIKey{
		ID: eventstore.NewID(), Prefix: prefix, Hash: hash(s.pepper, raw), OwnerKind: owner, OwnerID: ownerID,
		Name: in.Name, Grants: in.Grants, AllowedCIDRs: in.AllowedCIDRs, ExpiresAt: in.ExpiresAt, CreatedAt: s.now.Now(),
	}
	if k.Grants == nil {
		k.Grants = []model.Grant{}
	}
	if k.AllowedCIDRs == nil {
		k.AllowedCIDRs = []string{}
	}
	if err := s.save(ctx, &k, "created", "create"); err != nil {
		return model.APIKey{}, "", err
	}
	s.sync.Apply(ctx, schema.KeyTuples(k), nil)
	return k, raw, nil
}

// Get returns a key.
func (s *Service) Get(ctx context.Context, id string) (model.APIKey, error) {
	k, found, err := s.st.Key(ctx, id)
	switch {
	case err != nil:
		return k, problem.Internal(err)
	case !found:
		return k, problem.NotFound("api_key_not_found", "API key not found")
	}
	return k, nil
}

// Rotate replaces the secret of an active key and returns the new raw key.
func (s *Service) Rotate(ctx context.Context, id string) (model.APIKey, string, error) {
	k, err := s.Get(ctx, id)
	if err != nil {
		return k, "", err
	}
	if !k.Usable(s.now.Now()) {
		return k, "", problem.Conflict("api_key_inactive", "revoked or expired keys cannot be rotated")
	}
	prefix, raw := generate()
	k.Prefix, k.Hash = prefix, hash(s.pepper, raw)
	if err := s.save(ctx, &k, "rotated", "rotate"); err != nil {
		return k, "", err
	}
	return k, raw, nil
}

// Revoke revokes a key, its grants and its role assignments. Revoking twice is a no-op.
func (s *Service) Revoke(ctx context.Context, id string) error {
	k, err := s.Get(ctx, id)
	if err != nil || k.RevokedAt != nil {
		return err
	}
	if err := s.roles.RemoveSubject(ctx, model.SubjectAPIKey, k.ID); err != nil {
		return problem.Internal(err)
	}
	now := s.now.Now()
	k.RevokedAt = &now
	if err := s.save(ctx, &k, "revoked", "revoke"); err != nil {
		return err
	}
	s.sync.Apply(ctx, nil, schema.KeyTuples(k))
	return nil
}

// RevokeOwner revokes every active key of an owner.
func (s *Service) RevokeOwner(ctx context.Context, owner principal.OwnerKind, ownerID string) error {
	keys, err := s.st.FindKeys(ctx, store.KeyFilter{OwnerKind: owner, OwnerID: ownerID, Active: true})
	if err != nil {
		return err
	}
	for _, k := range keys {
		if err := s.Revoke(ctx, k.ID); err != nil {
			return err
		}
	}
	return nil
}

// SuspendUser disables the personal keys of a soft-deleted member until ResumeUser.
func (s *Service) SuspendUser(ctx context.Context, userID string) error {
	return s.setUser(ctx, userID, "suspend", "suspended", func(ctx context.Context) error {
		return s.st.SuspendUser(ctx, userID, s.now.Now())
	})
}

// ResumeUser enables the personal keys of a restored member again.
func (s *Service) ResumeUser(ctx context.Context, userID string) error {
	return s.setUser(ctx, userID, "resume", "resumed", func(ctx context.Context) error { return s.st.ResumeUser(ctx, userID) })
}

// setUser runs change and publishes an event for each active key of the user: the gateway caches keys.
func (s *Service) setUser(ctx context.Context, userID, action, event string, change func(context.Context) error) error {
	return s.st.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		fx := docstore.Effects{Audit: []audit.Record{s.record(ctx, action, arn.Wildcard, principal.OwnerUser, userID)}}
		if err := change(ctx); err != nil {
			return fx, err
		}
		keys, err := s.st.FindKeys(ctx, store.KeyFilter{OwnerKind: principal.OwnerUser, OwnerID: userID, Active: true})
		for _, k := range keys {
			fx.Events = append(fx.Events, docstore.Event{Type: "authz.apikey." + event, Subject: k.ID, Data: map[string]string{
				"key_id": k.ID, "owner_kind": string(k.OwnerKind), "owner_id": k.OwnerID,
			}})
		}
		return fx, err
	})
}

// List returns a page of keys.
func (s *Service) List(ctx context.Context, f store.KeyFilter, after string, limit int) ([]model.APIKey, error) {
	ks, err := s.st.ListKeys(ctx, f, after, limit)
	if err != nil {
		return nil, problem.Unavailable("key store unavailable").Wrap(err)
	}
	return ks, nil
}

// Authenticate validates a raw key and records its use.
func (s *Service) Authenticate(ctx context.Context, raw string) (model.APIKey, error) {
	prefix, ok := parse(raw)
	if !ok {
		return model.APIKey{}, ErrInvalid
	}
	k, found, err := s.st.KeyByPrefix(ctx, prefix)
	if err != nil {
		return model.APIKey{}, err
	}
	if !found || !equal(k.Hash, hash(s.pepper, raw)) || !k.Usable(s.now.Now()) {
		return model.APIKey{}, ErrInvalid
	}
	if err := s.st.TouchKey(ctx, k.ID, s.now.Now()); err != nil {
		return model.APIKey{}, err
	}
	return k, nil
}
