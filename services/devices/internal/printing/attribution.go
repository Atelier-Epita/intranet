package printing

import (
	"context"
	"errors"
	"regexp"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/stock"
)

// ErrNotFound is the answer for unknown or unreadable prints.
var ErrNotFound = problem.NotFound("print_not_found", "print not found")

var userRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Get returns a print.
func (s *Service) Get(ctx context.Context, id string) (model.Print, error) {
	if !ids.Valid(id) {
		return model.Print{}, ErrNotFound
	}
	p, found, err := mongox.Get[model.Print](ctx, s.Store.Prints, mongox.ByID(id))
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
	ps, err := mongox.PageDesc[model.Print](ctx, s.Store.Prints, q, before, limit)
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
	return problem.Invalid(f)
}

// Attribute stores the attribution of p and, when asked, posts the filament stock out movement once
// with the caller principal.
func (s *Service) Attribute(ctx context.Context, d model.Device, p model.Print, a Attribution) (model.Print, error) {
	if err := a.Validate(); err != nil {
		return p, err
	}
	var line *model.StockLine
	if a.ConsumeFilament && p.Stock == nil {
		l, err := s.filament(ctx, d, p, a.ProjectID)
		if err != nil {
			return p, err
		}
		line = &l
	}
	now := s.Clock.Now()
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
	filter, update := mongox.ByID(p.ID), bson.D{{Key: "$set", Value: set}}
	if len(unset) > 0 {
		update = append(update, bson.E{Key: "$unset", Value: unset})
	}
	if line != nil {
		filter = append(filter, bson.E{Key: "stock", Value: nil})
	}
	eff := docstore.Effects{
		Events: []docstore.Event{{Type: model.EventPrintAttributed, Subject: p.ID, Site: p.SiteID, Data: model.PrintEvent(p)}},
		Audit:  []audit.Record{s.Store.Record(ctx, "devices.print.attribute", d.ARN().String()).WithRef("print", p.ID)},
	}
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		res, err := s.Store.Prints.UpdateOne(ctx, filter, update)
		if err == nil && res.MatchedCount == 0 {
			err = errStockSet
		}
		return eff, err
	})
	switch {
	case errors.Is(err, errStockSet):
		if p, err = s.Get(ctx, p.ID); err != nil {
			return p, err
		}
		a.ConsumeFilament = false
		return s.Attribute(ctx, d, p, a)
	case err != nil:
		return p, unavailable(err)
	case line == nil:
		return p, nil
	}
	return s.post(ctx, p.ID, false)
}

// errStockSet reports that a concurrent attribution already stored the stock line of the print.
var errStockSet = errors.New("printing: stock line already set")

// filament builds the stock line of a finished print from the spool mapping of d.
func (s *Service) filament(ctx context.Context, d model.Device, p model.Print, projectID string) (model.StockLine, error) {
	m := d.Moonraker
	switch {
	case m == nil || m.FilamentItemID == "":
		return model.StockLine{}, problem.Conflict("no_filament_mapping", "the printer has no filament spool mapping")
	case !p.Final():
		return model.StockLine{}, problem.Conflict("print_in_progress", "the print is not finished")
	case p.FilamentUsedMM <= 0:
		return model.StockLine{}, problem.Conflict("no_filament_used", "the print used no filament")
	}
	it, code, err := s.Poster.Consumable(ctx, m.FilamentItemID, d.SiteID)
	if err != nil {
		return model.StockLine{}, err
	}
	qty, ok := stock.Filament(p.FilamentUsedMM, it.Unit, m.GramsPerMeter)
	if code != "" || !ok || qty <= 0 {
		return model.StockLine{}, problem.Conflict("invalid_filament_item", "the mapped filament item is not a consumable of the site in m, g or kg")
	}
	return s.Poster.Line(ctx, it, qty, "devices:print:"+p.ID, projectID)
}

// post sends the pending filament line of a print, or the failed one when a caller retries it, then returns the
// print as stored: unchanged when another call is already posting the line.
func (s *Service) post(ctx context.Context, id string, retry bool) (model.Print, error) {
	err := s.Poster.Exclusive(ctx, id, func(postCtx context.Context) error {
		p, err := s.Get(ctx, id)
		if err != nil || p.Stock == nil || p.Stock.Status == model.StockDone || p.Stock.Status == model.StockFailed && !retry {
			return err
		}
		l, reason := *p.Stock, "Impression 3D : "+p.Filename
		if retry {
			l, _ = s.Poster.PostAs(postCtx, l, p.ProjectID, reason) // an error leaves the line as it is
		} else {
			l = s.Poster.Post(postCtx, l, p.ProjectID, reason)
		}
		// The movement is made: record it even when the caller is gone.
		_, err = s.Store.Prints.UpdateOne(context.WithoutCancel(ctx), mongox.ByID(id), bson.D{{Key: "$set", Value: bson.D{{Key: "stock", Value: l}}}})
		return err
	})
	if err != nil {
		return model.Print{}, unavailable(err)
	}
	return s.Get(ctx, id)
}

// Consume retries a failed or pending filament movement as the caller.
func (s *Service) Consume(ctx context.Context, p model.Print) (model.Print, error) {
	if p.Stock == nil || p.Stock.Status == model.StockDone {
		return p, problem.Conflict("nothing_to_consume", "no filament movement to retry")
	}
	return s.post(ctx, p.ID, true)
}

// RetryStock posts the pending filament movements; it returns the number of prints retried.
func (s *Service) RetryStock(ctx context.Context) (int, error) {
	ps, err := mongox.Find[model.Print](ctx, s.Store.Prints, bson.D{{Key: "stock.status", Value: model.StockPending}})
	if err != nil {
		return 0, unavailable(err)
	}
	for _, p := range ps {
		if _, err := s.post(ctx, p.ID, false); err != nil {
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
