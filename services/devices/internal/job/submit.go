package job

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// maxPayload bounds the JSON payload of a generic job.
const maxPayload = 16 << 10

func needKind(d model.Device, kinds ...string) error {
	if slices.Contains(kinds, d.Kind) {
		return nil
	}
	return problem.Conflict("unsupported_device_kind", "this action needs a device of kind "+strings.Join(kinds, ", "))
}

var errDisabled = problem.Conflict("device_disabled", "the device is disabled")

// SubmitInput queues a generic job.
type SubmitInput struct {
	Payload   map[string]any `json:"payload"`
	ProjectID string         `json:"project_id"`
}

// Submit queues a generic job for an agent device (raspberry_pi, other).
func (s *Service) Submit(ctx context.Context, d model.Device, in SubmitInput) (model.Job, error) {
	if err := needKind(d, model.KindRaspberryPi, model.KindOther); err != nil {
		return model.Job{}, err
	}
	if d.Disabled() {
		return model.Job{}, errDisabled
	}
	f := map[string]string{}
	if raw, err := json.Marshal(in.Payload); err != nil || in.Payload == nil || len(raw) > maxPayload {
		f["payload"] = "required JSON object, at most 16 KiB"
	}
	if in.ProjectID != "" && !ids.Valid(in.ProjectID) {
		f["project_id"] = "invalid"
	}
	if err := problem.Invalid(f); err != nil {
		return model.Job{}, err
	}
	now := s.Clock.Now()
	j := model.Job{ID: ids.New(), DeviceID: d.ID, SiteID: d.SiteID, Type: model.JobGeneric, Status: model.JobQueued,
		Payload: in.Payload, ProjectID: in.ProjectID, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now, UpdatedAt: now}
	return j, s.insert(ctx, j, model.EventJobQueued)
}

// Consumable is a consumable used by a manual job.
type Consumable struct {
	ItemID   string  `json:"item_id"`
	Quantity float64 `json:"quantity"`
}

// LogInput logs a manual job.
type LogInput struct {
	ProjectID   string       `json:"project_id"`
	FileID      string       `json:"file_id"`
	Notes       string       `json:"notes"`
	StartedAt   *time.Time   `json:"started_at"`
	EndedAt     *time.Time   `json:"ended_at"`
	Consumables []Consumable `json:"consumables"`
}

func (in *LogInput) validate() error {
	f := map[string]string{}
	in.Notes = strings.TrimSpace(in.Notes)
	if utf8.RuneCountInString(in.Notes) > 1000 {
		f["notes"] = "max"
	}
	for k, v := range map[string]string{"project_id": in.ProjectID, "file_id": in.FileID} {
		if v != "" && !ids.Valid(v) {
			f[k] = "invalid"
		}
	}
	if in.StartedAt != nil && in.EndedAt != nil && in.EndedAt.Before(*in.StartedAt) {
		f["ended_at"] = "before_start"
	}
	if len(in.Consumables) > 20 {
		f["consumables"] = "max"
	}
	for i, c := range in.Consumables {
		if !ids.Valid(c.ItemID) || !(c.Quantity > 0) || math.IsInf(c.Quantity, 0) || c.Quantity >= 1e9 {
			f[fmt.Sprintf("consumables.%d", i)] = "invalid"
		}
	}
	return problem.Invalid(f)
}

// LogManual records a manual job (cutter, embroidery, other) and posts the stock out movements of its
// consumables with the caller principal; the lines the caller may not take out of the stock are failed.
func (s *Service) LogManual(ctx context.Context, d model.Device, in LogInput) (model.Job, error) {
	if err := needKind(d, model.KindCutter, model.KindEmbroidery, model.KindOther); err != nil {
		return model.Job{}, err
	}
	if err := in.validate(); err != nil {
		return model.Job{}, err
	}
	now := s.Clock.Now()
	j := model.Job{ID: ids.New(), DeviceID: d.ID, SiteID: d.SiteID, Type: model.JobManual, Status: model.JobDone,
		ProjectID: in.ProjectID, FileID: in.FileID, Notes: in.Notes, StartedAt: in.StartedAt, FinishedAt: in.EndedAt,
		CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now, UpdatedAt: now}
	if j.FinishedAt == nil {
		j.FinishedAt = &now
	}
	f := map[string]string{}
	for i, c := range in.Consumables {
		it, code, err := s.Poster.Consumable(ctx, c.ItemID, d.SiteID)
		if err != nil {
			return j, err
		}
		if code != "" {
			f[fmt.Sprintf("consumables.%d", i)] = code
			continue
		}
		l, err := s.Poster.Line(ctx, it, c.Quantity, fmt.Sprintf("devices:job:%s:%d", j.ID, i), in.ProjectID)
		if err != nil {
			return j, err
		}
		j.Consumables = append(j.Consumables, l)
	}
	if err := problem.Invalid(f); err != nil {
		return j, err
	}
	if err := s.insert(ctx, j, model.EventJobDone); err != nil || len(j.Consumables) == 0 {
		return j, err
	}
	return s.post(ctx, j.ID, d.Name, false)
}

