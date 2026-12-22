// Package device manages the device registry: registration with credentials, settings, presence
// and Moonraker connection settings.
package device

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/store"
)

// Keys issues device API keys in authz.
type Keys interface {
	Create(ctx context.Context, deviceID, name string) (clients.Key, error)
	Rotate(ctx context.Context, deviceID, keyID string) (clients.Key, error)
	RevokeAll(ctx context.Context, deviceID string) error
}

// Service runs device commands and queries.
type Service struct {
	Store *store.Store
	Keys  Keys
	// Keyring seals the device secrets (subject = device ID).
	Keyring *cryptox.Keyring
	// OfflineAfter marks devices offline without contact for that long.
	OfflineAfter time.Duration
	Log          *slog.Logger
	Clock        clock.Func
}

var (
	// ErrNotFound is the answer for unknown, deleted or unreadable devices.
	ErrNotFound = problem.NotFound("device_not_found", "device not found")
	errVersion  = problem.Conflict("version_conflict", "the device changed, reload it")
	metaKeyRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`)
)

func unavailable(err error) error { return problem.Unavailable("device store unavailable").Wrap(err) }

// Input registers a device.
type Input struct {
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	SiteID     string `json:"site_id"`
	LocationID string `json:"location_id"`
	Model      string `json:"model"`
}

func text(v string, max int) (string, bool) {
	v = strings.TrimSpace(v)
	return v, utf8.RuneCountInString(v) <= max
}

func (in *Input) validate() error {
	f := map[string]string{}
	var ok bool
	if in.Name, ok = text(in.Name, 100); !ok || in.Name == "" {
		f["name"] = "required, at most 100 characters"
	}
	if in.Model, ok = text(in.Model, 100); !ok {
		f["model"] = "at most 100 characters"
	}
	if !slices.Contains(model.Kinds, in.Kind) {
		f["kind"] = "oneof"
	}
	if !arn.ValidSlug(in.SiteID) {
		f["site_id"] = "invalid"
	}
	if in.LocationID != "" && !ids.Valid(in.LocationID) {
		f["location_id"] = "invalid"
	}
	return problem.Invalid(f)
}

// keyName is the name of the authz key of a device (identifiers only).
func keyName(id string) string { return "device " + id }

// Register creates a device and issues its API key; the raw key is returned once.
func (s *Service) Register(ctx context.Context, in Input) (model.Device, string, error) {
	if err := in.validate(); err != nil {
		return model.Device{}, "", err
	}
	now := s.Clock.Now()
	d := model.Device{ID: ids.New(), Kind: in.Kind, Name: in.Name, SiteID: in.SiteID, LocationID: in.LocationID,
		Model: in.Model, Status: model.StatusOffline, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now,
		UpdatedAt: now, Version: 1}
	key, err := s.Keys.Create(ctx, d.ID, keyName(d.ID))
	if err != nil {
		return d, "", err
	}
	d.KeyID, d.KeyPrefix = key.ID, key.Prefix
	err = s.save(ctx, d, model.EventDeviceRegistered, "devices.device.create", func(ctx context.Context) error {
		_, err := s.Store.Devices.InsertOne(ctx, d)
		return err
	})
	if err != nil {
		if rerr := s.Keys.RevokeAll(context.WithoutCancel(ctx), d.ID); rerr != nil {
			s.Log.WarnContext(ctx, "device key not revoked after a failed registration", "device", d.ID, "err", rerr)
		}
		return d, "", err
	}
	return d, key.Secret, nil
}

// save runs write in a transaction with the event and the audit record of d.
func (s *Service) save(ctx context.Context, d model.Device, event, action string, write func(context.Context) error) error {
	eff := docstore.Effects{
		Events: []docstore.Event{{Type: event, Subject: d.ID, Site: d.SiteID, Data: model.DeviceEvent(d)}},
		Audit:  []audit.Record{s.Store.Record(ctx, action, d.ARN().String())},
	}
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) { return eff, write(ctx) })
	if err != nil && !errors.Is(err, errVersion) {
		return unavailable(err)
	}
	return err
}

// replace saves the changes made to d unless it changed since it was read, bumping its version.
func (s *Service) replace(ctx context.Context, d *model.Device, event, action string) error {
	read := d.Version
	d.Version, d.UpdatedAt = read+1, s.Clock.Now()
	return s.save(ctx, *d, event, action, func(ctx context.Context) error {
		res, err := s.Store.Devices.ReplaceOne(ctx, bson.D{{Key: "_id", Value: d.ID}, {Key: "version", Value: read}}, d)
		if err == nil && res.MatchedCount == 0 {
			return errVersion
		}
		return err
	})
}
