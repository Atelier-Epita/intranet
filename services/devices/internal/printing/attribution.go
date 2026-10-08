package printing

import (
	"context"
	"regexp"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/stock"
	"github.com/Atelier-Epita/intranet/services/devices/internal/store"
)

// ErrNotFound is the answer for unknown or unreadable prints.
var ErrNotFound = problem.NotFound("print_not_found", "print not found")

var userRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Get returns a print.
func (s *Service) Get(ctx context.Context, id string) (model.Print, error) {
	if !ids.Valid(id) {
		return model.Print{}, ErrNotFound
	}
	p, found, err := store.Get[model.Print](ctx, s.Store.Prints, store.ByID(id))
	switch {
	case err != nil:
		return p, unavailable(err)
	case !found:
		return p, ErrNotFound
	}
	return p, nil
}

// Filter selects the prints of a printer.
type Filter struct {
	DeviceID     string
	Status       string
	Unattributed bool
}

// List returns a page of prints, newest first.
func (s *Service) List(ctx context.Context, f Filter, before string, limit int) ([]model.Print, error) {
	q := bson.D{{Key: "device_id", Value: f.DeviceID}}
	if f.Status != "" {
		q = append(q, bson.E{Key: "status", Value: f.Status})
	}
	if f.Unattributed {
		q = append(q, bson.E{Key: "user_id", Value: nil}, bson.E{Key: "project_id", Value: nil})
	}
	ps, err := store.PageDesc[model.Print](ctx, s.Store.Prints, q, before, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return ps, nil
}

// Attribution attributes a print.
type Attribution struct {
	UserID          string `json:"user_id"`
	ProjectID       string `json:"project_id"`
	ConsumeFilament bool   `json:"consume_filament"`
}

// Validate checks the identifiers.
func (a Attribution) Validate() error {
	f := map[string]string{}
	if a.UserID != "" && !userRe.MatchString(a.UserID) {
		f["user_id"] = "invalid"
	}
	if a.ProjectID != "" && !ids.Valid(a.ProjectID) {
		f["project_id"] = "invalid"
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

// Attribute stores the attribution of p and, when asked, posts the filament stock out movement once
// with the caller principal.
func (s *Service) Attribute(ctx context.Context, d model.Device, p model.Print, a Attribution) (model.Print, error) {
	if err := a.Validate(); err != nil {
		return p, err
	}
	var line *model.StockLine
	if a.ConsumeFilament && p.Stock == nil {
		l, err := s.filament(ctx, d, p)
		if err != nil {
			return p, err
		}
		line = &l
	}
	now := s.now()
	p.UserID, p.ProjectID, p.AttributedBy, p.AttributedAt, p.UpdatedAt = a.UserID, a.ProjectID, principal.FromContext(ctx).ID, &now, now
	set := bson.D{{Key: "attributed_by", Value: p.AttributedBy}, {Key: "attributed_at", Value: now}, {Key: "updated_at", Value: now}}
	unset := bson.D{}
	for k, v := range map[string]string{"user_id": p.UserID, "project_id": p.ProjectID} {
		if v == "" {
			unset = append(unset, bson.E{Key: k, Value: ""})
		} else {
			set = append(set, bson.E{Key: k, Value: v})
		}
	}
	if line != nil {
		p.Stock = line
		set = append(set, bson.E{Key: "stock", Value: line})
	}
	update := bson.D{{Key: "$set", Value: set}}
	if len(unset) > 0 {
		update = append(update, bson.E{Key: "$unset", Value: unset})
	}
	rec := store.Record(ctx, "devices.print.attribute", d.ARN().String()).WithRef("print", p.ID)
	err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		if _, err := s.Store.Prints.UpdateOne(ctx, store.ByID(p.ID), update); err != nil {
			return err
		}
		return s.Store.Publish(ctx, model.EventPrintAttributed, p.ID, p.SiteID, model.PrintEvent(p))
	})
	if err != nil {
		return p, unavailable(err)
	}
	if line == nil {
		return p, nil
	}
	return s.post(ctx, p, false, false)
}

// filament builds the pending stock line of a finished print from the spool mapping of d.
func (s *Service) filament(ctx context.Context, d model.Device, p model.Print) (model.StockLine, error) {
	m := d.Moonraker
	switch {
	case m == nil || m.FilamentItemID == "":
		return model.StockLine{}, problem.Conflict("no_filament_mapping", "the printer has no filament spool mapping")
	case !p.Final():
		return model.StockLine{}, problem.Conflict("print_in_progress", "the print is not finished")
	case p.FilamentUsedMM <= 0:
		return model.StockLine{}, problem.Conflict("no_filament_used", "the print used no filament")
	}
	it, code, err := s.Poster.Consumable(ctx, m.FilamentItemID)
	if err != nil {
		return model.StockLine{}, err
	}
	qty, ok := stock.Filament(p.FilamentUsedMM, it.Unit, m.GramsPerMeter)
	if code != "" || !ok || qty <= 0 {
		return model.StockLine{}, problem.Conflict("invalid_filament_item", "the mapped filament item is not a consumable in m, g or kg")
	}
	return model.StockLine{ItemID: it.ID, Quantity: qty, Unit: it.Unit, Reference: "devices:print:" + p.ID, Status: model.StockPending}, nil
}

// post sends the pending filament line of p and stores its new status.
func (s *Service) post(ctx context.Context, p model.Print, check, asService bool) (model.Print, error) {
	if p.Stock == nil || p.Stock.Status != model.StockPending {
		return p, nil
	}
	l := s.Poster.Post(ctx, *p.Stock, p.ProjectID, "Impression 3D : "+p.Filename, check, asService)
	p.Stock = &l
	if _, err := s.Store.Prints.UpdateOne(ctx, store.ByID(p.ID), bson.D{{Key: "$set", Value: bson.D{{Key: "stock", Value: l}}}}); err != nil {
		return p, unavailable(err)
	}
	return p, nil
}

// Consume retries a failed or pending filament movement as the caller.
func (s *Service) Consume(ctx context.Context, p model.Print) (model.Print, error) {
	if p.Stock == nil || p.Stock.Status == model.StockDone {
		return p, problem.Conflict("nothing_to_consume", "no filament movement to retry")
	}
	p.Stock.Status, p.Stock.Error = model.StockPending, ""
	return s.post(ctx, p, true, false)
}

// RetryStock posts the pending filament movements with the service principal (references checked
// first). It returns the number of prints retried.
func (s *Service) RetryStock(ctx context.Context) (int, error) {
	ps, err := store.Find[model.Print](ctx, s.Store.Prints, bson.D{{Key: "stock.status", Value: model.StockPending}})
	if err != nil {
		return 0, unavailable(err)
	}
	for _, p := range ps {
		if _, err := s.post(ctx, p, true, true); err != nil {
			return 0, err
		}
	}
	return len(ps), nil
}

// EraseUser removes an erased member from the print attributions; it returns the count.
func (s *Service) EraseUser(ctx context.Context, uid string) (int, error) {
	res, err := s.Store.Prints.UpdateMany(ctx, bson.D{{Key: "user_id", Value: uid}},
		bson.D{{Key: "$unset", Value: bson.D{{Key: "user_id", Value: ""}}}})
	if err != nil {
		return 0, unavailable(err)
	}
	return int(res.ModifiedCount), nil
}
