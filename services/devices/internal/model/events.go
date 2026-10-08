package model

// Event types (topics devices.device.v1, devices.job.v1, devices.print.v1).
const (
	EventDeviceRegistered    = "devices.device.registered"
	EventDeviceUpdated       = "devices.device.updated"
	EventDeviceStatusChanged = "devices.device.status_changed"
	EventDeviceRotated       = "devices.device.credentials_rotated"
	EventDeviceDeleted       = "devices.device.deleted"
	EventJobQueued           = "devices.job.queued"
	EventJobDone             = "devices.job.done"
	EventJobFailed           = "devices.job.failed"
	EventJobCancelled        = "devices.job.cancelled"
	EventPrintRecorded       = "devices.print.recorded"
	EventPrintAttributed     = "devices.print.attributed"
)

// DeviceData is the payload of devices.device.* events (no secrets, no metadata).
type DeviceData struct {
	DeviceID   string `json:"device_id"`
	SiteID     string `json:"site_id"`
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	LocationID string `json:"location_id,omitempty"`
	Status     string `json:"status"`
}

// DeviceEvent returns the event payload of d.
func DeviceEvent(d Device) DeviceData {
	return DeviceData{DeviceID: d.ID, SiteID: d.SiteID, Kind: d.Kind, Name: d.Name, LocationID: d.LocationID, Status: d.Status}
}

// JobData is the payload of devices.job.* events (the payload of generic jobs is not published).
type JobData struct {
	JobID     string `json:"job_id"`
	DeviceID  string `json:"device_id,omitempty"`
	SiteID    string `json:"site_id"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	ProjectID string `json:"project_id,omitempty"`
	ItemID    string `json:"item_id,omitempty"`
	Error     string `json:"error,omitempty"`
}

// JobEvent returns the event payload of j.
func JobEvent(j Job) JobData {
	d := JobData{JobID: j.ID, DeviceID: j.DeviceID, SiteID: j.SiteID, Type: j.Type, Status: j.Status,
		ProjectID: j.ProjectID, Error: j.Error}
	if j.Type == JobLabel {
		d.ItemID, _ = j.Payload["item_id"].(string)
	}
	return d
}

// PrintData is the payload of devices.print.* events.
type PrintData struct {
	PrintID        string  `json:"print_id"`
	DeviceID       string  `json:"device_id"`
	SiteID         string  `json:"site_id"`
	Status         string  `json:"status"`
	FilamentUsedMM float64 `json:"filament_used_mm"`
	UserID         string  `json:"user_id,omitempty"`
	ProjectID      string  `json:"project_id,omitempty"`
}

// PrintEvent returns the event payload of p.
func PrintEvent(p Print) PrintData {
	return PrintData{PrintID: p.ID, DeviceID: p.DeviceID, SiteID: p.SiteID, Status: p.Status,
		FilamentUsedMM: p.FilamentUsedMM, UserID: p.UserID, ProjectID: p.ProjectID}
}
