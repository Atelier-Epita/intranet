package device

import (
	"context"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// ErrDisabled rejects the agent calls of disabled devices.
var ErrDisabled = problem.Forbidden("the device is disabled").WithCode("device_disabled")

// Heartbeat is the status reported by an agent.
type Heartbeat struct {
	Status   string            `json:"status"`
	Metadata map[string]string `json:"metadata"`
}

func (h *Heartbeat) validate() error {
	f := map[string]string{}
	switch h.Status {
	case "":
		h.Status = model.StatusOnline
	case model.StatusOnline, model.StatusError:
	default:
		f["status"] = "oneof"
	}
	if len(h.Metadata) > 20 {
		f["metadata"] = "max"
	}
	for k, v := range h.Metadata {
		if !metaKeyRe.MatchString(k) || utf8.RuneCountInString(v) > 200 {
			f["metadata"] = "invalid"
		}
	}
	return problem.Invalid(f)
}

// Heartbeat records the contact of an agent; status changes are published and audited.
func (s *Service) Heartbeat(ctx context.Context, d model.Device, h Heartbeat) (model.Device, error) {
	if d.Disabled() {
		return d, ErrDisabled
	}
	if err := h.validate(); err != nil {
		return d, err
	}
	now := s.Clock.Now()
	set := bson.D{{Key: "status", Value: h.Status}, {Key: "last_seen_at", Value: now}}
	if h.Metadata != nil {
		set = append(set, bson.E{Key: "metadata", Value: h.Metadata})
		d.Metadata = h.Metadata
	}
	err := s.setStatus(ctx, &d, h.Status, set)
	d.LastSeenAt = &now
	return d, err
}

// setStatus applies set to a live, enabled d; a status change also publishes an event and an audit record.
func (s *Service) setStatus(ctx context.Context, d *model.Device, status string, set bson.D) error {
	filter := bson.D{{Key: "_id", Value: d.ID}, {Key: "deleted_at", Value: nil}, {Key: "status", Value: bson.D{{Key: "$ne", Value: model.StatusDisabled}}}}
	update := func(ctx context.Context) error {
		_, err := s.Store.Devices.UpdateOne(ctx, filter, bson.D{{Key: "$set", Value: set}})
		return err
	}
	if status == d.Status {
		if err := update(ctx); err != nil {
			return unavailable(err)
		}
		return nil
	}
	d.Status = status
	return s.save(ctx, *d, model.EventDeviceStatusChanged, "devices.device.status_change", update)
}

// MarkOffline moves the devices without contact for OfflineAfter to offline; it returns their count.
func (s *Service) MarkOffline(ctx context.Context) (int, error) {
	cutoff := s.Clock.Now().Add(-s.OfflineAfter)
	ds, err := mongox.Find[model.Device](ctx, s.Store.Devices, bson.D{
		{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{model.StatusOnline, model.StatusError}}}},
		{Key: "last_seen_at", Value: bson.D{{Key: "$lt", Value: cutoff}}}, {Key: "deleted_at", Value: nil},
	})
	if err != nil {
		return 0, unavailable(err)
	}
	for _, d := range ds {
		if err := s.setStatus(ctx, &d, model.StatusOffline, bson.D{{Key: "status", Value: model.StatusOffline}}); err != nil {
			return 0, err
		}
	}
	return len(ds), nil
}

// Polled records a Moonraker poll: a printer state on success, an error code otherwise.
func (s *Service) Polled(ctx context.Context, d model.Device, st *model.PrinterState, errCode string) error {
	now := s.Clock.Now()
	if st == nil {
		_, err := s.Store.Devices.UpdateOne(ctx, mongox.ByID(d.ID), bson.D{{Key: "$set", Value: bson.D{{Key: "moonraker.last_error", Value: errCode}}}})
		if err != nil {
			return unavailable(err)
		}
		return nil
	}
	status := model.StatusOnline
	if st.State == "error" || st.State == "shutdown" {
		status = model.StatusError
	}
	st.UpdatedAt = now
	set := bson.D{{Key: "status", Value: status}, {Key: "last_seen_at", Value: now}, {Key: "printer", Value: st},
		{Key: "moonraker.last_sync_at", Value: now}, {Key: "moonraker.last_error", Value: ""}}
	return s.setStatus(ctx, &d, status, set)
}

// Sorts are the sort orders of the device list.
var Sorts = pagination.Sortable{
	"kind":   {Key: "kind"},
	"name":   {Key: "name", Text: true},
	"seen":   {Key: "last_seen_at"},
	"site":   {Key: "site_id"},
	"status": {Key: "status"},
}

// Filter selects devices in a list.
type Filter struct {
	Order *pagination.Order
	// All, Sites and IDs come from the read scope of the caller.
	All    bool
	Sites  []string
	IDs    []string
	Site   string
	Kind   string
	Status string
}

// List returns a page of live devices matching f (ascending ID).
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]model.Device, error) {
	q := bson.D{{Key: "deleted_at", Value: nil}}
	if !f.All {
		q = append(q, bson.E{Key: "$or", Value: bson.A{
			bson.D{{Key: "site_id", Value: bson.D{{Key: "$in", Value: append([]string{}, f.Sites...)}}}},
			bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: append([]string{}, f.IDs...)}}}},
		}})
	}
	for k, v := range map[string]string{"site_id": f.Site, "kind": f.Kind, "status": f.Status} {
		if v != "" {
			q = append(q, bson.E{Key: k, Value: v})
		}
	}
	ds, err := mongox.PageBy[model.Device](ctx, s.Store.Devices, q, f.Order, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	for i := range ds {
		ds[i] = ds[i].View()
	}
	return ds, nil
}

// Moonrakers returns the live 3D printers with an enabled Moonraker connection.
func (s *Service) Moonrakers(ctx context.Context) ([]model.Device, error) {
	ds, err := mongox.Find[model.Device](ctx, s.Store.Devices, bson.D{{Key: "kind", Value: model.KindPrinter3D},
		{Key: "moonraker.enabled", Value: true}, {Key: "deleted_at", Value: nil}, {Key: "status", Value: bson.D{{Key: "$ne", Value: model.StatusDisabled}}}})
	if err != nil {
		return nil, unavailable(err)
	}
	return ds, nil
}
