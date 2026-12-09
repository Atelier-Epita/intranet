// Package item implements the item aggregate (tools, machines, consumables): commands, stock
// movements, custody and queries over the current-state documents.
package item

import (
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
)

// Kinds.
const (
	KindTool       = "tool"
	KindConsumable = "consumable"
	KindMachine    = "machine"
)

// Statuses.
const (
	StatusAvailable   = "available"
	StatusBorrowed    = "borrowed"
	StatusMaintenance = "in_maintenance"
	StatusBroken      = "out_of_service"
	StatusLost        = "lost"
)

var (
	// Kinds lists the item kinds.
	Kinds = []string{KindTool, KindConsumable, KindMachine}
	// Statuses lists the item statuses.
	Statuses = []string{StatusAvailable, StatusBorrowed, StatusMaintenance, StatusBroken, StatusLost}
	// Units lists the consumable units.
	Units = []string{"piece", "m", "g", "kg", "ml", "l", "sheet"}
)

// Purchase holds purchase information.
type Purchase struct {
	Price    *float64 `bson:"price,omitempty" json:"price,omitempty"`
	Date     string   `bson:"date,omitempty" json:"date,omitempty"`
	Supplier string   `bson:"supplier,omitempty" json:"supplier,omitempty"`
}

// Fields are the descriptive attributes of an item.
type Fields struct {
	Kind                    string            `bson:"kind" json:"kind"`
	Name                    string            `bson:"name" json:"name"`
	Description             string            `bson:"description,omitempty" json:"description,omitempty"`
	Category                string            `bson:"category,omitempty" json:"category,omitempty"`
	Brand                   string            `bson:"brand,omitempty" json:"brand,omitempty"`
	Model                   string            `bson:"model,omitempty" json:"model,omitempty"`
	Serial                  string            `bson:"serial,omitempty" json:"serial,omitempty"`
	SiteID                  string            `bson:"site_id" json:"site_id"`
	LocationID              string            `bson:"location_id,omitempty" json:"location_id,omitempty"`
	ProjectID               string            `bson:"project_id,omitempty" json:"project_id,omitempty"`
	RequiredTrainingTypeIDs []string          `bson:"required_training_type_ids" json:"required_training_type_ids"`
	Photos                  []string          `bson:"photos" json:"photos"`
	Tags                    []string          `bson:"tags" json:"tags"`
	Purchase                *Purchase         `bson:"purchase,omitempty" json:"purchase,omitempty"`
	CustomFields            map[string]string `bson:"custom_fields,omitempty" json:"custom_fields,omitempty"`
	Unit                    string            `bson:"unit,omitempty" json:"unit,omitempty"`
	LowStockThreshold       *float64          `bson:"low_stock_threshold,omitempty" json:"low_stock_threshold,omitempty"`
	UnitCost                *float64          `bson:"unit_cost,omitempty" json:"unit_cost,omitempty"`
}

// Custody tells which borrowing sheet holds the item.
type Custody struct {
	SheetID string    `bson:"sheet_id" json:"sheet_id"`
	Since   time.Time `bson:"since" json:"since"`
}

// Item is the current-state document and the API representation.
type Item struct {
	ID           string `bson:"_id" json:"id"`
	Version      int64  `bson:"version" json:"version"`
	Fields       `bson:",inline"`
	Status       string   `bson:"status" json:"status"`
	ShortCode    string   `bson:"short_code" json:"short_code"`
	LocationPath string   `bson:"location_path" json:"-"`
	Quantity     *float64 `bson:"quantity,omitempty" json:"quantity,omitempty"`
	// Reserved is the quantity held by open reservations (available = quantity − reserved).
	Reserved     *float64      `bson:"reserved,omitempty" json:"reserved,omitempty"`
	Reservations []Reservation `bson:"reservations,omitempty" json:"reservations,omitempty"`
	LowStock     bool          `bson:"low_stock,omitempty" json:"low_stock,omitempty"`
	Custody      *Custody      `bson:"custody,omitempty" json:"custody,omitempty"`
	UseCount     int64         `bson:"use_count" json:"use_count"`
	LastUsedAt   *time.Time    `bson:"last_used_at,omitempty" json:"last_used_at,omitempty"`
	SearchTerms  []string      `bson:"search_terms" json:"-"`
	CreatedAt    time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time     `bson:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time    `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
	PurgeAt      *time.Time    `bson:"purge_at,omitempty" json:"purge_at,omitempty"`
}

// Input describes an item to create.
type Input struct {
	Fields
	Status   string   `json:"status"`
	Quantity *float64 `json:"quantity"`
}

// Patch is a partial update of descriptive fields; nil fields are unchanged. Location, status
// and quantity change through dedicated commands.
type Patch struct {
	Name                    *string            `json:"name"`
	Description             *string            `json:"description"`
	Category                *string            `json:"category"`
	Brand                   *string            `json:"brand"`
	Model                   *string            `json:"model"`
	Serial                  *string            `json:"serial"`
	ProjectID               *string            `json:"project_id"`
	RequiredTrainingTypeIDs *[]string          `json:"required_training_type_ids"`
	Photos                  *[]string          `json:"photos"`
	Tags                    *[]string          `json:"tags"`
	Purchase                *Purchase          `json:"purchase"`
	CustomFields            *map[string]string `json:"custom_fields"`
	LowStockThreshold       *float64           `json:"low_stock_threshold"`
	ClearLowStockThreshold  bool               `json:"clear_low_stock_threshold"`
	UnitCost                *float64           `json:"unit_cost"`
	// Version, when set, must match the current version (optimistic concurrency).
	Version *int64 `json:"version"`
}

// ARN returns the resource identifier of an item.
func ARN(site, id string) arn.ARN { return arn.New("inventory", site, "item", id) }

// StockARN returns the stock resource of an item (inventory.stock.* permissions).
func StockARN(site, id string) arn.ARN { return arn.New("inventory", site, "stock", id) }

// LabelARN returns the label resource of an item (inventory.label.* permissions).
func LabelARN(site, id string) arn.ARN { return arn.New("inventory", site, "label", id) }

// Parents returns the authz parents of a site-scoped resource optionally owned by a project.
func Parents(site, project string) []arn.ARN {
	out := []arn.ARN{arn.New("settings", site, "site", site)}
	if project != "" {
		out = append(out, arn.New("projects", site, "project", project))
	}
	return out
}

// ARN returns the resource identifier of the item.
func (it Item) ARN() arn.ARN { return ARN(it.SiteID, it.ID) }

// Parents returns the authz parents of the item.
func (it Item) Parents() []arn.ARN { return Parents(it.SiteID, it.ProjectID) }

// IsConsumable reports whether the item tracks a stock.
func (it Item) IsConsumable() bool { return it.Kind == KindConsumable }
