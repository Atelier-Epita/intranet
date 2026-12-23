package production

import (
	"slices"
	"strconv"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Design scopes: which items of an order a design applies to.
const (
	ScopeOrder = "order" // every live unit of the order (a "global" design)
	ScopeLine  = "line"  // every live unit, or option, of one line
	ScopeItems = "items" // a selection
)

// DesignType is the resource type of designs (audit and ARN).
const DesignType = "design"

// Design attaches one asset (a design file of the catalogue or of files) to a set of items of a
// project. Several designs may coexist in a project; each one targets its own set.
type Design struct {
	ID        string     `bson:"_id" json:"id"`
	Version   int64      `bson:"version" json:"version"`
	OrderID   string     `bson:"order_id,omitempty" json:"order_id,omitempty"`
	SiteID    string     `bson:"site_id" json:"site_id"`
	ProjectID string     `bson:"project_id" json:"project_id"`
	AssetID   string     `bson:"asset_id" json:"asset_id"`
	Scope     string     `bson:"scope" json:"scope"`
	LineID    string     `bson:"line_id,omitempty" json:"line_id,omitempty"`
	ItemIDs   []string   `bson:"item_ids,omitempty" json:"item_ids,omitempty"`
	CreatedBy string     `bson:"created_by" json:"created_by"`
	CreatedAt time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"-"`
}

// Match reports whether the design applies to it.
func (d Design) Match(it Item) bool {
	if !it.Live() || it.ProjectID != d.ProjectID {
		return false
	}
	switch d.Scope {
	case ScopeOrder:
		return it.Kind == KindUnit
	case ScopeLine:
		return it.Kind != KindGroup && it.LineID == d.LineID
	}
	return slices.Contains(d.ItemIDs, it.ID)
}

// MapEntry binds an asset to the item with a code (CSV or file-name mapping).
type MapEntry struct {
	Code    string `json:"code" binding:"required,max=32"`
	AssetID string `json:"asset_id" binding:"required,len=26"`
}

// DesignInput attaches an asset with a scope, or several assets through a mapping.
type DesignInput struct {
	AssetID string   `json:"asset_id" binding:"omitempty,len=26"`
	Scope   string   `json:"scope" binding:"omitempty,oneof=order line items"`
	LineID  string   `json:"line_id" binding:"omitempty,len=26"`
	ItemIDs []string `json:"item_ids" binding:"max=5000,dive,len=26"`
	// Mapping attaches one asset to each item given by its code; it replaces AssetID and Scope.
	Mapping []MapEntry `json:"mapping" binding:"max=5000,dive"`
}

// DesignPatch changes the scope of a design: promote it to the whole order, or restrict it.
type DesignPatch struct {
	Scope   string   `json:"scope" binding:"required,oneof=order line items"`
	LineID  string   `json:"line_id" binding:"omitempty,len=26"`
	ItemIDs []string `json:"item_ids" binding:"max=5000,dive,len=26"`
}

// rescope sets the scope of d and its target; the line or the items not used by the scope are dropped.
func (d *Design) rescope(scope, line string, itemIDs []string) error {
	d.Scope, d.LineID, d.ItemIDs = scope, "", nil
	switch scope {
	case ScopeLine:
		if !ids.Valid(line) {
			return problem.Validation(map[string]string{"line_id": "required"})
		}
		d.LineID = line
	case ScopeItems:
		if len(itemIDs) == 0 {
			return problem.Validation(map[string]string{"item_ids": "required"})
		}
		d.ItemIDs = itemIDs
	}
	return nil
}

func mappedDesigns(base Design, items []Item, mapping []MapEntry) ([]Design, error) {
	byCode := map[string]Item{}
	for _, it := range items {
		byCode[it.Code] = it
	}
	order, groups := []string{}, map[string][]string{}
	for i, m := range mapping {
		it, ok := byCode[NormalizeCode(m.Code)]
		if !ok || !it.Live() {
			return nil, problem.Validation(map[string]string{"mapping[" + strconv.Itoa(i) + "].code": "unknown"})
		}
		if _, seen := groups[m.AssetID]; !seen {
			order = append(order, m.AssetID)
		}
		if !slices.Contains(groups[m.AssetID], it.ID) {
			groups[m.AssetID] = append(groups[m.AssetID], it.ID)
		}
	}
	out := make([]Design, 0, len(order))
	for _, a := range order {
		d := base
		d.AssetID, d.Scope, d.ItemIDs = a, ScopeItems, groups[a]
		out = append(out, d)
	}
	return out, nil
}
