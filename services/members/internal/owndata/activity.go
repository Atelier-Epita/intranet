package owndata

import "time"

// The routes read here (/v1/<service>/me/...) only answer what the caller may know. The types still list
// each field, so that a field added there does not leave with the export unnoticed.

type invitation struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
	AllDay     bool      `json:"all_day"`
	Timezone   string    `json:"timezone"`
	Recurring  bool      `json:"recurring"`
	SiteID     string    `json:"site_id"`
	Location   string    `json:"location"`
	Visibility string    `json:"visibility"`
}

// customer has the notes of the treasury as a flag only: they are given by hand.
type customer struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	SIREN     string `json:"siren,omitempty"`
	SIRET     string `json:"siret,omitempty"`
	VATNumber string `json:"vat_number,omitempty"`
	Address   struct {
		Line1      string `json:"line1"`
		Line2      string `json:"line2,omitempty"`
		PostalCode string `json:"postal_code"`
		City       string `json:"city"`
		Country    string `json:"country"`
	} `json:"address"`
	Emails           []string   `json:"emails,omitempty"`
	Phone            string     `json:"phone,omitempty"`
	PaymentTermsDays *int       `json:"payment_terms_days,omitempty"`
	HasNotes         bool       `json:"has_notes"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at,omitempty"`
}

type task struct {
	ID        string     `json:"id"`
	ProjectID string     `json:"project_id"`
	SiteID    string     `json:"site_id"`
	ItemID    string     `json:"item_id,omitempty"`
	Name      string     `json:"name"`
	Status    string     `json:"status"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type order struct {
	ID          string     `json:"id"`
	Number      string     `json:"number"`
	SiteID      string     `json:"site_id"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
}

type activity struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Type        string    `json:"type"`
	At          time.Time `json:"at"`
	SiteID      string    `json:"site_id,omitempty"`
	AggregateID string    `json:"aggregate_id"`
	ItemID      string    `json:"item_id,omitempty"`
	Quantity    float64   `json:"quantity,omitempty"`
	Unit        string    `json:"unit,omitempty"`
}

type issue struct {
	ID          string     `json:"id"`
	ItemID      string     `json:"item_id"`
	SiteID      string     `json:"site_id"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Photos      []string   `json:"photos"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}

type devicePrint struct {
	ID             string     `json:"id"`
	DeviceID       string     `json:"device_id"`
	SiteID         string     `json:"site_id"`
	ProjectID      string     `json:"project_id,omitempty"`
	Filename       string     `json:"filename"`
	Status         string     `json:"status"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	EndedAt        *time.Time `json:"ended_at,omitempty"`
	PrintDuration  float64    `json:"print_duration_s"`
	FilamentUsedMM float64    `json:"filament_used_mm"`
	AttributedAt   *time.Time `json:"attributed_at,omitempty"`
}

type upload struct {
	ID          string    `json:"id"`
	OwnerType   string    `json:"owner_type"`
	Name        string    `json:"name,omitempty"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	Purpose     string    `json:"purpose,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type auditRecord struct {
	ID        string    `json:"id"`
	Time      time.Time `json:"time"`
	Service   string    `json:"service"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource,omitempty"`
	Outcome   string    `json:"outcome"`
	ActorKind string    `json:"actor_kind"`
	AdminMode bool      `json:"admin_mode,omitempty"`
	IP        string    `json:"ip,omitempty"`
}
