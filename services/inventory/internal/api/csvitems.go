package api

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

// itemRow is an imported line: the item input plus its location reference (ID or name path).
type itemRow struct {
	In       item.Input
	Location string
}

func str(fn func(*item.Input) *string) func(*itemRow, string) error {
	return func(r *itemRow, v string) error { *fn(&r.In) = v; return nil }
}

func num(fn func(*item.Input) **float64) func(*itemRow, string) error {
	return func(r *itemRow, v string) error {
		n, err := parseNum(v)
		*fn(&r.In) = n
		return err
	}
}

func purchase(in *item.Input) *item.Purchase {
	if in.Purchase == nil {
		in.Purchase = &item.Purchase{}
	}
	return in.Purchase
}

// commonImport are the columns shared by item and consumable imports.
func commonImport() []csvx.Column[itemRow] {
	return []csvx.Column[itemRow]{
		{Name: "name", Required: true, Set: str(func(in *item.Input) *string { return &in.Name })},
		{Name: "description", Set: str(func(in *item.Input) *string { return &in.Description })},
		{Name: "category", Set: str(func(in *item.Input) *string { return &in.Category })},
		{Name: "brand", Set: str(func(in *item.Input) *string { return &in.Brand })},
		{Name: "model", Set: str(func(in *item.Input) *string { return &in.Model })},
		{Name: "serial", Set: str(func(in *item.Input) *string { return &in.Serial })},
		{Name: "site", Required: true, Set: str(func(in *item.Input) *string { return &in.SiteID })},
		{Name: "location", Set: func(r *itemRow, v string) error { r.Location = v; return nil }},
		{Name: "project_id", Set: str(func(in *item.Input) *string { return &in.ProjectID })},
		{Name: "tags", Set: func(r *itemRow, v string) error { r.In.Tags = splitList(v); return nil }},
		{Name: "supplier", Set: func(r *itemRow, v string) error { purchase(&r.In).Supplier = v; return nil }},
		{Name: "purchase_price", Set: func(r *itemRow, v string) error {
			n, err := parseNum(v)
			purchase(&r.In).Price = n
			return err
		}},
		{Name: "purchase_date", Set: func(r *itemRow, v string) error { purchase(&r.In).Date = v; return nil }},
		{Name: "custom_fields", Set: func(r *itemRow, v string) error {
			m, err := parseCustom(v)
			r.In.CustomFields = m
			return err
		}},
	}
}

// itemImport is the documented items import format (tools and machines).
func itemImport() []csvx.Column[itemRow] {
	return append(commonImport(),
		csvx.Column[itemRow]{Name: "kind", Set: func(r *itemRow, v string) error {
			if v != item.KindTool && v != item.KindMachine {
				return errors.New("expected tool or machine")
			}
			r.In.Kind = v
			return nil
		}},
		csvx.Column[itemRow]{Name: "status", Set: str(func(in *item.Input) *string { return &in.Status })},
		csvx.Column[itemRow]{Name: "required_training_type_ids", Set: func(r *itemRow, v string) error {
			r.In.RequiredTrainingTypeIDs = splitList(v)
			return nil
		}},
	)
}

// consumableImport is the documented consumables import format.
func consumableImport() []csvx.Column[itemRow] {
	return append(commonImport(),
		csvx.Column[itemRow]{Name: "unit", Required: true, Set: str(func(in *item.Input) *string { return &in.Unit })},
		csvx.Column[itemRow]{Name: "quantity", Set: num(func(in *item.Input) **float64 { return &in.Quantity })},
		csvx.Column[itemRow]{Name: "low_stock_threshold", Set: num(func(in *item.Input) **float64 { return &in.LowStockThreshold })},
		csvx.Column[itemRow]{Name: "unit_cost", Set: num(func(in *item.Input) **float64 { return &in.UnitCost })},
	)
}

func (h *Handler) importItems(c *gin.Context) { h.importCSV(c, itemImport(), item.KindTool) }

func (h *Handler) importConsumables(c *gin.Context) {
	h.importCSV(c, consumableImport(), item.KindConsumable)
}

// importCSV validates every row (location, fields, permission) and creates the items when
// the whole file is valid and dry_run is not set.
func (h *Handler) importCSV(c *gin.Context, cols []csvx.Column[itemRow], kind string) {
	rows, errs, ok := readUpload(c, cols)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	locs := map[string]string{}
	prepared := make([]item.Item, 0, len(rows))
	lines := make([]int, 0, len(rows))
	for _, r := range rows {
		in := r.Value.In
		if in.Kind == "" || kind == item.KindConsumable {
			in.Kind = kind
		}
		var err error
		if in.LocationID, err = h.resolveLocation(ctx, locs, in.SiteID, r.Value.Location); err != nil {
			errs = append(errs, csvx.LineError{Line: r.Line, Column: "location", Message: "not_found"})
			continue
		}
		it, err := h.Items.Prepare(ctx, in)
		if err == nil {
			err = h.Authz.Check(ctx, PermCreate, it.ARN(), it.Parents()...)
		}
		if err != nil {
			errs = append(errs, lineErrors(r.Line, err)...)
			continue
		}
		prepared, lines = append(prepared, it), append(lines, r.Line)
	}
	finishImport(c, len(prepared), errs, func() []importLine {
		out := make([]importLine, 0, len(prepared))
		for i, it := range prepared {
			l := importLine{Line: lines[i]}
			if it, err := h.Items.Insert(ctx, it); err != nil {
				l.Error = problem.From(err).Code
			} else {
				l.ID, l.Code, l.Status = it.ID, it.ShortCode, "created"
			}
			out = append(out, l)
		}
		return out
	})
}

