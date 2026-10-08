// Package model holds the devices documents, enums, ARNs and event types shared by the domain packages.
package model

import (
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
)

// Device kinds.
const (
	KindLabelPrinter = "label_printer"
	KindPrinter3D    = "printer_3d"
	KindCutter       = "cutter"
	KindEmbroidery   = "embroidery"
	KindRaspberryPi  = "raspberry_pi"
	KindOther        = "other"
)

// Kinds lists every device kind.
var Kinds = []string{KindLabelPrinter, KindPrinter3D, KindCutter, KindEmbroidery, KindRaspberryPi, KindOther}

// Device statuses.
const (
	StatusOnline   = "online"
	StatusOffline  = "offline"
	StatusError    = "error"
	StatusDisabled = "disabled"
)

// Statuses lists every device status.
var Statuses = []string{StatusOnline, StatusOffline, StatusError, StatusDisabled}

// Moonraker holds the Moonraker connection of a 3D printer.
type Moonraker struct {
	URL     string `bson:"url" json:"url"`
	Enabled bool   `bson:"enabled" json:"enabled"`
	// APIKey is sealed with the keyring (subject = device ID); never serialised.
	APIKey         string     `bson:"api_key,omitempty" json:"-"`
	HasAPIKey      bool       `bson:"-" json:"has_api_key"`
	FilamentItemID string     `bson:"filament_item_id,omitempty" json:"filament_item_id,omitempty"`
	GramsPerMeter  float64    `bson:"grams_per_meter,omitempty" json:"grams_per_meter,omitempty"`
	LastSyncAt     *time.Time `bson:"last_sync_at,omitempty" json:"last_sync_at,omitempty"`
	LastError      string     `bson:"last_error,omitempty" json:"last_error,omitempty"`
}

// PrinterState is the last polled Klipper state.
type PrinterState struct {
	State          string    `bson:"state" json:"state"`
	Filename       string    `bson:"filename,omitempty" json:"filename,omitempty"`
	Progress       float64   `bson:"progress" json:"progress"`
	ExtruderTemp   float64   `bson:"extruder_temp" json:"extruder_temp"`
	ExtruderTarget float64   `bson:"extruder_target" json:"extruder_target"`
	BedTemp        float64   `bson:"bed_temp" json:"bed_temp"`
	BedTarget      float64   `bson:"bed_target" json:"bed_target"`
	UpdatedAt      time.Time `bson:"updated_at" json:"updated_at"`
}

// Device is a registered machine.
type Device struct {
	ID         string            `bson:"_id" json:"id"`
	Kind       string            `bson:"kind" json:"kind"`
	Name       string            `bson:"name" json:"name"`
	SiteID     string            `bson:"site_id" json:"site_id"`
	LocationID string            `bson:"location_id,omitempty" json:"location_id,omitempty"`
	Model      string            `bson:"model,omitempty" json:"model,omitempty"`
	Status     string            `bson:"status" json:"status"`
	LastSeenAt *time.Time        `bson:"last_seen_at,omitempty" json:"last_seen_at,omitempty"`
	Metadata   map[string]string `bson:"metadata,omitempty" json:"metadata,omitempty"`
	// KeyID and KeyPrefix identify the active authz API key of the device.
	KeyID     string        `bson:"key_id,omitempty" json:"-"`
	KeyPrefix string        `bson:"key_prefix,omitempty" json:"key_prefix,omitempty"`
	Moonraker *Moonraker    `bson:"moonraker,omitempty" json:"moonraker,omitempty"`
	Printer   *PrinterState `bson:"printer,omitempty" json:"printer,omitempty"`
	CreatedBy string        `bson:"created_by" json:"created_by"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time    `bson:"deleted_at,omitempty" json:"-"`
	Version   int64         `bson:"version" json:"version"`
}

// ARN returns the device ARN.
func (d Device) ARN() arn.ARN { return DeviceARN(d.SiteID, d.ID) }

// Disabled reports whether the device was disabled by a manager.
func (d Device) Disabled() bool { return d.Status == StatusDisabled }

// Agent reports whether the device kind is driven by an agent (jobs).
func (d Device) Agent() bool { return d.Kind != KindPrinter3D }

// View prepares d for an API answer (derived fields).
func (d Device) View() Device {
	if d.Moonraker != nil {
		m := *d.Moonraker
		m.HasAPIKey = m.APIKey != ""
		d.Moonraker = &m
	}
	return d
}

// DeviceARN returns the ARN of a device.
func DeviceARN(site, id string) arn.ARN { return arn.New("devices", site, "device", id) }

// JobARN returns the ARN of a job (devices.job.* checks).
func JobARN(site, id string) arn.ARN { return arn.New("devices", site, "job", id) }

// FileARN returns the target of devices.file.manage checks on a device library.
func FileARN(site, deviceID string) arn.ARN { return arn.New("devices", site, "file", deviceID) }

// SiteARN returns the site ARN, the parent of every check.
func SiteARN(site string) arn.ARN { return arn.New("settings", site, "site", site) }

// ProjectARN returns the ARN of a project, a check parent.
func ProjectARN(site, id string) arn.ARN { return arn.New("projects", site, "project", id) }
