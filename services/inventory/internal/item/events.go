package item

import "time"

// Event types published on inventory.item.v1 and inventory.stock.v1.
const (
	EventCreated       = "inventory.item.created"
	EventUpdated       = "inventory.item.updated"
	EventMoved         = "inventory.item.moved"
	EventStatusChanged = "inventory.item.status_changed"
	EventDeleted       = "inventory.item.deleted"
	EventRestored      = "inventory.item.restored"
	EventPurged        = "inventory.item.purged"
	EventStockMoved    = "inventory.stock.moved"
	EventStockLow      = "inventory.stock.low"
	EventStockReserved = "inventory.stock.reserved"
	EventStockReleased = "inventory.stock.released"
	EventLabelPrint    = "inventory.label.print_requested"
)

// CreatedData is the payload of inventory.item.created.
type CreatedData struct {
	Fields    `bson:",inline"`
	Status    string   `bson:"status" json:"status"`
	ShortCode string   `bson:"short_code" json:"short_code"`
	Quantity  *float64 `bson:"quantity,omitempty" json:"quantity,omitempty"`
}

// UpdatedData is the payload of inventory.item.updated: the changed field names and the new values.
type UpdatedData struct {
	Changed []string `bson:"changed" json:"changed"`
	Fields  `bson:",inline"`
}

// MovedData is the payload of inventory.item.moved.
type MovedData struct {
	FromSite     string `bson:"from_site" json:"from_site"`
	FromLocation string `bson:"from_location,omitempty" json:"from_location,omitempty"`
	ToSite       string `bson:"to_site" json:"to_site"`
	ToLocation   string `bson:"to_location,omitempty" json:"to_location,omitempty"`
}

// StatusChangedData is the payload of inventory.item.status_changed.
type StatusChangedData struct {
	From    string `bson:"from" json:"from"`
	To      string `bson:"to" json:"to"`
	Reason  string `bson:"reason,omitempty" json:"reason,omitempty"`
	SheetID string `bson:"sheet_id,omitempty" json:"sheet_id,omitempty"`
}

// DeletedData is the payload of inventory.item.deleted.
type DeletedData struct {
	PurgeAt time.Time `bson:"purge_at" json:"purge_at"`
}

// RestoredData is the payload of inventory.item.restored.
type RestoredData struct{}

// PurgedData is the payload of inventory.item.purged (the item and its stream are gone).
type PurgedData struct {
	ItemID string `json:"item_id"`
	SiteID string `json:"site_id"`
	ARN    string `json:"arn"`
	Forced bool   `json:"forced"`
}

// StockMovedData is the payload of inventory.stock.moved.
type StockMovedData struct {
	ItemID    string   `bson:"item_id" json:"item_id"`
	SiteID    string   `bson:"site_id" json:"site_id"`
	Type      string   `bson:"type" json:"type"`
	Quantity  float64  `bson:"quantity" json:"quantity"`
	Delta     float64  `bson:"delta" json:"delta"`
	Balance   float64  `bson:"balance" json:"balance"`
	Unit      string   `bson:"unit" json:"unit"`
	UnitCost  *float64 `bson:"unit_cost,omitempty" json:"unit_cost,omitempty"`
	ProjectID string   `bson:"project_id,omitempty" json:"project_id,omitempty"`
	Reference string   `bson:"reference,omitempty" json:"reference,omitempty"`
	Reason    string   `bson:"reason,omitempty" json:"reason,omitempty"`
}

// StockLowData is the payload of inventory.stock.low (emitted once per downward crossing).
type StockLowData struct {
	ItemID    string  `bson:"item_id" json:"item_id"`
	SiteID    string  `bson:"site_id" json:"site_id"`
	Quantity  float64 `bson:"quantity" json:"quantity"`
	Threshold float64 `bson:"threshold" json:"threshold"`
	Unit      string  `bson:"unit" json:"unit"`
}

// SourceLocation is the LabelPrintData.Source of location labels.
const SourceLocation = "location"

// LabelPrintData is the payload of inventory.label.print_requested. ItemID is the ID of the labelled
// resource: an item, or a location when Source says so.
type LabelPrintData struct {
	Template  string `json:"template"`
	ItemID    string `json:"item_id"`
	SiteID    string `json:"site_id"`
	ShortCode string `json:"short_code"`
	QRURL     string `json:"qr_url"`
	Copies    int    `json:"copies"`
	PrinterID string `json:"printer_id,omitempty"`
	Source    string `json:"source,omitempty"`
}

// StockReservedData is the payload of inventory.stock.reserved: a reservation was set or changed.
type StockReservedData struct {
	ItemID    string  `bson:"item_id" json:"item_id"`
	SiteID    string  `bson:"site_id" json:"site_id"`
	Key       string  `bson:"key" json:"key"`
	Requested float64 `bson:"requested" json:"requested"`
	Held      float64 `bson:"held" json:"held"`
	Reserved  float64 `bson:"reserved" json:"reserved"`
	Unit      string  `bson:"unit" json:"unit"`
}

// StockReleasedData is the payload of inventory.stock.released: a reservation ended without a
// movement (a consumed reservation is a stock.moved out carrying the key as reference).
type StockReleasedData struct {
	ItemID   string  `bson:"item_id" json:"item_id"`
	SiteID   string  `bson:"site_id" json:"site_id"`
	Key      string  `bson:"key" json:"key"`
	Released float64 `bson:"released" json:"released"`
	Reserved float64 `bson:"reserved" json:"reserved"`
	Unit     string  `bson:"unit" json:"unit"`
}