// post sends the movements of the pending lines of a job, and of the failed ones when a caller retries them, then
// returns the job as stored: unchanged when another call is already posting its lines.
func (s *Service) post(ctx context.Context, id, deviceName string, retry bool) (model.Job, error) {
	reason := "Machine"
	if deviceName != "" {
		reason += " : " + deviceName
	}
	err := s.Poster.Exclusive(ctx, id, func(postCtx context.Context) error {
		j, err := s.Get(ctx, id)
		if err != nil {
			return err
		}
		changed := false
		for i, l := range j.Consumables {
			switch {
			case l.Status == model.StockDone || l.Status == model.StockFailed && !retry:
				continue
			case retry:
				// An error leaves the line as it is: the caller tries again.
				j.Consumables[i], _ = s.Poster.PostAs(postCtx, l, j.ProjectID, reason)
			default:
				j.Consumables[i] = s.Poster.Post(postCtx, l, j.ProjectID, reason)
			}
			changed = true
		}
		if !changed {
			return nil
		}
		// The movements are made: record them even when the caller is gone.
		_, err = s.Store.Jobs.UpdateOne(context.WithoutCancel(ctx), mongox.ByID(id), bson.D{{Key: "$set", Value: bson.D{
			{Key: "consumables", Value: j.Consumables}, {Key: "updated_at", Value: s.Clock.Now()}}}})
		return err
	})
	if err != nil {
		return model.Job{}, unavailable(err)
	}
	return s.Get(ctx, id)
}

// Consume retries the failed or pending stock movements of a manual job, as the caller.
func (s *Service) Consume(ctx context.Context, j model.Job, deviceName string) (model.Job, error) {
	if j.Type != model.JobManual {
		return j, errState
	}
	return s.post(ctx, j.ID, deviceName, true)
}

// Cancel cancels a queued or delivered agent job.
func (s *Service) Cancel(ctx context.Context, j model.Job) (model.Job, error) {
	return s.transition(ctx, j, []string{model.JobQueued, model.JobDelivered},
		bson.D{{Key: "status", Value: model.JobCancelled}, {Key: "finished_at", Value: s.Clock.Now()}}, model.EventJobCancelled, "devices.job.cancel")
}

// Retry queues a failed or cancelled agent job again; label jobs are routed again.
func (s *Service) Retry(ctx context.Context, j model.Job) (model.Job, error) {
	if j.Type == model.JobManual {
		return j, errState
	}
	set := bson.D{{Key: "status", Value: model.JobQueued}, {Key: "attempts", Value: 0}, {Key: "error", Value: ""},
		{Key: "delivered_at", Value: nil}, {Key: "started_at", Value: nil}, {Key: "finished_at", Value: nil}}
	if j.Type == model.JobLabel {
		dev, err := s.route(ctx, j.SiteID, "")
		if err != nil {
			return j, err
		}
		set = append(set, bson.E{Key: "device_id", Value: dev})
	}
	return s.transition(ctx, j, []string{model.JobFailed, model.JobCancelled}, set, model.EventJobQueued, "devices.job.retry")
}

// CancelDevice cancels the unfinished agent jobs of a deleted device.
func (s *Service) CancelDevice(ctx context.Context, deviceID string) error {
	js, err := mongox.Find[model.Job](ctx, s.Store.Jobs, bson.D{{Key: "device_id", Value: deviceID},
		{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{model.JobQueued, model.JobDelivered, model.JobRunning}}}}})
	if err != nil {
		return unavailable(err)
	}
	for _, j := range js {
		set := bson.D{{Key: "status", Value: model.JobCancelled}, {Key: "finished_at", Value: s.Clock.Now()}}
		if _, err := s.transition(ctx, j, []string{j.Status}, set, model.EventJobCancelled, ""); err != nil && !errors.Is(err, errState) {
			return err
		}
	}
	return nil
}
