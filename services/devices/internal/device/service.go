// Package device manages the device registry: registration with credentials, settings, presence
// and Moonraker connection settings.
package device

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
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

// Keyring seals device secrets (subject = device ID).
type Keyring interface {
	SealString(ctx context.Context, subject, s string) (string, error)
	OpenString(ctx context.Context, subject, sealed string) (string, error)
	Shred(ctx context.Context, subject string) error
}

// Service runs device commands and queries.
type Service struct {
	Store   *store.Store
	Keys    Keys
	Keyring Keyring
	// OfflineAfter marks devices offline without contact for that long.
	OfflineAfter time.Duration
	Log          *slog.Logger
	Now          func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

var (
	// ErrNotFound is the answer for unknown, deleted or unreadable devices.
	ErrNotFound  = problem.NotFound("device_not_found", "device not found")
	errVersion   = problem.Conflict("version_conflict", "the device changed, reload it")
	siteRe       = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	metaKeyRe    = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`)
	errNoService = problem.Unavailable("device store unavailable")
)

func unavailable(err error) error { return errNoService.Wrap(err) }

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
	if !validKind(in.Kind) {
		f["kind"] = "oneof"
	}
	if !siteRe.MatchString(in.SiteID) {
		f["site_id"] = "invalid"
	}
	if in.LocationID != "" && !ids.Valid(in.LocationID) {
		f["location_id"] = "invalid"
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

func validKind(k string) bool {
	for _, v := range model.Kinds {
		if v == k {
			return true
		}
	}
	return false
}

// keyName is the name of the authz key of a device (identifiers only).
func keyName(id string) string { return "device " + id }

// Register creates a device and issues its API key; the raw key is returned once.
func (s *Service) Register(ctx context.Context, in Input) (model.Device, string, error) {
	if err := in.validate(); err != nil {
		return model.Device{}, "", err
	}
	now := s.now()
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

// save runs write in a transaction with the device event and audit record (action may be empty).
func (s *Service) save(ctx context.Context, d model.Device, event, action string, write func(context.Context) error) error {
	var recs []audit.Record
	if action != "" {
		recs = append(recs, store.Record(ctx, action, d.ARN().String()))
	}
	err := s.Store.Tx(ctx, recs, func(ctx context.Context) error {
		if err := write(ctx); err != nil {
			return err
		}
		if event == "" {
			return nil
		}
		return s.Store.Publish(ctx, event, d.ID, d.SiteID, model.DeviceEvent(d))
	})
	if err != nil && !errors.Is(err, errVersion) {
		return unavailable(err)
	}
	return err
}

// replace writes d when its stored version is expected, bumping the version.
func (s *Service) replace(d *model.Device, expected int64) func(context.Context) error {
	d.Version = expected + 1
	d.UpdatedAt = s.now()
	return func(ctx context.Context) error {
		res, err := s.Store.Devices.ReplaceOne(ctx, bson.D{{Key: "_id", Value: d.ID}, {Key: "version", Value: expected}}, d)
		if err == nil && res.MatchedCount == 0 {
			return errVersion
		}
		return err
	}
}
