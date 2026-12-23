package job

import (
	"context"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// Sources of label jobs.
const (
	// SourceProjects is a production item.
	SourceProjects = "projects"
	// SourceSales is a production item in the jobs queued before projects owned them.
	SourceSales = "sales"
	// SourceLocation is an inventory location.
	SourceLocation = "location"
)

// LabelRequest is the payload of inventory.label.print_requested and projects.label.print_requested.
type LabelRequest struct {
	Template  string `json:"template"`
	ItemID    string `json:"item_id"`
	SiteID    string `json:"site_id"`
	ShortCode string `json:"short_code"`
	QRURL     string `json:"qr_url"`
	Copies    int    `json:"copies"`
	PrinterID string `json:"printer_id"`
	// Source tells which kind of object ItemID is; empty for inventory items.
	Source string `json:"source"`
}

// LabelURL is the agent endpoint serving the SVG of a label job.
func LabelURL(jobID string) string { return "/v1/devices/agent/jobs/" + jobID + "/label.svg" }

// LabelRequested creates the print job of a label request (once per source event) and routes it.
func (s *Service) LabelRequested(ctx context.Context, eventID string, r LabelRequest) (model.Job, error) {
	if r.Template == "" {
		r.Template = "medium"
	}
	if r.Copies < 1 || r.Copies > 50 {
		r.Copies = 1
	}
	dev, err := s.route(ctx, r.SiteID, r.PrinterID)
	if err != nil {
		return model.Job{}, err
	}
	now := s.Clock.Now()
	j := model.Job{ID: ids.New(), DeviceID: dev, SiteID: r.SiteID, Type: model.JobLabel, Status: model.JobQueued,
		SourceID: eventID, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now, UpdatedAt: now}
	j.Payload = bson.M{"item_id": r.ItemID, "short_code": r.ShortCode, "qr_url": r.QRURL, "copies": r.Copies,
		"label_url": LabelURL(j.ID), "template": r.Template}
	if r.Source != "" {
		j.Payload["source"] = r.Source
	}
	err = s.insert(ctx, j, model.EventJobQueued)
	if err != nil && mongox.IsDuplicate(err) {
		return j, nil
	}
	return j, err
}

// online returns the online label printers of a site.
func (s *Service) online(ctx context.Context, site string) ([]model.Device, error) {
	ds, err := mongox.Find[model.Device](ctx, s.Store.Devices, bson.D{{Key: "kind", Value: model.KindLabelPrinter},
		{Key: "site_id", Value: site}, {Key: "deleted_at", Value: nil}, {Key: "status", Value: model.StatusOnline},
		{Key: "last_seen_at", Value: bson.D{{Key: "$gte", Value: s.Clock.Now().Add(-s.OfflineAfter)}}}},
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, unavailable(err)
	}
	return ds, nil
}

// route picks the printer of a label job: the requested printer when it is an online label printer
// of the site, otherwise the next online printer of the site (round robin); "" queues the job
// unassigned until a printer of the site polls.
func (s *Service) route(ctx context.Context, site, requested string) (string, error) {
	online, err := s.online(ctx, site)
	if err != nil || len(online) == 0 {
		return "", err
	}
	if slices.ContainsFunc(online, func(d model.Device) bool { return d.ID == requested }) {
		return requested, nil
	}
	n, err := s.Store.Next(ctx, labelKey(site))
	if err != nil {
		return "", unavailable(err)
	}
	return online[int((n-1)%int64(len(online)))].ID, nil
}

// claim assigns up to limit unassigned label jobs of the site to the printer d.
func (s *Service) claim(ctx context.Context, d model.Device, limit int) error {
	for range limit {
		res, err := s.Store.Jobs.UpdateOne(ctx, bson.D{{Key: "site_id", Value: d.SiteID}, {Key: "type", Value: model.JobLabel},
			{Key: "status", Value: model.JobQueued}, {Key: "device_id", Value: ""}},
			bson.D{{Key: "$set", Value: bson.D{{Key: "device_id", Value: d.ID}, {Key: "updated_at", Value: s.Clock.Now()}}}})
		if err != nil {
			return unavailable(err)
		}
		if res.ModifiedCount == 0 {
			return nil
		}
	}
	return nil
}

// Unroute releases the queued label jobs assigned to printers that are no longer online, so that
// another printer of the site can take them; it returns their count.
func (s *Service) Unroute(ctx context.Context) (int, error) {
	gone, err := mongox.Find[model.Device](ctx, s.Store.Devices, bson.D{{Key: "kind", Value: model.KindLabelPrinter},
		{Key: "$or", Value: bson.A{
			bson.D{{Key: "status", Value: bson.D{{Key: "$ne", Value: model.StatusOnline}}}},
			bson.D{{Key: "deleted_at", Value: bson.D{{Key: "$ne", Value: nil}}}},
		}}}, options.Find().SetProjection(bson.D{{Key: "_id", Value: 1}, {Key: "site_id", Value: 1}}))
	if err != nil {
		return 0, unavailable(err)
	}
	n := 0
	for _, d := range gone {
		res, err := s.Store.Jobs.UpdateMany(ctx, bson.D{{Key: "device_id", Value: d.ID}, {Key: "type", Value: model.JobLabel},
			{Key: "status", Value: model.JobQueued}}, bson.D{{Key: "$set", Value: bson.D{{Key: "device_id", Value: ""}, {Key: "updated_at", Value: s.Clock.Now()}}}})
		if err != nil {
			return n, unavailable(err)
		}
		if res.ModifiedCount > 0 {
			s.agents.wake(labelKey(d.SiteID))
		}
		n += int(res.ModifiedCount)
	}
	return n, nil
}