// resolveLocation returns the ID of a location reference of a site, cached per file.
func (h *Handler) resolveLocation(ctx context.Context, cache map[string]string, site, ref string) (string, error) {
	if ref == "" || !item.ValidSite(site) {
		return "", nil
	}
	key := site + "\x00" + ref
	if id, ok := cache[key]; ok {
		return id, nil
	}
	l, err := h.Locations.Resolve(ctx, site, ref)
	if err != nil {
		return "", err
	}
	cache[key] = l.ID
	return l.ID, nil
}

// exportRow is an exported item with the name path of its location.
type exportRow struct {
	item.Item
	LocationPath string
}

// commonExport are the columns shared by item and consumable exports (import columns plus IDs).
func commonExport() []csvx.Column[exportRow] {
	p := func(r exportRow) item.Purchase {
		if r.Purchase == nil {
			return item.Purchase{}
		}
		return *r.Purchase
	}
	return []csvx.Column[exportRow]{
		{Name: "id", Get: func(r exportRow) string { return r.ID }},
		{Name: "short_code", Get: func(r exportRow) string { return r.ShortCode }},
		{Name: "kind", Get: func(r exportRow) string { return r.Kind }},
		{Name: "name", Get: func(r exportRow) string { return r.Name }},
		{Name: "description", Get: func(r exportRow) string { return r.Description }},
		{Name: "category", Get: func(r exportRow) string { return r.Category }},
		{Name: "brand", Get: func(r exportRow) string { return r.Brand }},
		{Name: "model", Get: func(r exportRow) string { return r.Model }},
		{Name: "serial", Get: func(r exportRow) string { return r.Serial }},
		{Name: "site", Get: func(r exportRow) string { return r.SiteID }},
		{Name: "location", Get: func(r exportRow) string { return r.LocationPath }},
		{Name: "location_id", Get: func(r exportRow) string { return r.LocationID }},
		{Name: "status", Get: func(r exportRow) string { return r.Status }},
		{Name: "project_id", Get: func(r exportRow) string { return r.ProjectID }},
		{Name: "tags", Get: func(r exportRow) string { return joinList(r.Tags) }},
		{Name: "supplier", Get: func(r exportRow) string { return p(r).Supplier }},
		{Name: "purchase_price", Get: func(r exportRow) string { return formatNum(p(r).Price) }},
		{Name: "purchase_date", Get: func(r exportRow) string { return p(r).Date }},
		{Name: "custom_fields", Get: func(r exportRow) string { return formatCustom(r.CustomFields) }},
	}
}

var itemExport = append(commonExport(), csvx.Column[exportRow]{Name: "required_training_type_ids",
	Get: func(r exportRow) string { return joinList(r.RequiredTrainingTypeIDs) }})

var consumableExport = append(commonExport(),
	csvx.Column[exportRow]{Name: "unit", Get: func(r exportRow) string { return r.Unit }},
	csvx.Column[exportRow]{Name: "quantity", Get: func(r exportRow) string { return formatNum(r.Quantity) }},
	csvx.Column[exportRow]{Name: "low_stock_threshold", Get: func(r exportRow) string { return formatNum(r.LowStockThreshold) }},
	csvx.Column[exportRow]{Name: "unit_cost", Get: func(r exportRow) string { return formatNum(r.UnitCost) }},
)

func (h *Handler) exportItems(c *gin.Context) {
	h.exportCSV(c, "items.csv", itemExport, item.KindTool, item.KindMachine)
}

func (h *Handler) exportConsumables(c *gin.Context) {
	h.exportCSV(c, "consumables.csv", consumableExport, item.KindConsumable)
}

// exportCSV streams the items matching the list filters (restricted to the caller's scope).
func (h *Handler) exportCSV(c *gin.Context, name string, cols []csvx.Column[exportRow], kinds ...string) {
	f, ok := h.itemFilter(c, kinds...)
	if !ok {
		return
	}
	if len(f.Kinds) == 1 && !slices.Contains(kinds, f.Kinds[0]) {
		httpx.Fail(c, problem.Validation(map[string]string{"kind": "oneof"}))
		return
	}
	ctx := c.Request.Context()
	if err := h.auditExport(ctx, "inventory.item.export", item.ARN(arn.Wildcard, arn.Wildcard).String()); err != nil {
		httpx.Fail(c, err)
		return
	}
	out, err := startCSV(c, name, cols)
	if err != nil {
		return
	}
	paths := map[string]string{}
	err = h.Items.Each(ctx, f, func(it item.Item) error {
		return out.write(exportRow{Item: it, LocationPath: h.locationNames(ctx, paths, it.LocationID)})
	})
	if err == nil {
		err = out.close()
	}
	if err != nil {
		_ = c.Error(fmt.Errorf("export %s: %w", name, err))
	}
}

// locationNames returns the cached name path of a location ("" when unknown).
func (h *Handler) locationNames(ctx context.Context, cache map[string]string, id string) string {
	if id == "" {
		return ""
	}
	if p, ok := cache[id]; ok {
		return p
	}
	l, err := h.Locations.Get(ctx, id)
	p := ""
	if err == nil {
		p, _ = h.Locations.Names(ctx, l)
	}
	cache[id] = strings.TrimSpace(p)
	return cache[id]
}
