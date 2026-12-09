package catalog

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Asset roles.
const (
	RoleDesign    = "design"
	RoleQuoteText = "quote_text"
	RoleReference = "reference"
	RoleOther     = "other"
)

// Asset scopes: shared by every unit of an order, by the units of a line, or individual.
const (
	ScopeOrder = "order"
	ScopeLine  = "line"
	ScopeUnit  = "unit"
)

// AssetRoles and AssetScopes list the accepted values.
var (
	AssetRoles  = []string{RoleDesign, RoleQuoteText, RoleReference, RoleOther}
	AssetScopes = []string{ScopeOrder, ScopeLine, ScopeUnit}
)

// MaxAssets bounds the assets of one owner.
const MaxAssets = 100

// Asset links a file stored by the files service (3D model, embroidery design, image, vector)
// to a catalogue product. Scope is the default scope the asset gets when the product is ordered.
type Asset struct {
	ID        string     `bson:"_id" json:"id"`
	Version   int64      `bson:"version" json:"version"`
	OwnerType string     `bson:"owner_type" json:"owner_type"`
	OwnerID   string     `bson:"owner_id" json:"owner_id"`
	FileID    string     `bson:"file_id" json:"file_id"`
	Name      string     `bson:"name" json:"name"`
	Role      string     `bson:"role" json:"role"`
	Scope     string     `bson:"scope" json:"scope"`
	Notes     string     `bson:"notes" json:"notes"`
	CreatedBy string     `bson:"created_by" json:"created_by"`
	CreatedAt time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

// AssetInput holds the editable fields of an asset (the file cannot change).
type AssetInput struct {
	FileID string `json:"file_id" binding:"max=26"`
	Name   string `json:"name" binding:"max=200"`
	Role   string `json:"role" binding:"max=16"`
	Scope  string `json:"scope" binding:"max=16"`
	Notes  string `json:"notes" binding:"max=2000"`
}

func (in AssetInput) normalize(create bool) (AssetInput, error) {
	in.FileID, in.Name, in.Notes = strings.TrimSpace(in.FileID), strings.TrimSpace(in.Name), strings.TrimSpace(in.Notes)
	if in.Scope == "" {
		in.Scope = ScopeOrder
	}
	f := map[string]string{}
	if create && !ids.Valid(in.FileID) {
		f["file_id"] = "format"
	}
	if in.Name == "" || len([]rune(in.Name)) > MaxName {
		f["name"] = "required"
	}
	if !slices.Contains(AssetRoles, in.Role) {
		f["role"] = "oneof"
	}
	if !slices.Contains(AssetScopes, in.Scope) {
		f["scope"] = "oneof"
	}
	if len([]rune(in.Notes)) > 2000 {
		f["notes"] = "max"
	}
	if len(f) > 0 {
		return in, problem.Validation(f)
	}
	return in, nil
}

func ownerFilter(typ, id string) bson.D {
	return bson.D{{Key: "owner_type", Value: typ}, {Key: "owner_id", Value: id}}
}

func (s *Service) putAsset(ctx context.Context, a Asset, action string) error {
	a.UpdatedAt = s.now()
	return s.save(ctx, write{coll: s.Store.Assets, typ: TypeAsset, id: a.ID, version: a.Version, doc: a, action: action,
		refs: map[string]string{a.OwnerType: ARN(a.OwnerType, a.OwnerID).String()}})
}

// CreateAsset attaches a file to a live product.
func (s *Service) CreateAsset(ctx context.Context, p Product, in AssetInput) (Asset, error) {
	in, err := in.normalize(true)
	if err != nil {
		return Asset{}, err
	}
	f := mongoLive(ownerFilter(TypeProduct, p.ID))
	n, err := s.Store.Assets.CountDocuments(ctx, f)
	switch {
	case err != nil:
		return Asset{}, unavailable(err)
	case n >= MaxAssets:
		return Asset{}, problem.Conflict("too_many_assets", "a product holds at most 100 assets")
	}
	now := s.now()
	a := Asset{
		ID: ids.New(), Version: 1, OwnerType: TypeProduct, OwnerID: p.ID, FileID: in.FileID, Name: in.Name,
		Role: in.Role, Scope: in.Scope, Notes: in.Notes, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now,
	}
	return a, s.putAsset(ctx, a, actionCreate)
}

// LoadAsset returns a live asset of the product p.
func (s *Service) LoadAsset(ctx context.Context, p Product, id string) (Asset, error) {
	a, err := load[Asset](ctx, s.Store.Assets, TypeAsset, id, false)
	if err == nil && (a.OwnerType != TypeProduct || a.OwnerID != p.ID) {
		err = notFound(TypeAsset)
	}
	return a, err
}

// UpdateAsset changes the name, role, scope and notes of a.
func (s *Service) UpdateAsset(ctx context.Context, a Asset, in AssetInput) (Asset, error) {
	in, err := in.normalize(false)
	if err != nil {
		return a, err
	}
	a.Name, a.Role, a.Scope, a.Notes = in.Name, in.Role, in.Scope, in.Notes
	a.Version++
	return a, s.putAsset(ctx, a, actionUpdate)
}

// DeleteAsset soft-deletes a (the file itself stays in the files service).
func (s *Service) DeleteAsset(ctx context.Context, a Asset) error {
	now := s.now()
	a.DeletedAt = &now
	a.Version++
	return s.putAsset(ctx, a, actionDelete)
}

// ListAssets returns a page of the live assets of p.
func (s *Service) ListAssets(ctx context.Context, p Product, after string, limit int) ([]Asset, error) {
	as, err := store.Page[Asset](ctx, s.Store.Assets, mongoLive(ownerFilter(TypeProduct, p.ID)), after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return as, nil
}

func mongoLive(f bson.D) bson.D { return append(f, bson.E{Key: "deleted_at", Value: nil}) }
