package catalog

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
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
	ID        string `bson:"_id" json:"id"`
	Version   int64  `bson:"version" json:"version"`
	OwnerType string `bson:"owner_type" json:"owner_type"`
	OwnerID   string `bson:"owner_id" json:"owner_id"`
	FileID    string `bson:"file_id" json:"file_id"`
	Name      string `bson:"name" json:"name"`
	Role      string `bson:"role" json:"role"`
	Scope     string `bson:"scope" json:"scope"`
	Notes     string `bson:"notes" json:"notes"`
	// Values names the variants the asset shows, by some of their axis values; empty is the whole product.
	Values    map[string]string `bson:"values,omitempty" json:"values,omitempty"`
	CreatedBy string            `bson:"created_by" json:"created_by"`
	CreatedAt time.Time         `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time         `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time        `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

// AssetInput holds the editable fields of an asset (the file cannot change).
type AssetInput struct {
	FileID string `json:"file_id" binding:"max=26"`
	Name   string `json:"name" binding:"max=200"`
	Role   string `json:"role" binding:"max=16"`
	Scope  string `json:"scope" binding:"max=16"`
	Notes  string `json:"notes" binding:"max=2000"`
	// Values is kept by an update when nil.
	Values map[string]string `json:"values" binding:"max=3"`
}

// normalize cleans in for the product p and validates it.
func (in AssetInput) normalize(p Product, create bool) (AssetInput, error) {
	in.FileID, in.Name, in.Notes = strings.TrimSpace(in.FileID), strings.TrimSpace(in.Name), strings.TrimSpace(in.Notes)
	in.Scope = cmp.Or(in.Scope, ScopeOrder)
	f := map[string]string{}
	if create && !ids.Valid(in.FileID) {
		f["file_id"] = "format"
	}
	if in.Name == "" {
		f["name"] = "required"
	}
	if !slices.Contains(AssetRoles, in.Role) {
		f["role"] = "oneof"
	}
	if !slices.Contains(AssetScopes, in.Scope) {
		f["scope"] = "oneof"
	}
	if in.Values != nil {
		in.Values = cleanValues(in.Values)
		for k := range in.Values {
			if !slices.Contains(p.VariantAxes, k) {
				f["values."+k] = "not_an_axis"
			}
		}
		if len(in.Values) > 0 && !slices.ContainsFunc(p.Variants, func(v Variant) bool { return v.Matches(in.Values) }) {
			f["values"] = "not_found"
		}
	}
	return in, problem.Invalid(f)
}

// Matches reports whether v has all of values.
func (v Variant) Matches(values map[string]string) bool {
	for k, want := range values {
		if v.Values[k] != want {
			return false
		}
	}
	return true
}

// assetsOf selects the assets of a product.
func assetsOf(productID string) bson.D {
	return bson.D{{Key: "owner_type", Value: TypeProduct}, {Key: "owner_id", Value: productID}}
}

func (s *Service) putAsset(ctx context.Context, a Asset, action string) error {
	a.UpdatedAt = s.Clock.Now()
	return s.save(ctx, write{coll: s.Store.Assets, typ: TypeAsset, id: a.ID, version: a.Version, doc: a, action: action, product: a.OwnerID})
}

// CreateAsset attaches a file to a live product.
func (s *Service) CreateAsset(ctx context.Context, p Product, in AssetInput) (Asset, error) {
	in, err := in.normalize(p, true)
	if err != nil {
		return Asset{}, err
	}
	n, err := s.Store.Assets.CountDocuments(ctx, mongox.NotDeleted(assetsOf(p.ID)))
	switch {
	case err != nil:
		return Asset{}, store.Unavailable(err)
	case n >= MaxAssets:
		return Asset{}, problem.Conflict("too_many_assets", "a product holds at most 100 assets")
	}
	a := Asset{
		ID: ids.New(), Version: 1, OwnerType: TypeProduct, OwnerID: p.ID, FileID: in.FileID, Name: in.Name,
		Role: in.Role, Scope: in.Scope, Notes: in.Notes, Values: in.Values, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now(),
	}
	return a, s.putAsset(ctx, a, actionCreate)
}

// LoadAsset returns a live asset of the product p.
func (s *Service) LoadAsset(ctx context.Context, p Product, id string) (Asset, error) {
	a, err := load[Asset](ctx, s.Store.Assets, TypeAsset, id)
	if err == nil && (a.OwnerType != TypeProduct || a.OwnerID != p.ID) {
		err = notFound(TypeAsset)
	}
	return a, err
}

// UpdateAsset changes the name, role, scope, notes and variants of a, an asset of p.
func (s *Service) UpdateAsset(ctx context.Context, p Product, a Asset, in AssetInput) (Asset, error) {
	in, err := in.normalize(p, false)
	if err != nil {
		return a, err
	}
	a.Name, a.Role, a.Scope, a.Notes = in.Name, in.Role, in.Scope, in.Notes
	if in.Values != nil {
		a.Values = in.Values
	}
	a.Version++
	return a, s.putAsset(ctx, a, actionUpdate)
}

// DeleteAsset soft-deletes a (the file itself stays in the files service).
func (s *Service) DeleteAsset(ctx context.Context, a Asset) error {
	a.DeletedAt = new(s.Clock.Now())
	a.Version++
	return s.putAsset(ctx, a, actionDelete)
}

// ListAssets returns a page of the live assets of p.
func (s *Service) ListAssets(ctx context.Context, p Product, after string, limit int) ([]Asset, error) {
	return store.Page[Asset](ctx, s.Store.Assets, mongox.NotDeleted(assetsOf(p.ID)), after, limit)
}
