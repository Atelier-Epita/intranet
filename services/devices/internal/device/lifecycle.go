package device

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// Load returns a live device.
func (s *Service) Load(ctx context.Context, id string) (model.Device, error) {
	if !ids.Valid(id) {
		return model.Device{}, ErrNotFound
	}
	d, found, err := mongox.Get[model.Device](ctx, s.Store.Devices, bson.D{{Key: "_id", Value: id}, {Key: "deleted_at", Value: nil}})
	switch {
	case err != nil:
		return d, unavailable(err)
	case !found:
		return d, ErrNotFound
	}
	return d, nil
}

// Patch changes the settings of a device; nil fields are kept.
type Patch struct {
	Name       *string `json:"name"`
	LocationID *string `json:"location_id"`
	Model      *string `json:"model"`
	Disabled   *bool   `json:"disabled"`
	Version    *int64  `json:"version"`
}

// Update applies p to d.
func (s *Service) Update(ctx context.Context, d model.Device, p Patch) (model.Device, error) {
	if p.Version != nil && *p.Version != d.Version {
		return d, errVersion
	}
	in := Input{Kind: d.Kind, Name: d.Name, SiteID: d.SiteID, LocationID: d.LocationID, Model: d.Model}
	if p.Name != nil {
		in.Name = *p.Name
	}
	if p.LocationID != nil {
		in.LocationID = *p.LocationID
	}
	if p.Model != nil {
		in.Model = *p.Model
	}
	if err := in.validate(); err != nil {
		return d, err
	}
	event := model.EventDeviceUpdated
	d.Name, d.LocationID, d.Model = in.Name, in.LocationID, in.Model
	if p.Disabled != nil && *p.Disabled != d.Disabled() {
		event, d.Status = model.EventDeviceStatusChanged, model.StatusOffline
		if *p.Disabled {
			d.Status = model.StatusDisabled
		}
	}
	err := s.replace(ctx, &d, event, "devices.device.update")
	return d, err
}

// Rotate replaces the API key secret of d (a new key is issued when the old one is gone).
func (s *Service) Rotate(ctx context.Context, d model.Device) (model.Device, string, error) {
	var key clients.Key
	err := svcclient.ErrNotFound
	if d.KeyID != "" {
		key, err = s.Keys.Rotate(ctx, d.ID, d.KeyID)
	}
	if errors.Is(err, svcclient.ErrNotFound) || errors.Is(err, clients.ErrRejected) {
		if err := s.Keys.RevokeAll(ctx, d.ID); err != nil {
			return d, "", err
		}
		key, err = s.Keys.Create(ctx, d.ID, keyName(d.ID))
	}
	if err != nil {
		return d, "", err
	}
	d.KeyID, d.KeyPrefix = key.ID, key.Prefix
	if err := s.replace(ctx, &d, model.EventDeviceRotated, "devices.device.rotate_credentials"); err != nil {
		return d, "", err
	}
	return d, key.Secret, nil
}

// Delete revokes the keys of d, crypto-shreds its secrets and soft-deletes it.
func (s *Service) Delete(ctx context.Context, d model.Device) error {
	if err := s.Keys.RevokeAll(ctx, d.ID); err != nil {
		return err
	}
	if err := s.Keyring.Shred(ctx, d.ID); err != nil {
		return unavailable(err)
	}
	now := s.Clock.Now()
	d.DeletedAt, d.KeyID, d.KeyPrefix = &now, "", ""
	if d.Moonraker != nil {
		d.Moonraker.APIKey, d.Moonraker.Enabled = "", false
	}
	return s.replace(ctx, &d, model.EventDeviceDeleted, "devices.device.delete")
}

// MoonrakerInput sets the Moonraker connection of a 3D printer.
type MoonrakerInput struct {
	URL     string `json:"url"`
	Enabled bool   `json:"enabled"`
	// APIKey nil keeps the stored key (refused when the URL points to another server), "" clears it.
	APIKey         *string `json:"api_key"`
	FilamentItemID string  `json:"filament_item_id"`
	GramsPerMeter  float64 `json:"grams_per_meter"`
}

func (in *MoonrakerInput) validate() error {
	f := map[string]string{}
	in.URL = strings.TrimRight(strings.TrimSpace(in.URL), "/")
	u, err := url.Parse(in.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil ||
		strings.ContainsAny(in.URL, "?#") || len(in.URL) > 300 {
		f["url"] = "invalid"
	}
	if in.APIKey != nil && len(*in.APIKey) > 200 {
		f["api_key"] = "max"
	}
	if in.FilamentItemID != "" && !ids.Valid(in.FilamentItemID) {
		f["filament_item_id"] = "invalid"
	}
	if in.GramsPerMeter < 0 || in.GramsPerMeter > 100 {
		f["grams_per_meter"] = "range"
	}
	return problem.Invalid(f)
}

// sameServer reports whether two valid URLs have the same scheme, host and port.
func sameServer(a, b string) bool {
	ua, erra := url.Parse(a)
	ub, errb := url.Parse(b)
	return erra == nil && errb == nil && ua.Scheme == ub.Scheme && strings.EqualFold(ua.Host, ub.Host)
}

// SetMoonraker stores the Moonraker settings of a 3D printer, sealing the API key.
func (s *Service) SetMoonraker(ctx context.Context, d model.Device, in MoonrakerInput) (model.Device, error) {
	if d.Kind != model.KindPrinter3D {
		return d, problem.Conflict("not_a_3d_printer", "only 3D printers have Moonraker settings")
	}
	if err := in.validate(); err != nil {
		return d, err
	}
	m := model.Moonraker{}
	if d.Moonraker != nil {
		m = *d.Moonraker
	}
	if in.APIKey == nil && m.APIKey != "" && !sameServer(m.URL, in.URL) {
		return d, problem.Validation(map[string]string{"api_key": "required"})
	}
	m.URL, m.Enabled, m.FilamentItemID, m.GramsPerMeter = in.URL, in.Enabled, in.FilamentItemID, in.GramsPerMeter
	if in.APIKey != nil {
		m.APIKey = ""
		if *in.APIKey != "" {
			sealed, err := s.Keyring.SealField(ctx, d.ID, moonrakerField, *in.APIKey)
			if err != nil {
				return d, unavailable(err)
			}
			m.APIKey = sealed
		}
	}
	d.Moonraker = &m
	err := s.replace(ctx, &d, model.EventDeviceUpdated, "devices.device.update_moonraker")
	return d, err
}

// moonrakerField names the Moonraker API key of a device in the keyring.
const moonrakerField = "moonraker_api_key"

// MoonrakerKey opens the sealed Moonraker API key of d ("" when none).
func (s *Service) MoonrakerKey(ctx context.Context, d model.Device) (string, error) {
	if d.Moonraker == nil || d.Moonraker.APIKey == "" {
		return "", nil
	}
	return s.Keyring.OpenField(ctx, d.ID, moonrakerField, d.Moonraker.APIKey)
}
