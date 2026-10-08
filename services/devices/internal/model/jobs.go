package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
)

// Job types.
const (
	JobLabel   = "label"
	JobGeneric = "generic"
	JobManual  = "manual"
)

// JobTypes lists every job type.
var JobTypes = []string{JobLabel, JobGeneric, JobManual}

// Job statuses.
const (
	JobQueued    = "queued"
	JobDelivered = "delivered"
	JobRunning   = "running"
	JobDone      = "done"
	JobFailed    = "failed"
	JobCancelled = "cancelled"
)

// JobStatuses lists every job status.
var JobStatuses = []string{JobQueued, JobDelivered, JobRunning, JobDone, JobFailed, JobCancelled}

// Stock line statuses.
const (
	StockPending = "pending"
	StockDone    = "done"
	StockFailed  = "failed"
)

// StockLine is a consumable stock out movement posted to inventory once.
type StockLine struct {
	ItemID    string  `bson:"item_id" json:"item_id"`
	Quantity  float64 `bson:"quantity" json:"quantity"`
	Unit      string  `bson:"unit,omitempty" json:"unit,omitempty"`
	Reference string  `bson:"reference" json:"reference"`
	Status    string  `bson:"status" json:"status"`
	Error     string  `bson:"error,omitempty" json:"error,omitempty"`
}

// Job is a unit of work for a device, or a manual log.
type Job struct {
	ID       string `bson:"_id" json:"id"`
	DeviceID string `bson:"device_id" json:"device_id,omitempty"`
	SiteID   string `bson:"site_id" json:"site_id"`
	Type     string `bson:"type" json:"type"`
	Status   string `bson:"status" json:"status"`
	// Payload is free-form JSON for generic jobs, the label fields for label jobs.
	Payload     bson.M      `bson:"payload,omitempty" json:"payload,omitempty"`
	ProjectID   string      `bson:"project_id,omitempty" json:"project_id,omitempty"`
	FileID      string      `bson:"file_id,omitempty" json:"file_id,omitempty"`
	Notes       string      `bson:"notes,omitempty" json:"notes,omitempty"`
	Consumables []StockLine `bson:"consumables,omitempty" json:"consumables,omitempty"`
	Attempts    int         `bson:"attempts" json:"attempts"`
	Error       string      `bson:"error,omitempty" json:"error,omitempty"`
	Result      bson.M      `bson:"result,omitempty" json:"result,omitempty"`
	// SourceID is the ID of the event that created the job (idempotent consumption).
	SourceID    string     `bson:"source_id,omitempty" json:"-"`
	CreatedBy   string     `bson:"created_by" json:"created_by"`
	CreatedAt   time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `bson:"updated_at" json:"updated_at"`
	DeliveredAt *time.Time `bson:"delivered_at,omitempty" json:"delivered_at,omitempty"`
	StartedAt   *time.Time `bson:"started_at,omitempty" json:"started_at,omitempty"`
	FinishedAt  *time.Time `bson:"finished_at,omitempty" json:"finished_at,omitempty"`
}

// ARN returns the job ARN.
func (j Job) ARN() arn.ARN { return JobARN(j.SiteID, j.ID) }

// Final reports whether the job reached a final status.
func (j Job) Final() bool {
	return j.Status == JobDone || j.Status == JobFailed || j.Status == JobCancelled
}

// Print statuses (Moonraker history).
const (
	PrintInProgress  = "in_progress"
	PrintCompleted   = "completed"
	PrintCancelled   = "cancelled"
	PrintError       = "error"
	PrintInterrupted = "interrupted"
)

// PrintStatuses lists every print status.
var PrintStatuses = []string{PrintInProgress, PrintCompleted, PrintCancelled, PrintError, PrintInterrupted}

// Print is a 3D print read from the Moonraker history, attributed manually.
type Print struct {
	ID             string     `bson:"_id" json:"id"`
	DeviceID       string     `bson:"device_id" json:"device_id"`
	SiteID         string     `bson:"site_id" json:"site_id"`
	MoonrakerJobID string     `bson:"moonraker_job_id" json:"moonraker_job_id"`
	Filename       string     `bson:"filename" json:"filename"`
	Status         string     `bson:"status" json:"status"`
	StartedAt      *time.Time `bson:"started_at,omitempty" json:"started_at,omitempty"`
	EndedAt        *time.Time `bson:"ended_at,omitempty" json:"ended_at,omitempty"`
	PrintDuration  float64    `bson:"print_duration_s" json:"print_duration_s"`
	FilamentUsedMM float64    `bson:"filament_used_mm" json:"filament_used_mm"`
	UserID         string     `bson:"user_id,omitempty" json:"user_id,omitempty"`
	ProjectID      string     `bson:"project_id,omitempty" json:"project_id,omitempty"`
	AttributedBy   string     `bson:"attributed_by,omitempty" json:"attributed_by,omitempty"`
	AttributedAt   *time.Time `bson:"attributed_at,omitempty" json:"attributed_at,omitempty"`
	Stock          *StockLine `bson:"stock,omitempty" json:"stock,omitempty"`
	CreatedAt      time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time  `bson:"updated_at" json:"updated_at"`
}

// Final reports whether the print ended.
func (p Print) Final() bool { return p.Status != PrintInProgress }
