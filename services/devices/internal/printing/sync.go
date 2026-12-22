// Package printing synchronises 3D printers from Moonraker and manages the manual attribution of
// their prints, with the optional filament stock out movement.
package printing

import (
	"context"
	"log/slog"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/device"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/moonraker"
	"github.com/Atelier-Epita/intranet/services/devices/internal/stock"
	"github.com/Atelier-Epita/intranet/services/devices/internal/store"
)

// historyLimit is the number of history jobs read per poll (upserts are idempotent).
const historyLimit = 50

// Service runs the print commands, queries and the synchronisation.
type Service struct {
	Store     *store.Store
	Devices   *device.Service
	Moonraker *moonraker.Client
	Poster    *stock.Poster
	Log       *slog.Logger
	Clock     clock.Func
}

func unavailable(err error) error { return problem.Unavailable("print store unavailable").Wrap(err) }

// SyncDue polls every enabled Moonraker printer; failures are recorded on the devices. It returns
// the number of prints recorded or changed.
func (s *Service) SyncDue(ctx context.Context) (int, error) {
	ds, err := s.Devices.Moonrakers(ctx)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, d := range ds {
		c, err := s.Sync(ctx, d)
		n += c
		if err != nil && problem.From(err).Status == 503 {
			return n, err
		}
	}
	return n, nil
}

// Sync polls one printer: status, then the job history.
func (s *Service) Sync(ctx context.Context, d model.Device) (int, error) {
	if d.Moonraker == nil || d.Moonraker.URL == "" {
		return 0, problem.Conflict("moonraker_not_configured", "the printer has no Moonraker connection")
	}
	key, err := s.Devices.MoonrakerKey(ctx, d)
	if err != nil {
		return 0, unavailable(err)
	}
	base := d.Moonraker.URL
	st, err := s.Moonraker.Status(ctx, base, key)
	if err != nil {
		return 0, s.failed(ctx, d, err)
	}
	if err := s.Devices.Polled(ctx, d, &model.PrinterState{State: st.State, Filename: st.Filename, Progress: st.Progress,
		ExtruderTemp: st.ExtruderTemp, ExtruderTarget: st.ExtruderTarget, BedTemp: st.BedTemp, BedTarget: st.BedTarget}, ""); err != nil {
		return 0, err
	}
	jobs, err := s.Moonraker.History(ctx, base, key, historyLimit)
	if err != nil {
		return 0, s.failed(ctx, d, err)
	}
	seen := map[string]bool{}
	n := 0
	for _, j := range jobs {
		seen[j.JobID] = true
		changed, err := s.upsert(ctx, d, j)
		if err != nil {
			return n, err
		}
		if changed {
			n++
		}
	}
	return n + s.refresh(ctx, d, base, key, seen), nil
}

// failed records a poll failure on the device and returns it as a bad gateway problem.
func (s *Service) failed(ctx context.Context, d model.Device, err error) error {
	code := moonraker.Code(err)
	if perr := s.Devices.Polled(ctx, d, nil, code); perr != nil {
		return perr
	}
	return problem.BadGateway("Moonraker answered with an error").WithCode("moonraker_" + code).Wrap(err)
}

// refresh reads the in-progress prints that left the latest history page.
func (s *Service) refresh(ctx context.Context, d model.Device, base, key string, seen map[string]bool) int {
	open, err := mongox.Find[model.Print](ctx, s.Store.Prints, bson.D{{Key: "device_id", Value: d.ID}, {Key: "status", Value: model.PrintInProgress}})
	if err != nil {
		return 0
	}
	n := 0
	for _, p := range open {
		if seen[p.MoonrakerJobID] {
			continue
		}
		j, err := s.Moonraker.Job(ctx, base, key, p.MoonrakerJobID)
		if err != nil {
			s.Log.WarnContext(ctx, "moonraker job not refreshed", "device", d.ID, "print", p.ID, "err", moonraker.Code(err))
			continue
		}
		if changed, err := s.upsert(ctx, d, j); err == nil && changed {
			n++
		}
	}
	return n
}

// status maps a Moonraker job status to a print status.
func status(v string) string {
	switch v {
	case "in_progress", "completed", "cancelled", "error":
		return v
	case "klippy_shutdown", "klippy_disconnect":
		return model.PrintError
	}
	return model.PrintInterrupted
}

// upsert records a history job; it reports whether the print was created or changed.
func (s *Service) upsert(ctx context.Context, d model.Device, j moonraker.Job) (bool, error) {
	if j.JobID == "" {
		return false, nil
	}
	now := s.Clock.Now()
	p := model.Print{DeviceID: d.ID, SiteID: d.SiteID, MoonrakerJobID: j.JobID, Filename: j.Filename, Status: status(j.Status),
		StartedAt: moonraker.Time(j.StartTime), PrintDuration: j.PrintDuration, FilamentUsedMM: j.FilamentUsed, UpdatedAt: now}
	if j.EndTime != nil {
		p.EndedAt = moonraker.Time(*j.EndTime)
	}
	old, found, err := mongox.Get[model.Print](ctx, s.Store.Prints, bson.D{{Key: "device_id", Value: d.ID}, {Key: "moonraker_job_id", Value: j.JobID}})
	if err != nil {
		return false, unavailable(err)
	}
	if found && old.Status == p.Status && old.FilamentUsedMM == p.FilamentUsedMM && old.PrintDuration == p.PrintDuration {
		return false, nil
	}
	p.ID = old.ID
	if !found {
		p.ID, p.CreatedAt = ids.New(), now
	}
	eff := docstore.Effects{Audit: []audit.Record{s.Store.Record(ctx, "devices.print.record", d.ARN().String())}}
	if p.Final() && (!found || !old.Final()) {
		eff.Events = []docstore.Event{{Type: model.EventPrintRecorded, Subject: p.ID, Site: p.SiteID, Data: model.PrintEvent(p)}}
	}
	err = s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		if !found {
			_, err := s.Store.Prints.InsertOne(ctx, p)
			return eff, err
		}
		_, err := s.Store.Prints.UpdateOne(ctx, mongox.ByID(p.ID), bson.D{{Key: "$set", Value: bson.D{
			{Key: "filename", Value: p.Filename}, {Key: "status", Value: p.Status}, {Key: "started_at", Value: p.StartedAt},
			{Key: "ended_at", Value: p.EndedAt}, {Key: "print_duration_s", Value: p.PrintDuration},
			{Key: "filament_used_mm", Value: p.FilamentUsedMM}, {Key: "updated_at", Value: now}}}})
		return eff, err
	})
	if err != nil {
		return false, unavailable(err)
	}
	return true, nil
}
